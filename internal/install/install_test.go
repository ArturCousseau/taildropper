package install

import (
	"strings"
	"testing"
)

func TestReceiveArgs(t *testing.T) {
	if got := strings.Join(receiveArgs("/bin/td", ""), " "); got != "/bin/td receive" {
		t.Errorf("got %q", got)
	}
	if got := strings.Join(receiveArgs("/bin/td", "/data/In Box"), "|"); got != "/bin/td|receive|--dir|/data/In Box" {
		t.Errorf("got %q", got)
	}
}
