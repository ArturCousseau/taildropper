package receive

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestQuarantined(t *testing.T) {
	path := filepath.Join(t.TempDir(), "text-2026-12-16-143005-laptop.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if quarantined(path) {
		t.Error("plain file reported as quarantined")
	}
	if err := unix.Setxattr(path, "com.apple.quarantine", []byte("0083;00000000;Safari;"), 0); err != nil {
		t.Fatal(err)
	}
	if !quarantined(path) {
		t.Error("downloaded file not reported as quarantined")
	}
	if !quarantined(filepath.Join(t.TempDir(), "missing.txt")) {
		t.Error("unreadable file not treated as quarantined")
	}
}
