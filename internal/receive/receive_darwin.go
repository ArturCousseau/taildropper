package receive

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"

	"github.com/ArturCousseau/taildropper/internal/staging"
)

// The folder is polled rather than watched: watching with kqueue opens every
// file in it, and Downloads can hold thousands.
const (
	pollEvery   = time.Second
	settleEvery = 300 * time.Millisecond
	settleFor   = 30 * time.Second
)

// Run watches dir, where the Tailscale app saves received files, and moves
// new texts to the clipboard. Texts already there when it starts are left
// alone, and so are files downloaded from the web: browsers save to the same
// folder, and a web page must not be able to fill the clipboard.
func Run(ctx context.Context, dir string) error {
	seen, err := texts(dir)
	if err != nil {
		return err
	}

	t := time.NewTicker(pollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
		current, err := texts(dir)
		if err != nil {
			log.Printf("reading %s: %v", dir, err)
			continue
		}
		for name, sender := range current {
			if _, ok := seen[name]; !ok {
				if err := receiveText(filepath.Join(dir, name), sender); err != nil {
					log.Printf("text %s: %v", name, err)
				}
			}
		}
		seen = current
	}
}

// texts returns the texts in dir, by name, with their sender.
func texts(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	found := make(map[string]string)
	for _, e := range entries {
		if sender, ok := staging.ParseTextName(e.Name()); ok && e.Type().IsRegular() {
			found[e.Name()] = sender
		}
	}
	return found, nil
}

func receiveText(path, sender string) error {
	if quarantined(path) {
		log.Printf("ignoring %s: downloaded, not received with Taildrop", filepath.Base(path))
		return nil
	}
	size, err := settle(path)
	if err != nil {
		return err
	}
	if size > maxText {
		return nil // too large for the clipboard: stays as a file
	}
	text, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := takeText(sender, text); err != nil {
		return err
	}
	return os.Remove(path)
}

// quarantined reports whether macOS marked the file as downloaded, which
// browsers do and the Tailscale app doesn't. When the attribute can't be
// read for another reason, the file is treated as quarantined.
func quarantined(path string) bool {
	_, err := unix.Getxattr(path, "com.apple.quarantine", nil)
	return !errors.Is(err, unix.ENOATTR)
}

// settle waits until the file stops growing, in case it is still being
// written, and returns its size.
func settle(path string) (int64, error) {
	last := int64(-1)
	deadline := time.Now().Add(settleFor)
	for {
		info, err := os.Stat(path)
		if err != nil {
			return 0, err
		}
		if info.Size() == last || time.Now().After(deadline) {
			return info.Size(), nil
		}
		last = info.Size()
		time.Sleep(settleEvery)
	}
}
