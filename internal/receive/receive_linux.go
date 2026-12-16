package receive

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"tailscale.com/client/local"
	"tailscale.com/client/tailscale/apitype"

	"github.com/ArturCousseau/taildropper/internal/staging"
)

// retryAfter is the pause after an error, so a file that can't be taken or
// a tailscaled that is down doesn't make the loop spin.
const retryAfter = 10 * time.Second

// Run takes the files waiting in tailscaled as they arrive: texts go to the
// clipboard, other files are saved in dir.
func Run(ctx context.Context, dir string) error {
	var lc local.Client
	for {
		files, err := lc.AwaitWaitingFiles(ctx, time.Hour)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			log.Printf("waiting for files: %v", err)
			sleep(ctx, retryAfter)
			continue
		}

		var saved []string
		failed := false
		for _, f := range files {
			if sender, ok := staging.ParseTextName(f.Name); ok && f.Size <= maxText {
				err := receiveText(ctx, &lc, f, sender)
				if err == nil {
					continue
				}
				log.Printf("text %s: %v; saving it as a file", f.Name, err)
			}
			path, err := save(ctx, &lc, dir, f.Name)
			if err != nil {
				log.Printf("file %s: %v", f.Name, err)
				failed = true
				continue
			}
			saved = append(saved, path)
		}
		notifySaved(dir, saved)
		if failed {
			sleep(ctx, retryAfter)
		}
	}
}

func receiveText(ctx context.Context, lc *local.Client, f apitype.WaitingFile, sender string) error {
	rc, _, err := lc.GetWaitingFile(ctx, f.Name)
	if err != nil {
		return err
	}
	text, err := io.ReadAll(io.LimitReader(rc, maxText))
	rc.Close()
	if err != nil {
		return err
	}
	if err := takeText(sender, text); err != nil {
		return err
	}
	return lc.DeleteWaitingFile(ctx, f.Name)
}

// save copies a waiting file into dir and removes it from tailscaled.
func save(ctx context.Context, lc *local.Client, dir, name string) (string, error) {
	rc, _, err := lc.GetWaitingFile(ctx, name)
	if err != nil {
		return "", err
	}
	defer rc.Close()

	f, err := createUnique(dir, name)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, rc); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), lc.DeleteWaitingFile(ctx, name)
}

func notifySaved(dir string, paths []string) {
	switch len(paths) {
	case 0:
		return
	case 1:
		notifyOrLog("Received "+filepath.Base(paths[0]), "Saved in "+dir)
	default:
		notifyOrLog(fmt.Sprintf("Received %d files", len(paths)), "Saved in "+dir)
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
