package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const version = "1.2.1"
const defaultPort = "17890"

type Settings struct {
	Folder         string `json:"folder"`
	Connections    int    `json:"connections"`
	MaxConcurrent  int    `json:"maxConcurrent"`
	SpeedLimitKB   int64  `json:"speedLimitKB"` // 0 = unlimited
	QueueStopped   bool   `json:"queueStopped"`
	ScheduleAt     string `json:"scheduleAt,omitempty"` // RFC3339, queue starts then
	Proxy          string `json:"proxy,omitempty"`
	DisableSound   bool   `json:"disableSound"`
	ShutdownDone   bool   `json:"shutdownWhenDone"`
	DisableConfirm bool   `json:"disableConfirm"`
	FileTypes      string `json:"fileTypes,omitempty"`
}

type Segment struct {
	Start int64 `json:"start"`
	End   int64 `json:"end"` // inclusive
	Done  int64 `json:"done"`
}

type Download struct {
	ID             string    `json:"id"`
	URL            string    `json:"url"`
	PageURL        string    `json:"pageUrl,omitempty"`
	Referer        string    `json:"referer,omitempty"`
	Cookie         string    `json:"-"`
	UserAgent      string    `json:"-"`
	AuthHeader     string    `json:"-"`
	Description    string    `json:"description,omitempty"`
	ResumeOK       bool      `json:"resumeOk"`
	ConfirmPending bool      `json:"confirmPending,omitempty"`
	Filename       string    `json:"filename"`
	Folder         string    `json:"folder"`
	Category       string    `json:"category"`
	Kind           string    `json:"kind"` // file | hls | ytdlp
	FormatID       string    `json:"formatId,omitempty"`
	Status         string    `json:"status"` // queued|downloading|paused|completed|error
	Total          int64     `json:"total"`
	Done           int64     `json:"done"`
	Speed          int64     `json:"speed"`
	Connections    int       `json:"connections"`
	Error          string    `json:"error,omitempty"`
	Created        time.Time `json:"created"`
	Segments       []Segment `json:"segments,omitempty"`
	FinalPath      string    `json:"finalPath,omitempty"`

	mu       sync.Mutex
	cancel   context.CancelFunc
	finalize bool // HLS live: stop capturing and save
	lastDone int64
}

func (d *Download) snapshot() *Download {
	d.mu.Lock()
	defer d.mu.Unlock()
	c := &Download{
		ID: d.ID, URL: d.URL, PageURL: d.PageURL, Referer: d.Referer,
		Filename: d.Filename, Folder: d.Folder, Category: d.Category,
		Kind: d.Kind, FormatID: d.FormatID, Status: d.Status,
		Total: d.Total, Done: d.Done, Speed: d.Speed,
		Connections: d.Connections, Error: d.Error, Created: d.Created,
		FinalPath: d.FinalPath, Description: d.Description, ResumeOK: d.ResumeOK, ConfirmPending: d.ConfirmPending,
	}
	if d.Segments != nil {
		c.Segments = append([]Segment(nil), d.Segments...)
	}
	return c
}

func (d *Download) setStatus(s, errMsg string) {
	d.mu.Lock()
	d.Status = s
	if errMsg != "" || s != "error" {
		d.Error = errMsg
	}
	if s != "downloading" {
		d.Speed = 0
	}
	d.mu.Unlock()
}

type Manager struct {
	mu        sync.Mutex
	downloads []*Download
	byID      map[string]*Download
	settings  Settings
	dataDir   string
	limiter   *rateLimiter
}

func defaultDownloadFolder() string {
	if v := os.Getenv("ADM_DOWNLOAD_DIR"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "Afzalix Download Manager"
	}
	return filepath.Join(home, "Downloads", "Afzalix Download Manager")
}

func dataDir() string {
	if v := os.Getenv("ADM_DATA_DIR"); v != "" {
		return v
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return ".avd-data"
	}
	return filepath.Join(cfg, "AfzalixDownloadManager")
}

func categoryFor(name, kind string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".mp4", ".webm", ".mkv", ".mov", ".avi", ".ts", ".m4v", ".flv", ".wmv":
		return "Videos"
	case ".mp3", ".m4a", ".aac", ".ogg", ".wav", ".flac":
		return "Audio"
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt":
		return "Documents"
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".iso":
		return "Compressed"
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg":
		return "Pictures"
	case ".exe", ".msi", ".apk":
		return "Programs"
	}
	if kind == "hls" || kind == "ytdlp" {
		return "Videos"
	}
	return "Other"
}
