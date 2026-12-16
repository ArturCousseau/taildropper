package clipboard

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// On Linux the clipboard is read through wl-paste (wl-clipboard) on Wayland
// and xclip on X11, instead of GTK from inside the web view.

var (
	fileTypes  = []string{"text/uri-list", "x-special/gnome-copied-files"}
	imageTypes = []string{"image/png", "image/jpeg", "image/gif"}
	textTypes  = []string{"text/plain;charset=utf-8", "UTF8_STRING", "text/plain", "STRING", "TEXT"}
)

type tool struct {
	name  string
	types []string // lists the offered MIME types
	get   []string // prints one type; the type is appended
	set   []string // copies stdin
}

var (
	wayland = tool{
		name:  "wl-paste",
		types: []string{"wl-paste", "--list-types"},
		get:   []string{"wl-paste", "--no-newline", "--type"},
		set:   []string{"wl-copy"},
	}
	x11 = tool{
		name:  "xclip",
		types: []string{"xclip", "-selection", "clipboard", "-out", "-target", "TARGETS"},
		get:   []string{"xclip", "-selection", "clipboard", "-out", "-target"},
		set:   []string{"xclip", "-selection", "clipboard", "-in"},
	}
)

// pick returns the tool for this session.
func pick() (tool, error) {
	t := x11
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		t = wayland
	}
	if _, err := exec.LookPath(t.name); err != nil {
		return tool{}, fmt.Errorf("the clipboard needs %s: %w", t.name, err)
	}
	return t, nil
}

func read() (Content, error) {
	t, err := pick()
	if err != nil {
		return Content{}, err
	}

	out, err := run(t.types)
	if err != nil {
		// Both tools fail when nothing is copied.
		return Content{}, nil
	}
	offered := strings.Fields(string(out))

	if typ := first(offered, fileTypes); typ != "" {
		data, err := run(append(t.get, typ))
		if err != nil {
			return Content{}, err
		}
		if files := parseURIList(string(data)); len(files) > 0 {
			return Content{Files: files}, nil
		}
	}

	if typ := first(offered, imageTypes); typ != "" {
		data, err := run(append(t.get, typ))
		if err != nil {
			return Content{}, err
		}
		if typ != "image/png" {
			if data, err = toPNG(data); err != nil {
				return Content{}, fmt.Errorf("converting %s: %w", typ, err)
			}
		}
		return Content{PNG: data}, nil
	}

	if typ := first(offered, textTypes); typ != "" {
		data, err := run(append(t.get, typ))
		if err != nil {
			return Content{}, err
		}
		return Content{Text: string(data)}, nil
	}

	return Content{}, nil
}

func writeText(text string) error {
	t, err := pick()
	if err != nil {
		return err
	}
	// Both tools fork a child that keeps serving the clipboard. Its output
	// is left unconnected, or waiting for the command would wait for it.
	cmd := exec.Command(t.set[0], t.set[1:]...)
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", t.name, err)
	}
	return nil
}

// first returns the first of want that is offered.
func first(offered, want []string) string {
	for _, w := range want {
		if slices.Contains(offered, w) {
			return w
		}
	}
	return ""
}

func run(args []string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, fmt.Errorf("%s: %w: %s", args[0], err, msg)
		}
		return nil, fmt.Errorf("%s: %w", args[0], err)
	}
	return out, nil
}

func toPNG(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
