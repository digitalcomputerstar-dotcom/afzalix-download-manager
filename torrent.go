package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
)

// Torrent/magnet support, Mister Download Manager ki tarah: torrent bhi
// usi list mein aata hai, queue/scheduler ke saath chalta hai, pause/resume
// hota hai. Download mukammal honay par seeding band (default).
func isTorrentURL(raw string) bool {
	l := strings.ToLower(raw)
	return strings.HasPrefix(l, "magnet:") || strings.HasSuffix(strings.Split(l, "?")[0], ".torrent")
}

func (m *Manager) downloadTorrent(ctx context.Context, d *Download) error {
	dir := filepath.Join(d.Folder, "Torrents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	cfg := torrent.NewDefaultClientConfig()
	cfg.DataDir = dir
	cfg.Seed = false
	cfg.NoUpload = true // sirf download; seeding default band
	cfg.ListenPort = 0  // random port, takraav nahi
	client, err := torrent.NewClient(cfg)
	if err != nil {
		return fmt.Errorf("torrent engine start nahi hua: %w", err)
	}
	defer client.Close()

	var t *torrent.Torrent
	if strings.HasPrefix(strings.ToLower(d.URL), "magnet:") {
		t, err = client.AddMagnet(d.URL)
		if err != nil {
			return fmt.Errorf("magnet link sahi nahi: %w", err)
		}
	} else {
		// .torrent file ka link: pehle metainfo lao, phir add karo.
		req, rerr := http.NewRequestWithContext(ctx, "GET", d.URL, nil)
		if rerr != nil {
			return rerr
		}
		resp, rerr := httpClient.Do(req)
		if rerr != nil {
			return rerr
		}
		data, rerr := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		_ = resp.Body.Close()
		if rerr != nil || resp.StatusCode != 200 {
			return fmt.Errorf(".torrent file nahi mili (%s)", resp.Status)
		}
		mi, rerr := metainfo.Load(bytes.NewReader(data))
		if rerr != nil {
			return fmt.Errorf(".torrent file sahi nahi: %w", rerr)
		}
		t, err = client.AddTorrent(mi)
		if err != nil {
			return err
		}
	}

	// Peers se file list (metadata) ka intezaar.
	select {
	case <-t.GotInfo():
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(3 * time.Minute):
		return fmt.Errorf("torrent ke peers se jawab nahi aaya — link mein trackers hain? Network BitTorrent rok to nahi raha? Resume se dobara try karein")
	}

	d.mu.Lock()
	if t.Name() != "" {
		d.Filename = sanitizeFilename(t.Name())
	}
	d.Total = t.Length()
	d.mu.Unlock()
	m.save()

	t.DownloadAll()
	var lastDone int64
	lastAt := time.Now()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
		done := t.BytesCompleted()
		now := time.Now()
		d.mu.Lock()
		d.Done = done
		d.Total = t.Length()
		if secs := now.Sub(lastAt).Seconds(); secs > 0 {
			d.Speed = int64(float64(done-lastDone) / secs)
		}
		d.mu.Unlock()
		lastDone, lastAt = done, now
		if t.Length() > 0 && done >= t.Length() {
			d.mu.Lock()
			d.FinalPath = filepath.Join(dir, t.Name())
			d.Speed = 0
			d.mu.Unlock()
			return nil
		}
	}
}
