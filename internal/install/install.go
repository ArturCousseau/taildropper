// Package install puts taildropper in place and sets up the user service
// that runs `taildropper receive`: a LaunchAgent on macOS, a systemd user
// unit on Linux.
package install

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Install copies the running taildropper to its install location and
// (re)starts the receive service. dir is the folder passed to receive; empty
// keeps its default.
func Install(dir string) error {
	exe, err := executable()
	if err != nil {
		return err
	}
	return install(exe, dir)
}

// StartReceiver starts the installed receiver if it isn't running, for
// example after it was quit from the menu bar. It does nothing when
// taildropper isn't installed.
func StartReceiver() error {
	return startReceiver()
}

// Uninstall stops and removes the receive service and the installed app.
func Uninstall() error {
	return uninstall()
}

func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func receiveArgs(exe, dir string) []string {
	args := []string{exe, "receive"}
	if dir != "" {
		args = append(args, "--dir", dir)
	}
	return args
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}
