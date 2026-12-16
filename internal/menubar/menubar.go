// Package menubar gives the macOS receiver a menu bar icon, standing in for
// the Dock icon the app doesn't have, and the global shortcut that opens the
// window. On Linux the window manager binds the shortcut (Wayland apps
// can't), and there is no icon.
package menubar

import "github.com/ArturCousseau/taildropper/internal/shortcut"

// Setup adds the icon and registers the shortcut, if any, once the main
// loop runs. dir is the folder shown in the menu.
func Setup(dir string, sc *shortcut.Shortcut) {
	setup(dir, sc)
}
