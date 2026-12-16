package install

import (
	"strings"
	"testing"
)

func TestReceiveFlags(t *testing.T) {
	if got := receiveFlags("", ""); len(got) != 0 {
		t.Errorf("got %q", got)
	}
	if got := strings.Join(receiveFlags("/data/In Box", "hyper+shift+c"), "|"); got != "--dir|/data/In Box|--shortcut|hyper+shift+c" {
		t.Errorf("got %q", got)
	}
}
