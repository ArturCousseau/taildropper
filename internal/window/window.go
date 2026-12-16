// Package window adjusts the app window where Wails has no option for it.
package window

// Prepare hides the macOS close, minimize and zoom buttons, so the window
// looks the same as on Linux (Esc closes it), and keeps the app out of the
// Dock, which Wails turns on at launch. It does nothing on Linux.
func Prepare() {
	prepare()
}
