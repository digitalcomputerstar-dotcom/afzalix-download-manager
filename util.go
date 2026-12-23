package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

var badNameChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	if u, err := url.PathUnescape(name); err == nil {
		name = u
	}
	name = badNameChars.ReplaceAllString(name, "_")
	name = strings.Trim(name, ". ")
	if name == "" {
		name = "download"
	}
	if len(name) > 180 {
		ext := filepath.Ext(name)
		name = strings.TrimSpace(name[:180-len(ext)]) + ext
	}
	// Windows reserved names
	base := strings.ToUpper(strings.TrimSuffix(name, filepath.Ext(name)))
	switch base {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		name = "_" + name
	}
	return name
}

func filenameFromURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "download"
	}
	name := path.Base(u.Path)
	if name == "/" || name == "." || name == "" {
		return "download"
	}
	return sanitizeFilename(name)
}

func filenameFromDisposition(cd string) string {
	if cd == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(cd)
	if err != nil {
		return ""
	}
	if fn := params["filename"]; fn != "" {
		return sanitizeFilename(fn)
	}
	return ""
}

func uniquePath(dir, name string) string {
	p := filepath.Join(dir, name)
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 1; ; i++ {
		p = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
	}
}

func humanBytes(n int64) string {
	if n < 0 {
		return "?"
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

// rateLimiter is a simple global token bucket (bytes/sec, 0 = unlimited).
type rateLimiter struct {
	mu      sync.Mutex
	rate    int64
	next    time.Time
	manager *Manager
}

func (r *rateLimiter) wait(n int) {
	rate := r.manager.currentSpeedLimit()
	if rate <= 0 {
		return
	}
	r.mu.Lock()
	now := time.Now()
	if r.next.Before(now) {
		r.next = now
	}
	dur := time.Duration(float64(n) / float64(rate) * float64(time.Second))
	r.next = r.next.Add(dur)
	wait := time.Until(r.next)
	r.mu.Unlock()
	if wait > 0 {
		time.Sleep(wait)
	}
}

func (m *Manager) currentSpeedLimit() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.settings.SpeedLimitKB <= 0 {
		return 0
	}
	return m.settings.SpeedLimitKB * 1024
}

func applyHeaders(req *http.Request, d *Download) {
	ua := d.UserAgent
	if ua == "" {
		ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"
	}
	req.Header.Set("User-Agent", ua)
	if d.Referer != "" {
		req.Header.Set("Referer", d.Referer)
	} else if d.PageURL != "" {
		req.Header.Set("Referer", d.PageURL)
	}
	if d.Cookie != "" {
		req.Header.Set("Cookie", d.Cookie)
	}
	if d.AuthHeader != "" {
		req.Header.Set("Authorization", d.AuthHeader)
	}
}

var currentProxy atomic.Value // string, set from Options

func proxyFunc(req *http.Request) (*url.URL, error) {
	if v := currentProxy.Load(); v != nil {
		if p, _ := v.(string); p != "" {
			return url.Parse(p)
		}
	}
	return http.ProxyFromEnvironment(req)
}

var httpClient = &http.Client{
	Timeout: 0, // downloads manage their own context
	Transport: &http.Transport{
		Proxy:               proxyFunc,
		MaxIdleConnsPerHost: 64,
		IdleConnTimeout:     90 * time.Second,
	},
}

func parseContentRange(s string) (total int64, ok bool) {
	// bytes 0-0/12345
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return 0, false
	}
	if parts[1] == "*" {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	return n, err == nil
}

func copyWithProgress(dst io.Writer, src io.Reader, onBytes func(int), limiter *rateLimiter) error {
	buf := make([]byte, 64*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if limiter != nil {
				limiter.wait(n)
			}
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return werr
			}
			if onBytes != nil {
				onBytes(n)
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func isHLSURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return strings.Contains(strings.ToLower(raw), ".m3u8")
	}
	return strings.HasSuffix(strings.ToLower(u.Path), ".m3u8")
}

func isDASHURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return strings.Contains(strings.ToLower(raw), ".mpd")
	}
	return strings.HasSuffix(strings.ToLower(u.Path), ".mpd")
}

var directExts = map[string]bool{
	".mp4": true, ".webm": true, ".mkv": true, ".mov": true, ".avi": true, ".m4v": true,
	".mp3": true, ".m4a": true, ".aac": true, ".ogg": true, ".wav": true, ".flac": true,
	".zip": true, ".rar": true, ".7z": true, ".tar": true, ".gz": true, ".iso": true,
	".pdf": true, ".exe": true, ".msi": true, ".apk": true, ".doc": true, ".docx": true,
	".xls": true, ".xlsx": true, ".ppt": true, ".pptx": true, ".ts": true,
}

func looksDirectFile(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	ext := strings.ToLower(path.Ext(u.Path))
	if directExts[ext] {
		return true
	}
	// Koi bhi file extension (jo web page na ho) direct file hai —
	// .dat, .bin, .dmg waghera ko video engine par nahi bhejna.
	switch ext {
	case "", ".html", ".htm", ".php", ".aspx", ".asp", ".jsp", ".jspx", ".cfm", ".shtml":
		return false
	}
	return true
}
