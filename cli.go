package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/ArturCousseau/taildropper/internal/install"
	"github.com/ArturCousseau/taildropper/internal/mainloop"
	"github.com/ArturCousseau/taildropper/internal/menubar"
	"github.com/ArturCousseau/taildropper/internal/receive"
)

// commands are the subcommands; without one, taildropper opens the window.
var commands = map[string]func(args []string){
	"receive":   receiveCommand,
	"install":   installCommand,
	"uninstall": uninstallCommand,
}

func receiveCommand(args []string) {
	fs := flag.NewFlagSet("receive", flag.ExitOnError)
	dir := fs.String("dir", "", "folder for received files (default: Downloads)")
	fs.Parse(args)

	d, err := dirOrDefault(*dir)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		log.Fatal(err)
	}
	log.Printf("receiving in %s", d)
	menubar.Setup(d)
	mainloop.Run(func() error {
		return receive.Run(context.Background(), d)
	})
}

func installCommand(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	dir := fs.String("dir", "", "folder for received files (default: Downloads)")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: taildropper install [--dir folder]")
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
	if err := install.Install(d); err != nil {
		log.Fatal(err)
	}
}

func uninstallCommand(args []string) {
	if err := install.Uninstall(); err != nil {
		log.Fatal(err)
	}
}

func dirOrDefault(dir string) (string, error) {
	if dir != "" {
		return filepath.Abs(dir)
	}
	return receive.DefaultDir()
}
