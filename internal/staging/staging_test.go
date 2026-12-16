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
		"text-2026-12-16-143005-dcos-nagi.txt",
		"text-2026-12-16-143005-2-dcos-nagi.txt",
		"text-2026-12-16-143005-3-dcos-nagi.txt",
	}
	for i, name := range want {
		path, err := SaveText(dir, "hello", "dcos-nagi", now)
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
	staged, err := SaveText(dir, "hello", "", time.Now())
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

func TestSaveTextWithoutSender(t *testing.T) {
	now := time.Date(2026, 12, 16, 14, 30, 5, 0, time.Local)
	for _, sender := range []string{"", "Artur’s Mac mini"} {
		path, err := SaveText(t.TempDir(), "hello", sender, now)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := filepath.Base(path), "text-2026-12-16-143005.txt"; got != want {
			t.Errorf("sender %q: got %s, want %s", sender, got, want)
		}
	}
}

func TestParseTextName(t *testing.T) {
	tests := []struct {
		name   string
		sender string
		ok     bool
	}{
		{"text-2026-12-16-143005-dcos-nagi.txt", "dcos-nagi", true},
		{"text-2026-12-16-143005-2-arturs-mac-mini.txt", "arturs-mac-mini", true},
		{"text-2026-12-16-143005-dcos-nagi (1).txt", "dcos-nagi", true},
		{"text-2026-12-16-143005.txt", "", true},
		{"text-2026-12-16-143005-2.txt", "", true},
		{"text-notes.txt", "", false},
		{"image-2026-12-16-143005.png", "", false},
		{"text-2026-12-16-143005-dcos-nagi.txt.partial", "", false},
	}
	for _, tt := range tests {
		sender, ok := ParseTextName(tt.name)
		if sender != tt.sender || ok != tt.ok {
			t.Errorf("ParseTextName(%q) = %q, %v; want %q, %v", tt.name, sender, ok, tt.sender, tt.ok)
		}
	}
}
