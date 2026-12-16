package main

import (
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

// AppKit, and so Wails and the receiver on macOS, must run on the main
// thread.
func init() {
	runtime.LockOSThread()
}

func main() {
	if len(os.Args) > 1 {
		if command, ok := commands[os.Args[1]]; ok {
			command(os.Args[2:])
			return
		}
	}
	runWindow()
}

func runWindow() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "taildropper",
		Width:     480,
		Height:    340,
		MinWidth:  360,
		MinHeight: 260,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 0x1e, G: 0x1e, B: 0x1e, A: 255},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		Bind: []any{app},
		// Only one window: the shortcut pressed again brings it forward. The
		// receiver doesn't take part, so on macOS the shortcut must open a
		// new instance (open -n) next to it.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "com.wails.taildropper.window",
			OnSecondInstanceLaunch: app.onSecondInstance,
		},
		Mac: &mac.Options{
			TitleBar:   mac.TitleBarHiddenInset(),
			Appearance: mac.NSAppearanceNameDarkAqua,
		},
		Linux: &linux.Options{
			// Also the Wayland app_id, for window rules.
			ProgramName: "taildropper",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
