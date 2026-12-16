package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentPlist(t *testing.T) {
	data := agentPlist([]string{"/Applications/taildropper.app/Contents/MacOS/taildropper", "receive", "--dir", "/Users/a/R&D"}, "/Users/a/Library/Logs/taildropper.log")
	if !strings.Contains(string(data), "<string>/Users/a/R&amp;D</string>") {
		t.Errorf("dir not escaped:\n%s", data)
	}
	path := filepath.Join(t.TempDir(), "agent.plist")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("plutil", "-lint", path).CombinedOutput(); err != nil {
		t.Errorf("plutil: %v: %s", err, out)
	}
}
