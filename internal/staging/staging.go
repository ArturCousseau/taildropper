// Package staging turns pasted text and images into files, because Taildrop
// only sends files.
package staging

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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

// SaveText saves text as text-YYYY-MM-DD-HHMMSS.txt in dir. The prefix is
// how a receiving taildropper recognizes text to put on its clipboard.
func SaveText(dir, text string, now time.Time) (string, error) {
	return save(dir, "text", ".txt", []byte(text), now)
}

// SavePNG saves a PNG image as image-YYYY-MM-DD-HHMMSS.png in dir.
func SavePNG(dir string, data []byte, now time.Time) (string, error) {
	return save(dir, "image", ".png", data, now)
}

// save writes data to a new file named after now, adding -2, -3… when
// several pastes land in the same second.
func save(dir, prefix, ext string, data []byte, now time.Time) (string, error) {
	base := prefix + "-" + now.Format("2006-01-02-150405")
	for n := 1; n < 100; n++ {
		name := base + ext
		if n > 1 {
			name = fmt.Sprintf("%s-%d%s", base, n, ext)
		}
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
