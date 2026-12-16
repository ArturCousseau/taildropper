// Package window adjusts the app window where Wails has no option for it.
package window

// HideButtons hides the macOS close, minimize and zoom buttons, so the
// window looks the same as on Linux; Esc closes it. It does nothing on
// Linux.
func HideButtons() {
	hideButtons()
}
