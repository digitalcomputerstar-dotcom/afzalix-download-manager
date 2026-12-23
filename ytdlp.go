package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func findTool(name string) string {
	candidates := []string{
		filepath.Join(exeDir(), name),
		filepath.Join(exeDir(), "tools", name),
		filepath.Join(dataDir(), "tools", name),
	}
	if runtime.GOOS == "windows" && !strings.HasSuffix(name, ".exe") {
		var withExe []string
		for _, c := range candidates {
			withExe = append(withExe, c+".exe")
		}
		candidates = append(withExe, candidates...)
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

func findYtDlp() string  { return findTool("yt-dlp") }
func findFFmpeg() string { return findTool("ffmpeg") }

// installYtDlp downloads the official yt-dlp release binary (free, open source).
func installYtDlp(ctx context.Context) error {
	// ffmpeg bhi saath: best quality video+audio merge aur HLS .mp4 ke liye.
	_ = installFFmpeg(ctx)
	if findYtDlp() != "" {
		return nil
	}
	asset := "yt-dlp"
	if runtime.GOOS == "windows" {
		asset = "yt-dlp.exe"
	} else if runtime.GOOS == "darwin" {
		asset = "yt-dlp_macos"
	}
	url := "https://github.com/yt-dlp/yt-dlp/releases/latest/download/" + asset
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("video engine download fail: %s", resp.Status)
	}
	dir := filepath.Join(dataDir(), "tools")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	name := "yt-dlp"
	if runtime.GOOS == "windows" {
		name = "yt-dlp.exe"
	}
	tmp := filepath.Join(dir, name+".tmp")
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	n, err := io.Copy(f, resp.Body)
	_ = f.Close()
	if err != nil || n < 1<<20 {
		_ = os.Remove(tmp)
		return fmt.Errorf("video engine adhoora download hua, dobara try karein")
	}
	_ = os.Chmod(tmp, 0o755)
	return os.Rename(tmp, filepath.Join(dir, name))
}

// installFFmpeg downloads a free ffmpeg build (Windows: gyan.dev essentials).
func installFFmpeg(ctx context.Context) error {
	if findFFmpeg() != "" || runtime.GOOS != "windows" {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET",
		"https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip", nil)
	if err != nil {
		return err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("ffmpeg download fail: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	dir := filepath.Join(dataDir(), "tools")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "bin/ffmpeg.exe") {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			out, err := os.Create(filepath.Join(dir, "ffmpeg.exe"))
			if err != nil {
				_ = rc.Close()
				return err
			}
			_, err = io.Copy(out, rc)
			_ = out.Close()
			_ = rc.Close()
			return err
		}
	}
	return fmt.Errorf("ffmpeg zip mein nahi mila")
}

type ytFormat struct {
	FormatID string  `json:"format_id"`
	Ext      string  `json:"ext"`
	Height   int     `json:"height"`
	Width    int     `json:"width"`
	FPS      float64 `json:"fps"`
	VCodec   string  `json:"vcodec"`
	ACodec   string  `json:"acodec"`
	FileSize int64   `json:"filesize"`
	Approx   int64   `json:"filesize_approx"`
	TBR      float64 `json:"tbr"`
	Note     string  `json:"format_note"`
}

type ytInfo struct {
	Title   string     `json:"title"`
	Ext     string     `json:"ext"`
	Formats []ytFormat `json:"formats"`
}

func probeYtDlp(ctx context.Context, rawURL string) (*ytInfo, error) {
	bin := findYtDlp()
	if bin == "" {
		return nil, fmt.Errorf("video engine (yt-dlp) install nahi hai")
	}
	cmd := exec.CommandContext(ctx, bin, "-J", "--no-playlist", "--no-warnings", rawURL)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			msg := strings.TrimSpace(string(ee.Stderr))
			if len(msg) > 300 {
				msg = msg[len(msg)-300:]
			}
			return nil, fmt.Errorf("%s", msg)
		}
		return nil, err
	}
	var info ytInfo
	if err := json.Unmarshal(out, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// ytProxyArgs passes the system proxy (if any) to yt-dlp, like the
// rest of the app uses ProxyFromEnvironment.
func ytProxyArgs() []string {
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		if v := os.Getenv(k); v != "" {
			return []string{"--proxy", v}
		}
	}
	return nil
}

var ytProgressRe = regexp.MustCompile(`\[download\]\s+([\d.]+)%\s+of\s+~?\s*([\d.]+)(KiB|MiB|GiB|B)`)
var ytDestRe = regexp.MustCompile(`\[download\] Destination: (.+)`)
var ytMergeRe = regexp.MustCompile(`\[Merger\] Merging formats into "(.+)"`)

func (m *Manager) downloadYtDlp(ctx context.Context, d *Download) error {
	bin := findYtDlp()
	if bin == "" {
		return fmt.Errorf("is site ke liye video engine chahiye. Upar 'Video Engine Install' button dabayein (free hai), phir Resume karein")
	}
	dir := filepath.Join(d.Folder, "Videos")
	_ = os.MkdirAll(dir, 0o755)
	format := d.FormatID
	if format == "" {
		// Best video+audio; fall back to best single file (works without ffmpeg too).
		format = "bv*+ba/b"
	}
	args := []string{
		"--no-playlist", "--newline", "--no-warnings",
		"--continue", "--retries", "10", "--fragment-retries", "10",
		"-N", strconv.Itoa(min(d.Connections, 16)),
		"-f", format,
		"-o", filepath.Join(dir, "%(title).150s.%(ext)s"),
	}
	if d.Referer != "" {
		args = append(args, "--referer", d.Referer)
	}
	if d.UserAgent != "" {
		args = append(args, "--user-agent", d.UserAgent)
	}
	if ff := findFFmpeg(); ff != "" {
		args = append(args, "--ffmpeg-location", ff)
	}
	args = append(args, ytProxyArgs()...)
	args = append(args, d.URL)

	cmd := exec.CommandContext(ctx, bin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	var finalPath string
	var lastErrLine string
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if mm := ytDestRe.FindStringSubmatch(line); mm != nil {
			finalPath = strings.TrimSpace(mm[1])
		}
		if mm := ytMergeRe.FindStringSubmatch(line); mm != nil {
			finalPath = strings.TrimSpace(mm[1])
		}
		if strings.HasPrefix(line, "ERROR:") {
			lastErrLine = line
		}
		if mm := ytProgressRe.FindStringSubmatch(line); mm != nil {
			pct, _ := strconv.ParseFloat(mm[1], 64)
			size, _ := strconv.ParseFloat(mm[2], 64)
			mult := map[string]float64{"B": 1, "KiB": 1024, "MiB": 1024 * 1024, "GiB": 1024 * 1024 * 1024}[mm[3]]
			total := int64(size * mult)
			d.mu.Lock()
			if total > 0 {
				d.Total = total
				d.Done = int64(float64(total) * pct / 100)
			}
			d.mu.Unlock()
		}
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		if lastErrLine != "" {
			return fmt.Errorf("%s", strings.TrimPrefix(lastErrLine, "ERROR: "))
		}
		return fmt.Errorf("video download fail ho gaya. Link check karke Resume karein")
	}
	if finalPath != "" {
		// yt-dlp may have merged into a different extension; find the real file.
		if _, err := os.Stat(finalPath); err != nil {
			base := strings.TrimSuffix(finalPath, filepath.Ext(finalPath))
			for _, ext := range []string{".mp4", ".mkv", ".webm", ".m4a", ".mp3"} {
				if _, err := os.Stat(base + ext); err == nil {
					finalPath = base + ext
					break
				}
			}
		}
		d.mu.Lock()
		d.FinalPath = finalPath
		d.Filename = filepath.Base(finalPath)
		d.Category = categoryFor(d.Filename, d.Kind)
		if fi, err := os.Stat(finalPath); err == nil {
			d.Total = fi.Size()
			d.Done = fi.Size()
		}
		d.Status = "completed"
		d.Speed = 0
		d.mu.Unlock()
	} else {
		d.setStatus("completed", "")
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
