package send

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"tailscale.com/tailcfg"
)

type fakePusher struct {
	got map[string]string // name → content
	err error
}

func (f *fakePusher) PushFile(_ context.Context, _ tailcfg.StableNodeID, _ int64, name string, r io.Reader) error {
	if f.err != nil {
		return f.err
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	f.got[name] = string(data)
	return nil
}

func writeFiles(t *testing.T, files map[string]string) []string {
	t.Helper()
	dir := t.TempDir()
	var paths []string
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		paths = append(paths, path)
	}
	return paths
}

func TestFiles(t *testing.T) {
	paths := writeFiles(t, map[string]string{"a.txt": "hello", "b.txt": "world!"})
	p := &fakePusher{got: map[string]string{}}

	var last Progress
	err := Files(context.Background(), p, "node", paths, func(pr Progress) { last = pr })
	if err != nil {
		t.Fatal(err)
	}
	if p.got["a.txt"] != "hello" || p.got["b.txt"] != "world!" {
		t.Errorf("sent %q", p.got)
	}
	if last.Sent != 11 || last.Total != 11 || last.Index != 2 || last.Count != 2 {
		t.Errorf("last progress = %+v", last)
	}
}

func TestFilesAccessDenied(t *testing.T) {
	paths := writeFiles(t, map[string]string{"a.txt": "hello"})
	p := &fakePusher{err: errors.New("403 Forbidden: file access denied\n")}

	err := Files(context.Background(), p, "node", paths, func(Progress) {})
	if !errors.Is(err, ErrAccessDenied) {
		t.Errorf("err = %v, want ErrAccessDenied", err)
	}
}
