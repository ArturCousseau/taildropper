package install

import (
	"strings"
	"testing"
)

func TestUnitFile(t *testing.T) {
	got := unitFile([]string{"/home/a/.local/bin/taildropper", "receive", "--dir", "/home/a/50% \"off\""})
	want := `ExecStart="/home/a/.local/bin/taildropper" "receive" "--dir" "/home/a/50%% \"off\""`
	if !strings.Contains(got, want+"\n") {
		t.Errorf("unit file:\n%s\nwant line:\n%s", got, want)
	}
}
