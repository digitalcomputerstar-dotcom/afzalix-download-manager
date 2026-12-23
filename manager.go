package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// onExtensionDownload is set by the Windows window to come to front.
var onExtensionDownload func()

type persistedState struct {
	Settings  Settings    `json:"settings"`
	Downloads []*Download `json:"downloads"`
}

func newManager() *Manager {
	m := &Manager{
		byID:    map[string]*Download{},
		dataDir: dataDir(),
		settings: Settings{
			Folder:        defaultDownloadFolder(),
			Connections:   16,
			MaxConcurrent: 3,
			SpeedLimitKB:  0,
		},
	}
	m.limiter = &rateLimiter{manager: m}
	_ = os.MkdirAll(m.dataDir, 0o755)
	m.load()
	_ = os.MkdirAll(m.settings.Folder, 0o755)
	go m.speedLoop()
	return m
}

func (m *Manager) statePath() string { return filepath.Join(m.dataDir, "downloads.json") }

func (m *Manager) load() {
	b, err := os.ReadFile(m.statePath())
	if err != nil {
		return
	}
	var st persistedState
	if json.Unmarshal(b, &st) != nil {
		return
	}
	if st.Settings.Folder != "" {
		m.settings = st.Settings
	}
	if m.settings.Connections < 1 {
		m.settings.Connections = 16
	}
	if m.settings.MaxConcurrent < 1 {
		m.settings.MaxConcurrent = 3
	}
	currentProxy.Store(m.settings.Proxy)
	for _, d := range st.Downloads {
		if d.Status == "downloading" || d.Status == "queued" {
			d.Status = "paused" // resume manually after restart, like IDM
		}
		d.Speed = 0
		m.downloads = append(m.downloads, d)
		m.byID[d.ID] = d
	}
}

func (m *Manager) save() {
	m.mu.Lock()
	st := persistedState{Settings: m.settings}
	for _, d := range m.downloads {
		st.Downloads = append(st.Downloads, d.snapshot())
	}
	m.mu.Unlock()
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return
	}
	tmp := m.statePath() + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, m.statePath())
	}
}

func (m *Manager) speedLoop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for range t.C {
		m.mu.Lock()
		list := append([]*Download(nil), m.downloads...)
		m.mu.Unlock()
		changed := false
		for _, d := range list {
			d.mu.Lock()
			if d.Status == "downloading" {
				d.Speed = d.Done - d.lastDone
				if d.Speed < 0 {
					d.Speed = 0
				}
				changed = true
			}
			d.lastDone = d.Done
			d.mu.Unlock()
		}
		if changed {
			m.save()
		}
		m.checkSchedule()
	}
}

type addRequest struct {
	URL         string `json:"url"`
	PageURL     string `json:"pageUrl"`
	Referer     string `json:"referer"`
	Cookie      string `json:"cookie"`
	UserAgent   string `json:"userAgent"`
	Filename    string `json:"filename"`
	Kind        string `json:"kind"`
	FormatID    string `json:"formatId"`
	Connections int    `json:"connections"`
	StartNow    *bool  `json:"startNow"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Source      string `json:"source"`
}

func (m *Manager) add(req addRequest) (*Download, error) {
	req.URL = strings.TrimSpace(req.URL)
	if req.URL == "" || (!strings.HasPrefix(req.URL, "http://") &&
		!strings.HasPrefix(req.URL, "https://") && !strings.HasPrefix(req.URL, "magnet:")) {
		return nil, fmt.Errorf("sahi http/https ya magnet link dein")
	}
	kind := req.Kind
	if kind == "" {
		switch {
		case isTorrentURL(req.URL):
			kind = "torrent"
		case isHLSURL(req.URL):
			kind = "hls"
		case isDASHURL(req.URL):
			kind = "ytdlp"
		case looksDirectFile(req.URL):
			kind = "file"
		default:
			// A web page (YouTube etc.) needs the video engine if present,
			// otherwise we still try a direct download and report clearly.
			if findYtDlp() != "" {
				kind = "ytdlp"
			} else {
				kind = "file"
			}
		}
	}
	name := sanitizeFilename(req.Filename)
	if req.Filename == "" {
		name = filenameFromURL(req.URL)
		if kind == "hls" {
			base := strings.TrimSuffix(name, filepath.Ext(name))
			if base == "" || base == "index" || base == "master" || base == "playlist" {
				base = "video"
			}
			name = base + ".ts"
		}
		if kind == "ytdlp" && !looksDirectFile(req.URL) {
			name = "video"
		}
	}
	m.mu.Lock()
	conns := req.Connections
	if conns < 1 {
		conns = m.settings.Connections
	}
	if conns > 32 {
		conns = 32
	}
	folder := m.settings.Folder
	d := &Download{
		ID: newID(), URL: req.URL, PageURL: req.PageURL, Referer: req.Referer,
		Cookie: req.Cookie, UserAgent: req.UserAgent, Filename: name,
		Folder: folder, Kind: kind, FormatID: req.FormatID,
		Status: "queued", Connections: conns, Created: time.Now(),
	}
	d.Category = categoryFor(name, kind)
	if kind == "torrent" {
		d.Category = "Torrents"
		if u, err := url.Parse(req.URL); err == nil {
			if dn := u.Query().Get("dn"); dn != "" && req.Filename == "" {
				d.Filename = sanitizeFilename(dn)
			}
		}
		if (name == "" || name == "download") && d.Filename == name {
			d.Filename = "Torrent (peers se naam aa raha hai)"
		}
	}
	if req.Category != "" {
		d.Category = req.Category
	}
	d.Description = req.Description
	if req.Username != "" {
		d.AuthHeader = "Basic " + base64.StdEncoding.EncodeToString([]byte(req.Username+":"+req.Password))
	}
	m.downloads = append([]*Download{d}, m.downloads...)
	m.byID[d.ID] = d
	m.mu.Unlock()
	// IDM-style confirmation dialog for single extension downloads.
	m.mu.Lock()
	confirm := req.Source == "extension" && !m.settings.DisableConfirm
	m.mu.Unlock()
	if confirm {
		d.mu.Lock()
		d.ConfirmPending = true
		d.Status = "paused"
		d.mu.Unlock()
	}
	m.save()
	if onExtensionDownload != nil && req.Source == "extension" {
		onExtensionDownload()
	}
	if !confirm && (req.StartNow == nil || *req.StartNow) {
		m.pump()
	}
	return d.snapshot(), nil
}

func (m *Manager) hasActive() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.activeCountLocked() > 0
}

func (m *Manager) activeCount() int {
	n := 0
	for _, d := range m.downloads {
		d.mu.Lock()
		if d.Status == "downloading" {
			n++
		}
		d.mu.Unlock()
	}
	return n
}

// pump starts queued downloads up to MaxConcurrent.
func (m *Manager) pump() {
	m.mu.Lock()
	stopped := m.settings.QueueStopped
	m.mu.Unlock()
	if stopped {
		return
	}
	for {
		m.mu.Lock()
		if m.activeCountLocked() >= m.settings.MaxConcurrent {
			m.mu.Unlock()
			return
		}
		var next *Download
		// oldest queued first
		for i := len(m.downloads) - 1; i >= 0; i-- {
			d := m.downloads[i]
			d.mu.Lock()
			if d.Status == "queued" {
				next = d
			}
			d.mu.Unlock()
			if next != nil {
				break
			}
		}
		m.mu.Unlock()
		if next == nil {
			return
		}
		m.start(next)
	}
}

func (m *Manager) activeCountLocked() int {
	n := 0
	for _, d := range m.downloads {
		d.mu.Lock()
		if d.Status == "downloading" {
			n++
		}
		d.mu.Unlock()
	}
	return n
}

func (m *Manager) start(d *Download) {
	ctx, cancel := context.WithCancel(context.Background())
	d.mu.Lock()
	if d.Status == "downloading" {
		d.mu.Unlock()
		cancel()
		return
	}
	d.cancel = cancel
	d.finalize = false
	d.Status = "downloading"
	d.Error = ""
	d.lastDone = d.Done
	d.mu.Unlock()
	m.save()
	go func() {
		var err error
		for attempt := 0; attempt < 4; attempt++ {
			switch d.Kind {
			case "hls":
				err = m.downloadHLS(ctx, d)
			case "ytdlp":
				err = m.downloadYtDlp(ctx, d)
			case "torrent":
				err = m.downloadTorrent(ctx, d)
			default:
				err = m.downloadFile(ctx, d)
			}
			if err == nil || ctx.Err() != nil {
				break
			}
			// Auto-retry network failures (IDM ki tarah), resume se aage badhta hai.
			select {
			case <-ctx.Done():
			case <-time.After(time.Duration(attempt+1) * 5 * time.Second):
			}
			if ctx.Err() != nil {
				break
			}
		}
		d.mu.Lock()
		paused := d.Status == "paused"
		d.cancel = nil
		d.Speed = 0
		d.mu.Unlock()
		if err != nil && !paused && ctx.Err() == nil {
			d.setStatus("error", friendlyErr(err))
		}
		m.save()
		m.pump()
		m.maybeShutdownPC()
	}()
}

func (m *Manager) checkSchedule() {
	m.mu.Lock()
	at := m.settings.ScheduleAt
	m.mu.Unlock()
	if at == "" {
		return
	}
	t, err := time.Parse(time.RFC3339, at)
	if err != nil || time.Now().Before(t) {
		return
	}
	m.mu.Lock()
	m.settings.ScheduleAt = ""
	m.settings.QueueStopped = false
	m.mu.Unlock()
	m.save()
	m.pump()
}

func (m *Manager) maybeShutdownPC() {
	m.mu.Lock()
	if !m.settings.ShutdownDone {
		m.mu.Unlock()
		return
	}
	for _, d := range m.downloads {
		d.mu.Lock()
		active := d.Status == "downloading" || d.Status == "queued"
		d.mu.Unlock()
		if active {
			m.mu.Unlock()
			return
		}
	}
	m.settings.ShutdownDone = false
	m.mu.Unlock()
	m.save()
	// IDM-style "turn off computer when done" (opt-in in Options).
	if runtime.GOOS == "windows" {
		_ = exec.Command("shutdown", "/s", "/t", "60", "/c", "Afzalix Download Manager: downloads complete").Start()
	} else {
		_ = exec.Command("shutdown", "-h", "+1").Start()
	}
}

func (m *Manager) addBatch(urls []string, pageURL string, startNow bool) int {
	n := 0
	for _, u := range urls {
		u = strings.TrimSpace(u)
		if u == "" {
			continue
		}
		if _, err := m.add(addRequest{URL: u, PageURL: pageURL, StartNow: &startNow}); err == nil {
			n++
		}
	}
	return n
}

func (m *Manager) updateDownload(id, filename string, connections int, category, description string) error {
	m.mu.Lock()
	d := m.byID[id]
	m.mu.Unlock()
	if d == nil {
		return fmt.Errorf("download nahi mila")
	}
	d.mu.Lock()
	if d.Status == "downloading" {
		d.mu.Unlock()
		return fmt.Errorf("download chal raha hai, pehle Stop karein")
	}
	if filename != "" {
		d.Filename = sanitizeFilename(filename)
	}
	if connections >= 1 && connections <= 32 {
		d.Connections = connections
		if d.Done == 0 {
			d.Segments = nil // re-split with new connection count
		}
	}
	if category != "" {
		d.Category = category
	}
	d.Description = description
	d.mu.Unlock()
	m.save()
	return nil
}

func friendlyErr(err error) string {
	s := err.Error()
	switch {
	case strings.Contains(s, "403"):
		return "Server ne mana kar diya (403). Page dobara khol kar extension se download karein, link expire ho sakta hai."
	case strings.Contains(s, "404"):
		return "File nahi mili (404). Link expire ya ghalat hai."
	case strings.Contains(s, "no such host"):
		return "Internet / DNS masla hai. Connection check karein."
	default:
		return s
	}
}

func (m *Manager) action(id, act string, deleteFile bool) error {
	if act == "startQueue" || act == "stopQueue" {
		m.mu.Lock()
		m.settings.QueueStopped = act == "stopQueue"
		if act == "startQueue" {
			m.settings.ScheduleAt = ""
		}
		m.mu.Unlock()
		m.save()
		if act == "startQueue" {
			m.pump()
		}
		return nil
	}
	m.mu.Lock()
	d := m.byID[id]
	m.mu.Unlock()
	if d == nil {
		return fmt.Errorf("download nahi mila")
	}
	switch act {
	case "pause":
		d.mu.Lock()
		d.Status = "paused"
		cancel := d.cancel
		d.mu.Unlock()
		if cancel != nil {
			cancel()
		}
	case "resume", "start":
		d.mu.Lock()
		if d.Status == "completed" {
			d.mu.Unlock()
			return nil
		}
		d.Status = "queued"
		d.Error = ""
		d.mu.Unlock()
		m.pump()
	case "confirmStart":
		d.mu.Lock()
		d.ConfirmPending = false
		d.Status = "queued"
		d.mu.Unlock()
		m.save()
		m.pump()
		return nil
	case "finalize": // HLS live capture: stop and save what we have
		d.mu.Lock()
		d.finalize = true
		d.mu.Unlock()
	case "delete":
		d.mu.Lock()
		cancel := d.cancel
		final := d.FinalPath
		part := filepath.Join(d.Folder, d.Category, d.Filename+".part")
		d.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		m.mu.Lock()
		delete(m.byID, id)
		for i, x := range m.downloads {
			if x.ID == id {
				m.downloads = append(m.downloads[:i], m.downloads[i+1:]...)
				break
			}
		}
		m.mu.Unlock()
		_ = os.Remove(part)
		_ = os.RemoveAll(part + ".hls")
		if deleteFile && final != "" {
			_ = os.Remove(final)
		}
	case "openFolder":
		return openFolder(d)
	default:
		return fmt.Errorf("unknown action")
	}
	m.save()
	return nil
}

func (m *Manager) state() map[string]any {
	m.mu.Lock()
	list := make([]*Download, 0, len(m.downloads))
	for _, d := range m.downloads {
		list = append(list, d.snapshot())
	}
	settings := m.settings
	m.mu.Unlock()
	return map[string]any{
		"app":       "Afzalix Download Manager",
		"version":   version,
		"downloads": list,
		"settings":  settings,
		"engine": map[string]any{
			"ytdlp":  findYtDlp() != "",
			"ffmpeg": findFFmpeg() != "",
		},
	}
}

func (m *Manager) updateSettings(s Settings) {
	m.mu.Lock()
	if s.Folder != "" {
		m.settings.Folder = s.Folder
	}
	if s.Connections >= 1 && s.Connections <= 32 {
		m.settings.Connections = s.Connections
	}
	if s.MaxConcurrent >= 1 && s.MaxConcurrent <= 10 {
		m.settings.MaxConcurrent = s.MaxConcurrent
	}
	if s.SpeedLimitKB >= 0 {
		m.settings.SpeedLimitKB = s.SpeedLimitKB
	}
	m.settings.Proxy = s.Proxy
	m.settings.DisableSound = s.DisableSound
	m.settings.ShutdownDone = s.ShutdownDone
	m.settings.DisableConfirm = s.DisableConfirm
	m.settings.FileTypes = s.FileTypes
	currentProxy.Store(s.Proxy)
	folder := m.settings.Folder
	m.mu.Unlock()
	_ = os.MkdirAll(folder, 0o755)
	m.save()
	m.pump()
}
