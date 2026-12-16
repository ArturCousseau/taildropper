// Package receive handles files that arrive with Taildrop. Texts sent by
// taildropper (see staging.ParseTextName) go to the clipboard instead of the
// folder.
//
// On Linux the files wait in tailscaled until someone takes them, so Run
// takes them through the local API and saves the others in the folder. On
// macOS the Tailscale app saves them in the folder itself, and Run only
// watches it for texts.
package receive

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"

	"github.com/ArturCousseau/taildropper/internal/clipboard"
	"github.com/ArturCousseau/taildropper/internal/notify"
)

// maxText is the largest text put on the clipboard. Larger ones are kept as
// files.
const maxText = 10 << 20

// previewLen is how many characters of a text the notification shows.
const previewLen = 120

// DefaultDir is where received files go unless told otherwise: the XDG
// download folder on Linux, ~/Downloads on macOS (where the Tailscale app
// saves them).
func DefaultDir() (string, error) {
	if runtime.GOOS == "linux" {
		if out, err := exec.Command("xdg-user-dir", "DOWNLOAD").Output(); err == nil {
			if dir := strings.TrimSpace(string(out)); dir != "" {
				return dir, nil
			}
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Downloads"), nil
}

// takeText puts a received text on the clipboard and says so.
func takeText(sender string, text []byte) error {
	if err := clipboard.WriteText(string(text)); err != nil {
		return err
	}
	title := "Text copied"
	if sender != "" {
		title = fmt.Sprintf("Text from %s copied", sender)
	}
	notifyOrLog(title, preview(text))
	return nil
}

func notifyOrLog(title, body string) {
	if err := notify.Send(title, body); err != nil {
		log.Printf("notification %q: %v", title, err)
	}
}

// preview returns the start of text on one line.
func preview(text []byte) string {
	if !utf8.Valid(text) {
		return ""
	}
	s := strings.Join(strings.Fields(string(text)), " ")
	if utf8.RuneCountInString(s) <= previewLen {
		return s
	}
	return string([]rune(s)[:previewLen]) + "…"
}

// createUnique creates a new file for name in dir, renaming it to
// "name (1).ext", "name (2).ext"… when the name is taken, the way
// `tailscale file get --conflict=rename` does.
func createUnique(dir, name string) (*os.File, error) {
	name = filepath.Base(name)
	if name == "." || name == ".." || name == string(filepath.Separator) {
		return nil, fmt.Errorf("bad file name %q", name)
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := 0; n < 1000; n++ {
		candidate := name
		if n > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", stem, n, ext)
		}
		f, err := os.OpenFile(filepath.Join(dir, candidate), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		return f, err
	}
	return nil, fmt.Errorf("too many files named %s in %s", name, dir)
}
