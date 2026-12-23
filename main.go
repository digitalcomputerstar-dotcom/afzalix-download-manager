package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

// startBridge runs the local extension bridge (127.0.0.1 only).
// The browser extension and the app window both talk to it.
func startBridge() (*Manager, string, error) {
	port := os.Getenv("ADM_PORT")
	if port == "" {
		port = defaultPort
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		// Another copy already running: verify it is us.
		client := &http.Client{Timeout: 2 * time.Second}
		if resp, err2 := client.Get("http://127.0.0.1:" + port + "/api/ping"); err2 == nil {
			b, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == 200 && len(b) > 0 {
				return nil, port, errAlreadyRunning
			}
		}
		return nil, port, err
	}
	m := newManager()
	bridgeManager = m
	s := &server{m: m}
	go func() {
		srv := &http.Server{Handler: s.routes()}
		_ = srv.Serve(ln)
	}()
	return m, port, nil
}

var bridgeManager *Manager

var errAlreadyRunning = fmt.Errorf("already running")

func openBrowser(url string) {
	if os.Getenv("ADM_NO_BROWSER") == "1" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func openFolder(d *Download) error {
	dir := d.Folder
	if d.FinalPath != "" {
		dir = filepath.Dir(d.FinalPath)
	} else {
		dir = filepath.Join(d.Folder, d.Category)
	}
	_ = os.MkdirAll(dir, 0o755)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		if d.FinalPath != "" {
			cmd = exec.Command("explorer", "/select,", d.FinalPath)
		} else {
			cmd = exec.Command("explorer", dir)
		}
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	return cmd.Start()
}
