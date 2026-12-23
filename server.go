package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

//go:embed frontend/dist/index.html
var dashboardHTML []byte

type server struct {
	m *Manager
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// guard: only local host, and POSTs must carry our client header
// (a random website cannot set it without a CORS preflight we refuse).
func (s *server) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if !strings.HasPrefix(host, "127.0.0.1") && !strings.HasPrefix(host, "localhost") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		allowedOrigin := origin == "" ||
			strings.HasPrefix(origin, "http://wails.localhost") ||
			strings.HasPrefix(origin, "https://wails.localhost") ||
			strings.HasPrefix(origin, "chrome-extension://") ||
			strings.HasPrefix(origin, "moz-extension://") ||
			strings.HasPrefix(origin, "http://127.0.0.1") ||
			strings.HasPrefix(origin, "http://localhost")
		if r.Method == http.MethodOptions {
			if !allowedOrigin {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-ADM-Client")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if allowedOrigin && origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		if r.Method == http.MethodPost && r.Header.Get("X-ADM-Client") == "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.guard(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(dashboardHTML)
	}))
	mux.HandleFunc("/api/ping", s.guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"app": "Afzalix Download Manager", "version": version, "ok": true})
	}))
	mux.HandleFunc("/api/state", s.guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.m.state())
	}))
	mux.HandleFunc("/api/add", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var req addRequest
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			writeJSON(w, 400, map[string]any{"error": "ghalat request"})
			return
		}
		d, err := s.m.add(req)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "download": d})
	}))
	mux.HandleFunc("/api/action", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID         string `json:"id"`
			Action     string `json:"action"`
			DeleteFile bool   `json:"deleteFile"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			writeJSON(w, 400, map[string]any{"error": "ghalat request"})
			return
		}
		if err := s.m.action(req.ID, req.Action, req.DeleteFile); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/settings", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var st Settings
		if json.NewDecoder(r.Body).Decode(&st) != nil {
			writeJSON(w, 400, map[string]any{"error": "ghalat request"})
			return
		}
		s.m.updateSettings(st)
		writeJSON(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/update-check", s.guard(s.updateCheck))
	mux.HandleFunc("/api/install-engine", s.guard(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
		defer cancel()
		if err := installYtDlp(ctx); err != nil {
			writeJSON(w, 500, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/probe", s.guard(s.handleProbe))
	mux.HandleFunc("/api/add-batch", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URLs     []string `json:"urls"`
			PageURL  string   `json:"pageUrl"`
			StartNow *bool    `json:"startNow"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			writeJSON(w, 400, map[string]any{"error": "ghalat request"})
			return
		}
		start := req.StartNow == nil || *req.StartNow
		n := s.m.addBatch(req.URLs, req.PageURL, start)
		writeJSON(w, 200, map[string]any{"ok": true, "added": n})
	}))
	mux.HandleFunc("/api/export", s.guard(func(w http.ResponseWriter, r *http.Request) {
		st := s.m.state()
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=afzalix-downloads.txt")
		for _, d := range st["downloads"].([]*Download) {
			fmt.Fprintln(w, d.URL)
		}
	}))
	mux.HandleFunc("/api/update", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID          string `json:"id"`
			Filename    string `json:"filename"`
			Connections int    `json:"connections"`
			Category    string `json:"category"`
			Description string `json:"description"`
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			writeJSON(w, 400, map[string]any{"error": "ghalat request"})
			return
		}
		if err := s.m.updateDownload(req.ID, req.Filename, req.Connections, req.Category, req.Description); err != nil {
			writeJSON(w, 400, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/schedule", s.guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			At string `json:"at"` // RFC3339 or empty to clear
		}
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			writeJSON(w, 400, map[string]any{"error": "ghalat request"})
			return
		}
		s.m.mu.Lock()
		s.m.settings.ScheduleAt = req.At
		if req.At != "" {
			s.m.settings.QueueStopped = true // queue waits for the scheduled time
		}
		s.m.mu.Unlock()
		s.m.save()
		writeJSON(w, 200, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/api/shutdown", s.guard(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true})
		go func() {
			time.Sleep(300 * time.Millisecond)
			os.Exit(0)
		}()
	}))
	return mux
}

type probeOption struct {
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	FormatID string `json:"formatId,omitempty"`
	URL      string `json:"url,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

func versionNewer(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		var x, y int
		if i < len(pa) {
			fmt.Sscanf(pa[i], "%d", &x)
		}
		if i < len(pb) {
			fmt.Sscanf(pb[i], "%d", &y)
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func (s *server) updateCheck(w http.ResponseWriter, r *http.Request) {
	req, _ := http.NewRequestWithContext(r.Context(), "GET",
		"https://api.github.com/repos/digitalcomputerstar-dotcom/afzalix-download-manager/releases/latest", nil)
	resp, err := httpClient.Do(req)
	if err != nil {
		writeJSON(w, 200, map[string]any{"ok": false, "current": version})
		return
	}
	defer resp.Body.Close()
	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&rel)
	latest := strings.TrimPrefix(rel.TagName, "v")
	writeJSON(w, 200, map[string]any{
		"ok": true, "current": version, "latest": latest,
		"updateAvailable": versionNewer(latest, version), "url": rel.HTMLURL,
	})
}

func (s *server) handleProbe(w http.ResponseWriter, r *http.Request) {
	var req addRequest
	if json.NewDecoder(r.Body).Decode(&req) != nil || strings.TrimSpace(req.URL) == "" {
		writeJSON(w, 400, map[string]any{"error": "link dein"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()
	d := &Download{URL: req.URL, PageURL: req.PageURL, Referer: req.Referer, Cookie: req.Cookie, UserAgent: req.UserAgent}

	// HLS: list qualities
	if isHLSURL(req.URL) {
		text, finalURL, err := fetchText(ctx, d, req.URL)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyErr(err)})
			return
		}
		pl := parsePlaylist(text, finalURL)
		var opts []probeOption
		if pl.IsMaster {
			for _, v := range pl.Variants {
				opts = append(opts, probeOption{Label: v.Label, Kind: "hls", FormatID: v.URL})
			}
		} else {
			opts = append(opts, probeOption{Label: fmt.Sprintf("Video stream (%d segments)", len(pl.Segments)), Kind: "hls"})
		}
		writeJSON(w, 200, map[string]any{"title": filenameFromURL(req.URL), "options": opts})
		return
	}

	// Direct file
	if looksDirectFile(req.URL) {
		pr, err := s.m.probeFile(ctx, d)
		if err != nil {
			writeJSON(w, 400, map[string]any{"error": friendlyErr(err)})
			return
		}
		name := pr.Filename
		if name == "" {
			name = filenameFromURL(req.URL)
		}
		writeJSON(w, 200, map[string]any{
			"title": name,
			"options": []probeOption{
				{Label: fmt.Sprintf("Direct download · %s", humanBytes(pr.Total)), Kind: "file", Size: pr.Total},
			},
		})
		return
	}

	// Web page video (YouTube etc.) via yt-dlp
	if findYtDlp() == "" {
		writeJSON(w, 200, map[string]any{
			"title":       "Video engine chahiye",
			"needsEngine": true,
			"options":     []probeOption{},
		})
		return
	}
	info, err := probeYtDlp(ctx, req.URL)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": friendlyErr(err)})
		return
	}
	// Build clean quality options: best per height (video+audio merged by yt-dlp),
	// plus audio-only. Format selector bv*[height<=H]+ba/b[height<=H]
	heights := map[int]bool{}
	var hs []int
	var bestAudio *ytFormat
	for i, f := range info.Formats {
		if f.VCodec != "" && f.VCodec != "none" && f.Height > 0 && !heights[f.Height] {
			heights[f.Height] = true
			hs = append(hs, f.Height)
		}
		if (f.VCodec == "" || f.VCodec == "none") && f.ACodec != "" && f.ACodec != "none" {
			if bestAudio == nil || f.TBR > bestAudio.TBR {
				bestAudio = &info.Formats[i]
			}
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(hs)))
	var opts []probeOption
	opts = append(opts, probeOption{Label: "Best quality (auto)", Kind: "ytdlp", FormatID: "bv*+ba/b"})
	for _, h := range hs {
		opts = append(opts, probeOption{
			Label:    fmt.Sprintf("%dp", h),
			Kind:     "ytdlp",
			FormatID: fmt.Sprintf("bv*[height<=%d]+ba/b[height<=%d]", h, h),
		})
	}
	if bestAudio != nil {
		opts = append(opts, probeOption{Label: "Sirf audio (MP3 jaisa)", Kind: "ytdlp", FormatID: "ba/b"})
	}
	writeJSON(w, 200, map[string]any{"title": info.Title, "options": opts})
}
