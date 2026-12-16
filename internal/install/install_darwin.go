package install

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	appPath = "/Applications/taildropper.app"
	label   = "com.wails.taildropper.receive"
)

func install(exe string, flags []string) error {
	// exe is …/taildropper.app/Contents/MacOS/taildropper.
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !strings.HasSuffix(bundle, ".app") {
		return fmt.Errorf("run install from the app bundle, not %s", exe)
	}
	plist, err := plistPath()
	if err != nil {
		return err
	}

	// Stop the running receiver before its app is replaced.
	_ = run("launchctl", "bootout", domain()+"/"+label)

	if bundle != appPath {
		if err := os.RemoveAll(appPath); err != nil {
			return err
		}
		// ditto keeps the bundle's signature and attributes.
		if err := run("ditto", bundle, appPath); err != nil {
			return err
		}
		fmt.Println("Installed", appPath)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	logPath := filepath.Join(home, "Library", "Logs", "taildropper.log")
	args := append([]string{filepath.Join(appPath, "Contents", "MacOS", "taildropper"), "receive"}, flags...)
	if err := os.MkdirAll(filepath.Dir(plist), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(plist, agentPlist(args, logPath), 0o644); err != nil {
		return err
	}
	if err := run("launchctl", "bootstrap", domain(), plist); err != nil {
		return err
	}
	fmt.Println("Started the receiver:", plist)
	fmt.Println("Log:", logPath)
	return nil
}

func startReceiver() error {
	plist, err := plistPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(plist); err != nil {
		return nil // not installed
	}
	// Loads the agent if it was quit or never loaded; a running one is left
	// alone.
	if err := run("launchctl", "print", domain()+"/"+label); err != nil {
		return run("launchctl", "bootstrap", domain(), plist)
	}
	return run("launchctl", "kickstart", domain()+"/"+label)
}

func uninstall() error {
	_ = run("launchctl", "bootout", domain()+"/"+label)
	plist, err := plistPath()
	if err != nil {
		return err
	}
	if err := os.Remove(plist); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.RemoveAll(appPath); err != nil {
		return err
	}
	fmt.Println("Removed the receiver and", appPath)
	return nil
}

func plistPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", label+".plist"), nil
}

func domain() string {
	return fmt.Sprintf("gui/%d", os.Getuid())
}

func agentPlist(args []string, logPath string) []byte {
	var b bytes.Buffer
	str := func(indent, s string) {
		b.WriteString(indent + "<string>")
		xml.EscapeText(&b, []byte(s))
		b.WriteString("</string>\n")
	}
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + label + `</string>
	<key>ProgramArguments</key>
	<array>
`)
	for _, a := range args {
		str("\t\t", a)
	}
	b.WriteString(`	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>ProcessType</key>
	<string>Interactive</string>
	<key>StandardOutPath</key>
`)
	str("\t", logPath)
	b.WriteString("\t<key>StandardErrorPath</key>\n")
	str("\t", logPath)
	b.WriteString("</dict>\n</plist>\n")
	return b.Bytes()
}
