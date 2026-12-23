package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type probeResult struct {
	Total       int64
	AcceptRange bool
	Filename    string
	ContentType string
}

func (m *Manager) probeFile(ctx context.Context, d *Download) (*probeResult, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", d.URL, nil)
	if err != nil {
		return nil, err
	}
	applyHeaders(req, d)
	req.Header.Set("Range", "bytes=0-0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return nil, fmt.Errorf("server jawab: %s", resp.Status)
	}
	pr := &probeResult{ContentType: resp.Header.Get("Content-Type")}
	pr.Filename = filenameFromDisposition(resp.Header.Get("Content-Disposition"))
	if resp.StatusCode == 206 {
		pr.AcceptRange = true
		if total, ok := parseContentRange(resp.Header.Get("Content-Range")); ok {
			pr.Total = total
		}
	} else if resp.ContentLength > 0 {
		pr.Total = resp.ContentLength
	}
	return pr, nil
}

func (d *Download) destDir() string {
	dir := filepath.Join(d.Folder, d.Category)
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (m *Manager) downloadFile(ctx context.Context, d *Download) error {
	pr, err := m.probeFile(ctx, d)
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.ResumeOK = pr.AcceptRange
	// Prefer the server's real filename on first start.
	if pr.Filename != "" && d.Done == 0 && len(d.Segments) == 0 {
		d.Filename = pr.Filename
		d.Category = categoryFor(d.Filename, d.Kind)
	}
	if pr.Total > 0 {
		d.Total = pr.Total
	}
	d.mu.Unlock()

	dir := d.destDir()
	partPath := filepath.Join(dir, d.Filename+".part")

	if pr.AcceptRange && pr.Total > 1024*1024 && d.Connections > 1 {
		return m.downloadSegmented(ctx, d, partPath, pr.Total)
	}
	return m.downloadSingle(ctx, d, partPath, pr)
}

func (m *Manager) finishFile(d *Download, partPath string) error {
	dir := filepath.Dir(partPath)
	final := uniquePath(dir, d.Filename)
	if err := os.Rename(partPath, final); err != nil {
		return err
	}
	d.mu.Lock()
	d.FinalPath = final
	d.Filename = filepath.Base(final)
	d.Status = "completed"
	d.Speed = 0
	if d.Total > 0 {
		d.Done = d.Total
	}
	d.mu.Unlock()
	return nil
}

func (m *Manager) downloadSingle(ctx context.Context, d *Download, partPath string, pr *probeResult) error {
	var existing int64
	if fi, err := os.Stat(partPath); err == nil {
		existing = fi.Size()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", d.URL, nil)
	if err != nil {
		return err
	}
	applyHeaders(req, d)
	resume := existing > 0 && pr.AcceptRange
	if resume {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", existing))
	} else {
		existing = 0
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return fmt.Errorf("server jawab: %s", resp.Status)
	}
	if resume && resp.StatusCode == 200 {
		resume = false
		existing = 0
	}
	flags := os.O_CREATE | os.O_WRONLY
	if resume {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(partPath, flags, 0o644)
	if err != nil {
		return err
	}
	d.mu.Lock()
	d.Done = existing
	if resp.ContentLength > 0 && !resume {
		d.Total = resp.ContentLength
	}
	d.mu.Unlock()
	err = copyWithProgress(f, resp.Body, func(n int) {
		d.mu.Lock()
		d.Done += int64(n)
		d.mu.Unlock()
	}, m.limiter)
	_ = f.Close()
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return m.finishFile(d, partPath)
}

func splitSegments(total int64, n int, existing []Segment) []Segment {
	if len(existing) > 0 {
		// Validate the saved layout still covers the file.
		var covered int64
		for _, s := range existing {
			covered += s.End - s.Start + 1
		}
		if covered == total {
			return existing
		}
	}
	if int64(n) > total/(256*1024) {
		n = int(total / (256 * 1024))
	}
	if n < 1 {
		n = 1
	}
	segs := make([]Segment, n)
	chunk := total / int64(n)
	for i := 0; i < n; i++ {
		start := int64(i) * chunk
		end := start + chunk - 1
		if i == n-1 {
			end = total - 1
		}
		segs[i] = Segment{Start: start, End: end}
	}
	return segs
}

func (m *Manager) downloadSegmented(ctx context.Context, d *Download, partPath string, total int64) error {
	d.mu.Lock()
	d.Segments = splitSegments(total, d.Connections, d.Segments)
	segs := d.Segments
	var done int64
	for _, s := range segs {
		done += s.Done
	}
	d.Done = done
	d.Total = total
	d.mu.Unlock()

	f, err := os.OpenFile(partPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.Size() != total {
		// Fresh file or layout changed: size it up front (sparse where supported).
		if done == 0 {
			if err := f.Truncate(total); err != nil {
				return err
			}
		}
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(segs))
	for i := range segs {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if err := m.downloadSegment(ctx, d, f, idx); err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	m.save()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	d.mu.Lock()
	complete := true
	for _, s := range d.Segments {
		if s.Done < s.End-s.Start+1 {
			complete = false
		}
	}
	d.mu.Unlock()
	if !complete {
		return fmt.Errorf("download adhoora reh gaya, Resume dabayein")
	}
	_ = f.Close()
	return m.finishFile(d, partPath)
}

func (m *Manager) downloadSegment(ctx context.Context, d *Download, f *os.File, idx int) error {
	var lastErr error
	for attempt := 0; attempt < 6; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		d.mu.Lock()
		seg := d.Segments[idx]
		d.mu.Unlock()
		segLen := seg.End - seg.Start + 1
		if seg.Done >= segLen {
			return nil
		}
		start := seg.Start + seg.Done
		req, err := http.NewRequestWithContext(ctx, "GET", d.URL, nil)
		if err != nil {
			return err
		}
		applyHeaders(req, d)
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, seg.End))
		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		if resp.StatusCode != 206 {
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("server jawab: %s", resp.Status)
			time.Sleep(time.Duration(attempt+1) * time.Second)
			continue
		}
		buf := make([]byte, 64*1024)
		offset := start
		for {
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				// Never write past this segment's end.
				remain := seg.End - offset + 1
				write := int64(n)
				if write > remain {
					write = remain
				}
				m.limiter.wait(int(write))
				if _, werr := f.WriteAt(buf[:write], offset); werr != nil {
					_ = resp.Body.Close()
					return werr
				}
				offset += write
				d.mu.Lock()
				d.Segments[idx].Done += write
				d.Done += write
				d.mu.Unlock()
				if offset > seg.End {
					break
				}
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				lastErr = rerr
				break
			}
		}
		_ = resp.Body.Close()
		d.mu.Lock()
		finished := d.Segments[idx].Done >= segLen
		d.mu.Unlock()
		if finished {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		time.Sleep(time.Duration(attempt+1) * 700 * time.Millisecond)
	}
	if lastErr != nil {
		return lastErr
	}
	return fmt.Errorf("segment download fail ho gaya")
}

var _ = strconv.Itoa
var _ = strings.TrimSpace
