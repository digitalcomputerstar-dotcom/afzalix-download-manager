//go:build !windows

package main

import (
	"fmt"
	"time"
)

// Development/server mode for non-Windows (the shipped app is the
// native Windows window in main_windows.go).
func main() {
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
	openBrowser(url)
	select {}
}
