package receive

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	if got, want := preview([]byte("  hello\n\tworld  ")), "hello world"; got != want {
		t.Errorf("preview = %q, want %q", got, want)
	}
	long := strings.Repeat("á", previewLen+10)
	if got, want := preview([]byte(long)), strings.Repeat("á", previewLen)+"…"; got != want {
		t.Errorf("long preview = %q, want %q", got, want)
	}
	if got := preview([]byte{0xff, 0xfe}); got != "" {
		t.Errorf("binary preview = %q, want empty", got)
	}
}

func TestCreateUnique(t *testing.T) {
	dir := t.TempDir()
	want := []string{"photo.jpg", "photo (1).jpg", "photo (2).jpg"}
	for _, name := range want {
		f, err := createUnique(dir, "photo.jpg")
		if err != nil {
			t.Fatal(err)
		}
		f.Close()
		if got := filepath.Base(f.Name()); got != name {
			t.Errorf("got %s, want %s", got, name)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "photo (2).jpg")); err != nil {
		t.Error(err)
	}
	if _, err := createUnique(dir, ".."); err == nil {
		t.Error("createUnique(..) succeeded")
	}
}
