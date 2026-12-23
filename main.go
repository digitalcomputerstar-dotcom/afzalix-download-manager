package main

import (
	"bytes"
	"encoding/json"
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

// pendingURLs are links passed on the command line / second launch.
var pendingURLs []string

func cliURLs(args []string) []string {
	var out []string
	for _, a := range args {
		if len(a) > 4 && (a[:4] == "http" || a[:7] == "magnet:") {
			out = append(out, a)
		}
	}
	return out
}

// addViaBridge sends a link to the already-running copy. True if done.
func addViaBridge(url string) bool {
	port := os.Getenv("ADM_PORT")
	if port == "" {
		port = defaultPort
	}
	body, _ := json.Marshal(map[string]any{"url": url})
	req, err := http.NewRequest("POST", "http://127.0.0.1:"+port+"/api/add", bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ADM-Client", "cli")
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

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
