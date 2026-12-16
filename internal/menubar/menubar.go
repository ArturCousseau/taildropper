// Package menubar gives the macOS receiver a menu bar icon, standing in for
// the Dock icon the app doesn't have, and the global shortcut that opens the
// window (Hyper+Shift+C: Control+Option+Shift+Command+C). On Linux the
// window manager binds the shortcut (Wayland apps can't), and there is no
// icon.
package menubar

// Setup adds the icon and registers the shortcut once the main loop runs.
// dir is the folder shown in the menu.
func Setup(dir string) {
	setup(dir)
}
