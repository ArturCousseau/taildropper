package staging

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveText(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 16, 14, 30, 5, 0, time.Local)

	want := []string{
		"text-2026-12-16-143005.txt",
		"text-2026-12-16-143005-2.txt",
		"text-2026-12-16-143005-3.txt",
	}
	for i, name := range want {
		path, err := SaveText(dir, "hello", now)
		if err != nil {
			t.Fatal(err)
		}
		if got := filepath.Base(path); got != name {
			t.Errorf("save %d: got %s, want %s", i+1, got, name)
		}
	}

	data, err := os.ReadFile(filepath.Join(dir, want[0]))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Errorf("content = %q, want %q", data, "hello")
	}
}

func TestSavePNG(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.Local)

	path, err := SavePNG(dir, []byte("\x89PNG"), now)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := filepath.Base(path), "image-2026-01-02-030405.png"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestClean(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	staged, err := SaveText(dir, "hello", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	kept := filepath.Join(other, "kept.txt")
	if err := os.WriteFile(kept, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	Clean(dir, []string{staged, kept})

	if _, err := os.Stat(staged); !os.IsNotExist(err) {
		t.Errorf("staged file still there: %v", err)
	}
	if _, err := os.Stat(kept); err != nil {
		t.Errorf("other file removed: %v", err)
	}
}
