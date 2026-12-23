//go:build !windows

package main

import (
	"fmt"
	"os"
	"time"
)

// Development/server mode for non-Windows (the shipped app is the
// native Windows window in main_windows.go).
func main() {
	if urls := cliURLs(os.Args[1:]); len(urls) > 0 {
		all := true
		for _, u := range urls {
			if !addViaBridge(u) {
				all = false
				pendingURLs = append(pendingURLs, u)
			}
		}
		if all {
			fmt.Println("Download queue mein add ho gaya.")
			return
		}
	}
	m, port, err := startBridge()
	url := "http://127.0.0.1:" + port + "/"
	if err == errAlreadyRunning {
		openBrowser(url)
		return
	}
	if err != nil {
		fmt.Println("Afzalix Download Manager start nahi ho saka:", err)
		time.Sleep(3 * time.Second)
		return
	}
	fmt.Println("Afzalix Download Manager", version, "chal raha hai:", url)
	fmt.Println("Downloads:", m.settings.Folder)
	for _, u := range pendingURLs {
		_, _ = m.add(addRequest{URL: u})
	}
	openBrowser(url)
	select {}
}
