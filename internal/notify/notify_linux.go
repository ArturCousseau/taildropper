package notify

import (
	"fmt"
	"os/exec"
)

func send(title, body string) error {
	out, err := exec.Command("notify-send", "--app-name=taildropper", "--icon=taildropper", title, body).CombinedOutput()
	if err != nil {
		return fmt.Errorf("notify-send: %w: %s", err, out)
	}
	return nil
}
