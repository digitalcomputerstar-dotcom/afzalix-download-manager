package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type hlsVariant struct {
	URL        string `json:"url"`
	Bandwidth  int64  `json:"bandwidth"`
	Resolution string `json:"resolution,omitempty"`
	Height     int    `json:"height,omitempty"`
	Label      string `json:"label"`
}

type hlsSegment struct {
	URI      string
	Duration float64
	KeyURI   string
	IV       []byte
	Seq      int64
	InitURI  string
}

type hlsPlaylist struct {
	IsMaster bool
	Variants []hlsVariant
	Segments []hlsSegment
	Live     bool
}

func fetchText(ctx context.Context, d *Download, rawURL string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
	if err != nil {
		return "", "", err
	}
	applyHeaders(req, d)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("playlist server jawab: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	final := rawURL
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	return string(b), final, err
}

func resolveURL(base, ref string) string {
	b, err := url.Parse(base)
	if err != nil {
		return ref
	}
	r, err := url.Parse(strings.TrimSpace(ref))
	if err != nil {
		return ref
	}
	return b.ResolveReference(r).String()
}

var attrRe = regexp.MustCompile(`([A-Z0-9-]+)=("[^"]*"|[^,]*)`)

func parseAttrs(s string) map[string]string {
	out := map[string]string{}
	for _, m := range attrRe.FindAllStringSubmatch(s, -1) {
		out[m[1]] = strings.Trim(m[2], `"`)
	}
	return out
}

func parsePlaylist(text, baseURL string) *hlsPlaylist {
	pl := &hlsPlaylist{Live: true}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var pendingVariant *hlsVariant
	var pendingSeg hlsSegment
	var seq int64
	var curKeyURI string
	var curIV []byte
	var curInit string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-STREAM-INF:") {
			attrs := parseAttrs(strings.TrimPrefix(line, "#EXT-X-STREAM-INF:"))
			bw, _ := strconv.ParseInt(attrs["BANDWIDTH"], 10, 64)
			res := attrs["RESOLUTION"]
			height := 0
			if parts := strings.Split(res, "x"); len(parts) == 2 {
				height, _ = strconv.Atoi(parts[1])
			}
			label := res
			if height > 0 {
				label = fmt.Sprintf("%dp", height)
			}
			if bw > 0 {
				label += fmt.Sprintf(" · %.1f Mbps", float64(bw)/1e6)
			}
			pendingVariant = &hlsVariant{Bandwidth: bw, Resolution: res, Height: height, Label: label}
			pl.IsMaster = true
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-MEDIA-SEQUENCE:") {
			seq, _ = strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "#EXT-X-MEDIA-SEQUENCE:")), 10, 64)
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-KEY:") {
			attrs := parseAttrs(strings.TrimPrefix(line, "#EXT-X-KEY:"))
			if attrs["METHOD"] == "NONE" {
				curKeyURI, curIV = "", nil
			} else {
				curKeyURI = resolveURL(baseURL, attrs["URI"])
				curIV = nil
				if iv := attrs["IV"]; iv != "" {
					iv = strings.TrimPrefix(strings.TrimPrefix(iv, "0x"), "0X")
					if b, err := hex.DecodeString(iv); err == nil {
						curIV = b
					}
				}
			}
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-MAP:") {
			attrs := parseAttrs(strings.TrimPrefix(line, "#EXT-X-MAP:"))
			curInit = resolveURL(baseURL, attrs["URI"])
			continue
		}
		if strings.HasPrefix(line, "#EXTINF:") {
			durStr := strings.Split(strings.TrimPrefix(line, "#EXTINF:"), ",")[0]
			dur, _ := strconv.ParseFloat(strings.TrimSpace(durStr), 64)
			pendingSeg = hlsSegment{Duration: dur, KeyURI: curKeyURI, IV: curIV, Seq: seq, InitURI: curInit}
			seq++
			continue
		}
		if line == "#EXT-X-ENDLIST" {
			pl.Live = false
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		// URI line
		if pendingVariant != nil {
			pendingVariant.URL = resolveURL(baseURL, line)
			if pendingVariant.Label == "" {
				pendingVariant.Label = "Auto"
			}
			pl.Variants = append(pl.Variants, *pendingVariant)
			pendingVariant = nil
		} else {
			pendingSeg.URI = resolveURL(baseURL, line)
			if pendingSeg.KeyURI == "" {
				pendingSeg.KeyURI = curKeyURI
				pendingSeg.IV = curIV
			}
			if pendingSeg.InitURI == "" {
				pendingSeg.InitURI = curInit
			}
			pl.Segments = append(pl.Segments, pendingSeg)
			pendingSeg = hlsSegment{}
		}
	}
	sort.Slice(pl.Variants, func(i, j int) bool { return pl.Variants[i].Bandwidth > pl.Variants[j].Bandwidth })
	return pl
}

func decryptAES128(data, key, iv []byte, seq int64) ([]byte, error) {
	if len(iv) == 0 {
		iv = make([]byte, 16)
		for i := 0; i < 8; i++ {
			iv[15-i] = byte(seq >> (8 * i))
		}
	}
	if len(iv) < 16 {
		padded := make([]byte, 16)
		copy(padded[16-len(iv):], iv)
		iv = padded
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	if len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("encrypted segment size ghalat hai")
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, iv[:16]).CryptBlocks(out, data)
	// strip PKCS7 padding
	if len(out) > 0 {
		pad := int(out[len(out)-1])
		if pad > 0 && pad <= 16 && pad <= len(out) {
			out = out[:len(out)-pad]
		}
	}
	return out, nil
}

func (m *Manager) downloadBytes(ctx context.Context, d *Download, rawURL string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "GET", rawURL, nil)
		if err != nil {
			return nil, err
		}
		applyHeaders(req, d)
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
		} else {
			b, rerr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == 200 && rerr == nil {
				m.limiter.wait(len(b))
				return b, nil
			}
			lastErr = fmt.Errorf("segment server jawab: %s", resp.Status)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		time.Sleep(time.Duration(attempt+1) * 600 * time.Millisecond)
	}
	return nil, lastErr
}

// downloadHLS handles VOD playlists fully; live playlists record until
// the user presses "Stop & Save" (finalize) or Pause.
func (m *Manager) downloadHLS(ctx context.Context, d *Download) error {
	text, finalURL, err := fetchText(ctx, d, d.URL)
	if err != nil {
		return err
	}
	pl := parsePlaylist(text, finalURL)
	mediaURL := finalURL
	if pl.IsMaster {
		if len(pl.Variants) == 0 {
			return fmt.Errorf("playlist mein koi quality nahi mili")
		}
		// d.FormatID may hold a chosen variant URL; else best quality.
		chosen := pl.Variants[0]
		for _, v := range pl.Variants {
			if v.URL == d.FormatID {
				chosen = v
			}
		}
		mediaURL = chosen.URL
		text, finalURL, err = fetchText(ctx, d, mediaURL)
		if err != nil {
			return err
		}
		pl = parsePlaylist(text, finalURL)
	}
	if len(pl.Segments) == 0 {
		return fmt.Errorf("playlist mein video segments nahi mile")
	}

	dir := d.destDir()
	partPath := filepath.Join(dir, d.Filename+".part")
	segDir := partPath + ".hls"
	if err := os.MkdirAll(segDir, 0o755); err != nil {
		return err
	}

	seen := map[string]bool{}
	var ordered []string // segment file names in order
	keyCache := map[string][]byte{}
	var keyMu sync.Mutex
	getKey := func(uri string) ([]byte, error) {
		keyMu.Lock()
		defer keyMu.Unlock()
		if k, ok := keyCache[uri]; ok {
			return k, nil
		}
		k, err := m.downloadBytes(ctx, d, uri)
		if err != nil {
			return nil, err
		}
		keyCache[uri] = k
		return k, nil
	}

	isMP4 := false
	if len(pl.Segments) > 0 && (pl.Segments[0].InitURI != "" ||
		strings.Contains(strings.ToLower(pl.Segments[0].URI), ".m4s") ||
		strings.Contains(strings.ToLower(pl.Segments[0].URI), ".mp4")) {
		isMP4 = true
	}

	downloadBatch := func(segs []hlsSegment) error {
		// Init segment first (fMP4)
		var todo []hlsSegment
		for _, s := range segs {
			if seen[s.URI] {
				continue
			}
			seen[s.URI] = true
			todo = append(todo, s)
		}
		if len(todo) == 0 {
			return nil
		}
		base := len(ordered)
		names := make([]string, len(todo))
		for i := range todo {
			names[i] = fmt.Sprintf("%06d.seg", base+i)
		}
		ordered = append(ordered, names...)

		sem := make(chan struct{}, 8)
		var wg sync.WaitGroup
		errCh := make(chan error, len(todo))
		for i, s := range todo {
			wg.Add(1)
			sem <- struct{}{}
			go func(i int, s hlsSegment) {
				defer wg.Done()
				defer func() { <-sem }()
				out := filepath.Join(segDir, names[i])
				if fi, err := os.Stat(out); err == nil && fi.Size() > 0 {
					d.mu.Lock()
					d.Done += fi.Size()
					d.mu.Unlock()
					return
				}
				var buf []byte
				if s.InitURI != "" && base+i == 0 {
					init, err := m.downloadBytes(ctx, d, s.InitURI)
					if err != nil {
						errCh <- err
						return
					}
					buf = append(buf, init...)
				}
				data, err := m.downloadBytes(ctx, d, s.URI)
				if err != nil {
					errCh <- err
					return
				}
				if s.KeyURI != "" {
					key, err := getKey(s.KeyURI)
					if err != nil {
						errCh <- err
						return
					}
					data, err = decryptAES128(data, key, s.IV, s.Seq)
					if err != nil {
						errCh <- err
						return
					}
				}
				buf = append(buf, data...)
				if err := os.WriteFile(out, buf, 0o644); err != nil {
					errCh <- err
					return
				}
				d.mu.Lock()
				d.Done += int64(len(buf))
				d.mu.Unlock()
			}(i, s)
		}
		wg.Wait()
		close(errCh)
		for e := range errCh {
			if e != nil {
				return e
			}
		}
		return nil
	}

	// Total estimate from durations is unknown in bytes; show segments count via Done bytes only.
	if err := downloadBatch(pl.Segments); err != nil {
		return err
	}

	// Live: keep polling for new segments until finalize/pause.
	for pl.Live {
		d.mu.Lock()
		fin := d.finalize
		d.mu.Unlock()
		if fin || ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
		case <-time.After(4 * time.Second):
		}
		if ctx.Err() != nil {
			break
		}
		text, finalURL, err = fetchText(ctx, d, mediaURL)
		if err != nil {
			continue
		}
		pl = parsePlaylist(text, finalURL)
		if err := downloadBatch(pl.Segments); err != nil {
			return err
		}
	}
	if ctx.Err() != nil {
		d.mu.Lock()
		fin := d.finalize
		d.mu.Unlock()
		if !fin {
			return ctx.Err() // paused; segments kept for resume
		}
	}

	// Concatenate segments in order.
	out, err := os.Create(partPath)
	if err != nil {
		return err
	}
	for _, name := range ordered {
		b, err := os.ReadFile(filepath.Join(segDir, name))
		if err != nil {
			_ = out.Close()
			return err
		}
		if _, err := out.Write(b); err != nil {
			_ = out.Close()
			return err
		}
	}
	_ = out.Close()
	_ = os.RemoveAll(segDir)

	// Name/extension: .mp4 for fMP4, else .ts; convert TS->MP4 if ffmpeg exists.
	d.mu.Lock()
	base := strings.TrimSuffix(d.Filename, filepath.Ext(d.Filename))
	if isMP4 {
		d.Filename = base + ".mp4"
	} else {
		d.Filename = base + ".ts"
	}
	d.Category = "Videos"
	d.mu.Unlock()

	if !isMP4 {
		if ff := findFFmpeg(); ff != "" {
			mp4Part := partPath + ".mp4"
			cmd := exec.Command(ff, "-y", "-i", partPath, "-c", "copy", mp4Part)
			if cmd.Run() == nil {
				if fi, err := os.Stat(mp4Part); err == nil && fi.Size() > 0 {
					_ = os.Remove(partPath)
					partPath = mp4Part
					d.mu.Lock()
					d.Filename = base + ".mp4"
					d.mu.Unlock()
				}
			}
		}
	}
	d.mu.Lock()
	if fi, err := os.Stat(partPath); err == nil {
		d.Total = fi.Size()
		d.Done = fi.Size()
	}
	d.mu.Unlock()
	// finishFile expects part in same dir; our partPath may have extra suffix, rename manually.
	dir = d.destDir()
	final := uniquePath(dir, d.Filename)
	if err := os.Rename(partPath, final); err != nil {
		return err
	}
	d.mu.Lock()
	d.FinalPath = final
	d.Filename = filepath.Base(final)
	d.Status = "completed"
	d.Speed = 0
	d.mu.Unlock()
	return nil
}
