package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	goruntime "runtime"
	"time"

	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"tailscale.com/client/local"

	"github.com/ArturCousseau/taildropper/internal/clipboard"
	"github.com/ArturCousseau/taildropper/internal/devices"
	"github.com/ArturCousseau/taildropper/internal/install"
	"github.com/ArturCousseau/taildropper/internal/send"
	"github.com/ArturCousseau/taildropper/internal/staging"
	"github.com/ArturCousseau/taildropper/internal/window"
)

// Item is a file queued for sending.
type Item struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	// Kind is "file" for files the user picked, dropped or copied, and
	// "text" or "image" for pasted content saved as a file.
	Kind string `json:"kind"`
}

// Added is the result of adding files: the ones that can be sent and the
// paths that were skipped (folders, unreadable files).
type Added struct {
	Items   []Item   `json:"items"`
	Skipped []string `json:"skipped"`
}

// App holds the methods bound to the frontend.
type App struct {
	ctx context.Context
	lc  local.Client
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// The window exists but isn't on screen yet: adjust it now so the macOS
	// buttons never show.
	window.Prepare()
	// The window is how to get the receiver back after quitting it.
	go func() {
		if err := install.StartReceiver(); err != nil {
			log.Printf("starting the receiver: %v", err)
		}
	}()
}

func (a *App) domReady(ctx context.Context) {
	window.Prepare()
}

// onSecondInstance brings the window forward when taildropper is launched
// again while it is open.
func (a *App) onSecondInstance(options.SecondInstanceData) {
	runtime.WindowUnminimise(a.ctx)
	runtime.Show(a.ctx)
	runtime.WindowShow(a.ctx)
}

// AddPaths turns dropped or picked paths into items.
func (a *App) AddPaths(paths []string) Added {
	var added Added
	for _, p := range paths {
		item, err := statItem(p, "file")
		if err != nil {
			added.Skipped = append(added.Skipped, filepath.Base(p))
			continue
		}
		added.Items = append(added.Items, item)
	}
	return added
}

// Paste reads the clipboard: copied files are added as they are, an image or
// text is saved as a file first.
func (a *App) Paste() (Added, error) {
	c, err := clipboard.Read()
	if err != nil {
		return Added{}, err
	}
	if len(c.Files) > 0 {
		return a.AddPaths(c.Files), nil
	}
	if c.Empty() {
		return Added{}, errors.New("the clipboard is empty")
	}

	dir, err := staging.Dir()
	if err != nil {
		return Added{}, err
	}
	var path, kind string
	if len(c.PNG) > 0 {
		path, err = staging.SavePNG(dir, c.PNG, time.Now())
		kind = "image"
	} else {
		path, err = staging.SaveText(dir, c.Text, a.selfName(), time.Now())
		kind = "text"
	}
	if err != nil {
		return Added{}, err
	}
	item, err := statItem(path, kind)
	if err != nil {
		return Added{}, err
	}
	return Added{Items: []Item{item}}, nil
}

// SelectFiles opens the file picker.
func (a *App) SelectFiles() (Added, error) {
	paths, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Files to Send",
	})
	if err != nil {
		return Added{}, err
	}
	return a.AddPaths(paths), nil
}

// Devices lists the user's devices from the local tailscaled.
func (a *App) Devices() (devices.List, error) {
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Second)
	defer cancel()
	list, err := devices.Load(ctx, &a.lc)
	if err != nil {
		return devices.List{}, fmt.Errorf("can't reach Tailscale: %w", err)
	}
	return list, nil
}

// Send sends the files to the device, emitting "send:progress" events with a
// send.Progress, and removes pasted text and images once they are sent.
func (a *App) Send(device string, paths []string) error {
	var last time.Time
	lastIndex := 0
	err := send.Files(a.ctx, &a.lc, device, paths, func(p send.Progress) {
		// A few updates per second are enough for a progress bar.
		if p.Index == lastIndex && p.Sent < p.Total && time.Since(last) < 50*time.Millisecond {
			return
		}
		last, lastIndex = time.Now(), p.Index
		runtime.EventsEmit(a.ctx, "send:progress", p)
	})
	if errors.Is(err, send.ErrAccessDenied) && goruntime.GOOS == "linux" {
		return fmt.Errorf("%w. Run once: sudo tailscale set --operator=$USER", err)
	}
	if err != nil {
		return err
	}
	if dir, err := staging.Dir(); err == nil {
		staging.Clean(dir, paths)
	}
	return nil
}

// selfName returns this machine's name for the text file names, or "" when
// tailscaled can't tell; the text is still sent, without a sender.
func (a *App) selfName() string {
	ctx, cancel := context.WithTimeout(a.ctx, 2*time.Second)
	defer cancel()
	name, _ := devices.SelfName(ctx, &a.lc)
	return name
}

// Close quits the app.
func (a *App) Close() {
	runtime.Quit(a.ctx)
}

func statItem(path, kind string) (Item, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Item{}, err
	}
	if !info.Mode().IsRegular() {
		return Item{}, fmt.Errorf("%s is not a regular file", path)
	}
	return Item{Path: path, Name: info.Name(), Size: info.Size(), Kind: kind}, nil
}
