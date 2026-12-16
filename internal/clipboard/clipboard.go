// Package clipboard reads the system clipboard as copied files, an image or
// text, and puts received text on it. The web view only exposes pasted files as anonymous blobs (and not at
// all on WebKitGTK), so the clipboard is read natively instead.
package clipboard

import (
	"net/url"
	"path/filepath"
	"strings"
)

// Content is what the clipboard holds. At most one field is set, picked in
// this order: copied files, then an image, then text.
type Content struct {
	Files []string // absolute paths
	PNG   []byte   // image, re-encoded as PNG when needed
	Text  string
}

// Empty reports whether the clipboard held nothing usable.
func (c Content) Empty() bool {
	return len(c.Files) == 0 && len(c.PNG) == 0 && c.Text == ""
}

// Read returns the current clipboard content.
func Read() (Content, error) {
	return read()
}

// WriteText puts text on the clipboard.
func WriteText(text string) error {
	return writeText(text)
}

// parseURIList returns the local paths in a text/uri-list (RFC 2483). It
// skips comments and non-file URIs, so it also reads the
// x-special/gnome-copied-files format, whose first line is "copy" or "cut".
func parseURIList(s string) []string {
	var paths []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		u, err := url.Parse(line)
		if err != nil || u.Scheme != "file" {
			continue
		}
		if u.Host != "" && u.Host != "localhost" {
			continue
		}
		if filepath.IsAbs(u.Path) {
			paths = append(paths, filepath.Clean(u.Path))
		}
	}
	return paths
}
