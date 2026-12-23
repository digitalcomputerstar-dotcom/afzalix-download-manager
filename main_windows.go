//go:build windows

package main

import (
	"context"
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

// Native Windows desktop window (own code, MIT licence).
// The download engine and extension bridge run inside this same program.
func main() {
	// Command line par link diya ho to chalti copy ko bhej do (Mister ki tarah).
	if urls := cliURLs(os.Args[1:]); len(urls) > 0 {
		all := true
		for _, u := range urls {
			if !addViaBridge(u) {
				all = false
				pendingURLs = append(pendingURLs, u)
			}
		}
		if all {
			return
		}
	}
	var appCtx context.Context
	err := wails.Run(&options.App{
		Title:            "Afzalix Download Manager",
		Width:            1180,
		Height:           720,
		MinWidth:         900,
		MinHeight:        540,
		BackgroundColour: &options.RGBA{R: 238, G: 242, B: 248, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "afzalix-download-manager",
			OnSecondInstanceLaunch: func(secondInstanceData options.SecondInstanceData) {
				for _, u := range cliURLs(secondInstanceData.Args) {
					addViaBridge(u)
				}
				if appCtx != nil {
					runtime.WindowUnminimise(appCtx)
					runtime.Show(appCtx)
				}
			},
		},
		OnStartup: func(ctx context.Context) {
			appCtx = ctx
			mgr, _, err := startBridge()
			if err != nil && err != errAlreadyRunning {
				log.Println("bridge:", err)
			}
			if mgr != nil {
				for _, u := range pendingURLs {
					_, _ = mgr.add(addRequest{URL: u})
				}
				pendingURLs = nil
			}
			// Extension se download aaye to window saamne aa jaye (IDM ki tarah).
			onExtensionDownload = func() {
				runtime.WindowUnminimise(ctx)
				runtime.Show(ctx)
			}
		},
		OnBeforeClose: func(ctx context.Context) bool {
			// Chalti downloads hon to pehle poochho (IDM ki tarah).
			if bridgeManager != nil && bridgeManager.hasActive() {
				choice, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
					Type:          runtime.QuestionDialog,
					Title:         "Afzalix Download Manager",
					Message:       "Downloads chal rahi hain. Band karne se wo pause ho jayengi.\n\nBand kar dein?",
					Buttons:       []string{"Band kar dein", "Nahi, chalne dein"},
					DefaultButton: "Nahi, chalne dein",
					CancelButton:  "Nahi, chalne dein",
				})
				if err == nil && choice != "Band kar dein" {
					return true // close roko
				}
			}
			return false
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			Theme:                windows.Light,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
