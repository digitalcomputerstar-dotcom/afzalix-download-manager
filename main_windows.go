//go:build windows

package main

import (
	"context"
	"embed"
	"log"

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
				if appCtx != nil {
					runtime.WindowUnminimise(appCtx)
					runtime.Show(appCtx)
				}
			},
		},
		OnStartup: func(ctx context.Context) {
			appCtx = ctx
			if _, _, err := startBridge(); err != nil && err != errAlreadyRunning {
				log.Println("bridge:", err)
			}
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
