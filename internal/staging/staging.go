// Package staging turns pasted text and images into files, because Taildrop
// only sends files.
package staging

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Dir returns the folder pasted text and images are saved in, creating it
// if needed.
func Dir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "taildropper", "staging")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// SaveText saves text as text-YYYY-MM-DD-HHMMSS-<sender>.txt in dir, where
// sender is this machine's MagicDNS name. The name is how a receiving
// taildropper recognizes text to put on its clipboard (see ParseTextName),
// and the sender is what its notification shows. An empty or unusable
// sender is left out.
func SaveText(dir, text, sender string, now time.Time) (string, error) {
	return save(dir, "text", cleanSender(sender), ".txt", []byte(text), now)
}

// SavePNG saves a PNG image as image-YYYY-MM-DD-HHMMSS.png in dir.
func SavePNG(dir string, data []byte, now time.Time) (string, error) {
	return save(dir, "image", "", ".png", data, now)
}

// textName matches the names SaveText makes, plus the " (1)" a receiver adds
// when the name is taken.
var textName = regexp.MustCompile(`^text-\d{4}-\d{2}-\d{2}-\d{6}(?:-\d{1,2})?(?:-([a-z0-9][a-z0-9-]*))?(?: \(\d+\))?\.txt$`)

// ParseTextName reports whether name is a text sent by taildropper, and who
// sent it (empty when unknown).
func ParseTextName(name string) (sender string, ok bool) {
	m := textName.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	return m[1], true
}

var dnsLabel = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// cleanSender keeps a sender name that fits in a file name and in the text
// name pattern: a lowercase DNS label.
func cleanSender(s string) string {
	s = strings.ToLower(s)
	if !dnsLabel.MatchString(s) {
		return ""
	}
	return s
}

// save writes data to a new file named after now (and the suffix, if any),
// adding -2, -3… when several pastes land in the same second.
func save(dir, prefix, suffix, ext string, data []byte, now time.Time) (string, error) {
	base := prefix + "-" + now.Format("2006-01-02-150405")
	for n := 1; n < 100; n++ {
		name := base
		if n > 1 {
			name += fmt.Sprintf("-%d", n)
		}
		if suffix != "" {
			name += "-" + suffix
		}
		name += ext
		path := filepath.Join(dir, name)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			os.Remove(path)
			return "", err
		}
		return path, f.Close()
	}
	return "", fmt.Errorf("too many files named %s in %s", base+ext, dir)
}

// Clean removes the files among paths that are in dir, once they are sent,
// and leaves every other file alone.
func Clean(dir string, paths []string) {
	for _, p := range paths {
		if filepath.Dir(p) == filepath.Clean(dir) {
			os.Remove(p)
		}
	}
}
