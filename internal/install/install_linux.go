package install

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const unit = "taildropper-receive.service"

// icon is the app icon for notifications, rendered from design/icon.svg.
//
//go:embed icon.png
var icon []byte

func install(exe string, flags []string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if i := slices.Index(flags, "--shortcut"); i >= 0 {
		fmt.Println("Ignoring --shortcut: on Linux the window manager binds the shortcut.")
		flags = slices.Delete(flags, i, i+2)
	}
	iconPath := iconPath(home)
	if err := os.MkdirAll(filepath.Dir(iconPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(iconPath, icon, 0o644); err != nil {
		return err
	}
	bin := filepath.Join(home, ".local", "bin", "taildropper")
	if exe != bin {
		if err := copyExecutable(exe, bin); err != nil {
			return err
		}
		fmt.Println("Installed", bin)
	}

	// The desktop entry lists taildropper in app launchers.
	entry := desktopPath(home)
	if err := os.MkdirAll(filepath.Dir(entry), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(entry, []byte(desktopEntry(bin)), 0o644); err != nil {
		return err
	}

	unitPath := filepath.Join(home, ".config", "systemd", "user", unit)
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(unitPath, []byte(unitFile(append([]string{bin, "receive"}, flags...))), 0o644); err != nil {
		return err
	}
	for _, args := range [][]string{
		{"--user", "daemon-reload"},
		{"--user", "enable", unit},
		{"--user", "restart", unit},
	} {
		if err := run("systemctl", args...); err != nil {
			return err
		}
	}
	fmt.Println("Started the receiver:", unitPath)
	fmt.Println("Log: journalctl --user -u", unit)
	return nil
}

func startReceiver() error {
	if err := run("systemctl", "--user", "cat", unit); err != nil {
		return nil // not installed
	}
	return run("systemctl", "--user", "start", unit)
}

func uninstall() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	_ = run("systemctl", "--user", "disable", "--now", unit)
	for _, path := range []string{
		filepath.Join(home, ".config", "systemd", "user", unit),
		filepath.Join(home, ".local", "bin", "taildropper"),
		iconPath(home),
		desktopPath(home),
	} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := run("systemctl", "--user", "daemon-reload"); err != nil {
		return err
	}
	fmt.Println("Removed the receiver and the installed binary")
	return nil
}

func desktopPath(home string) string {
	return filepath.Join(home, ".local", "share", "applications", "taildropper.desktop")
}

func desktopEntry(bin string) string {
	return `[Desktop Entry]
Type=Application
Name=taildropper
Comment=Send files to your devices with Taildrop
Exec="` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(bin) + `"
Icon=taildropper
Terminal=false
Categories=Network;FileTransfer;
Keywords=taildrop;tailscale;send;share;
StartupWMClass=taildropper
`
}

// iconPath is where notifications find the icon by name ("taildropper").
func iconPath(home string) string {
	return filepath.Join(home, ".local", "share", "icons", "hicolor", "512x512", "apps", "taildropper.png")
}

// copyExecutable writes src to dst through a temporary file and a rename,
// which also works while dst is running.
func copyExecutable(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".taildropper-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

func unitFile(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%").Replace(a) + `"`
	}
	return `[Unit]
Description=taildropper: receive Taildrop files
PartOf=graphical-session.target
After=graphical-session.target

[Service]
ExecStart=` + strings.Join(quoted, " ") + `
Restart=on-failure
RestartSec=5

[Install]
WantedBy=graphical-session.target
`
}
