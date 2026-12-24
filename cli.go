package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/ArturCousseau/taildropper/internal/install"
	"github.com/ArturCousseau/taildropper/internal/mainloop"
	"github.com/ArturCousseau/taildropper/internal/menubar"
	"github.com/ArturCousseau/taildropper/internal/receive"
	"github.com/ArturCousseau/taildropper/internal/shortcut"
)

// commands are the subcommands; without one, taildropper opens the window.
var commands = map[string]func(args []string){
	"receive":   receiveCommand,
	"install":   installCommand,
	"uninstall": uninstallCommand,
	"version":   versionCommand,
}

func receiveCommand(args []string) {
	fs := flag.NewFlagSet("receive", flag.ExitOnError)
	dir := fs.String("dir", "", "folder for received files (default: Downloads)")
	key := fs.String("shortcut", shortcut.Default, `macOS: shortcut that opens the window, e.g. "cmd+shift+c", or "none"`)
	fs.Parse(args)

	sc, err := parseShortcut(*key)
	if err != nil {
		log.Fatal(err)
	}
	d, err := dirOrDefault(*dir)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		log.Fatal(err)
	}
	log.Printf("receiving in %s", d)
	menubar.Setup(d, sc)
	mainloop.Run(func() error {
		return receive.Run(context.Background(), d)
	})
}

func installCommand(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	dir := fs.String("dir", "", "folder for received files (default: Downloads)")
	key := fs.String("shortcut", "", `macOS: shortcut that opens the window, e.g. "cmd+shift+c", or "none" (default "`+shortcut.Default+`")`)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: taildropper install [--dir folder] [--shortcut keys]")
		fmt.Fprintln(fs.Output(), "Installs taildropper and starts the service that receives files.")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	d := *dir
	if d != "" {
		abs, err := filepath.Abs(d)
		if err != nil {
			log.Fatal(err)
		}
		d = abs
	}
	if *key != "" {
		if _, err := parseShortcut(*key); err != nil {
			log.Fatal(err)
		}
	}
	if err := install.Install(d, *key); err != nil {
		log.Fatal(err)
	}
}

func uninstallCommand(args []string) {
	if err := install.Uninstall(); err != nil {
		log.Fatal(err)
	}
}

func versionCommand(args []string) {
	info, _ := debug.ReadBuildInfo() // nil when unavailable
	fmt.Println(formatVersion(info))
}

// formatVersion renders the module version and the VCS revision from the
// build info, e.g. "taildropper v1.2.0 (0123abc…-dirty)".
func formatVersion(info *debug.BuildInfo) string {
	if info == nil {
		return "taildropper (unknown version)"
	}
	version := info.Main.Version
	if version == "" {
		version = "(devel)"
	}
	var revision string
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	out := "taildropper " + version
	if revision != "" {
		if modified {
			revision += "-dirty"
		}
		out += " (" + revision + ")"
	}
	return out
}

// parseShortcut returns nil for "none".
func parseShortcut(s string) (*shortcut.Shortcut, error) {
	if s == "none" {
		return nil, nil
	}
	sc, err := shortcut.Parse(s)
	if err != nil {
		return nil, err
	}
	return &sc, nil
}

func dirOrDefault(dir string) (string, error) {
	if dir != "" {
		return filepath.Abs(dir)
	}
	return receive.DefaultDir()
}
