# taildropper

A small drop window for [Taildrop](https://tailscale.com/kb/1106/taildrop):
press a shortcut, drop or paste files, pick one of your devices, done.
Runs on macOS and Linux.

> Work in progress: this README is the spec. Sending (steps 1 to 3) and
> receiving work on both systems; see [Open questions](#open-questions) for
> what is still undecided.
> Not affiliated with Tailscale.

## Why

Sending a file with Taildrop takes too many steps today:

- **macOS:** Finder → Share → Tailscale, or open the Tailscale app, find the
  device in the list and use the Taildrop box in the side panel.
- **Linux:** there is no UI at all, only `tailscale file cp` and
  `tailscale file get`.

taildropper is a single, keyboard-first window for sending, the same on both
systems.

## Flow

The window opens from a global shortcut (see [Shortcut](#shortcut)) and goes
through three steps.

### 1. Drop

A small window in the center of the screen with a dashed drop zone.

- Drag files onto it, or press `Cmd+V` / `Ctrl+V`.
- Pasting copied files adds them. Pasting text or an image (a copied
  screenshot) turns it into a file first (see [Text](#text)).
- `Esc` closes the window.

### 2. Files and device

The window grows into two columns:

- **Left sidebar:** the files to send. `+` adds more (file picker), `×`
  removes one, and dropping or pasting still works here.
- **Main area:** your devices, styled like the device list of the Tailscale
  app (name, Tailscale IP, online dot, OS icon). Only your own devices are
  listed, because Taildrop only sends between devices of the same user.
  Offline devices are dimmed and can't be selected.
- Arrow keys move the selection and `Enter` sends, so the whole flow works
  without the mouse: shortcut, paste, arrow, Enter.

No ping, details or other panels from the Tailscale app.

### 3. Result

- A progress state while the files are sent (large files can take a while).
- A success message that closes the window after one or two seconds.
- On failure (for example, the device went offline mid-transfer) the message
  stays open with a **Try again** action.

Pasted text and images that were sent are deleted from the staging folder.

On Linux, sending also needs the one-time
`sudo tailscale set --operator=$USER` (see [Receiving](#receiving)):
`tailscaled` only lets root and the operator send files.

## Text

Taildrop only sends files. Pasted text is saved as
`text-YYYY-MM-DD-HHMMSS-<sender>.txt` and sent like any other file, where
`<sender>` is the sending machine's MagicDNS name (Taildrop itself doesn't
tell the receiver who sent a file). A pasted image becomes
`image-YYYY-MM-DD-HHMMSS.png` the same way.

When such a text arrives on a machine running the taildropper receiver, it
copies the content to the clipboard, shows a notification ("Text from
dcos-nagi copied", with the start of the text) and deletes the file. Texts
over 10 MB stay as files. On devices without taildropper (Android, Windows)
it arrives as a plain `.txt` in the usual Taildrop folder.

## Receiving

Receiving runs in the background as `taildropper receive`, a user service
set up by `taildropper install` (see [Install](#install)). The folder is
`--dir`, by default Downloads.

- **macOS:** the Tailscale app receives files into `~/Downloads` (it has no
  folder setting). taildropper does not take over receiving; it only watches
  that folder for texts. The first time, macOS asks to let taildropper read
  Downloads and to show notifications.
- **Linux:** files wait in `tailscaled` until something takes them. The
  receiver takes them through the local API as they arrive, saves files in
  the folder (renaming to `name (1).ext` on a clash, like
  `tailscale file get --conflict=rename`), puts texts on the clipboard, and
  notifies with `notify-send`. Files that were already waiting are taken
  too. This needs a one-time `sudo tailscale set --operator=$USER`.

## Look

Follow the Tailscale macOS app: dark gray surfaces, a slightly darker sidebar,
blue selection, green and gray status dots, dashed drop zone with a centered
icon, rounded gray secondary buttons, the Tailscale red-pink as the accent
and the system font. See [CLAUDE.md](CLAUDE.md#look) for details.

## Stack

- **Go**, talking to the local `tailscaled` through the official client
  (`tailscale.com/client/local`): list peers, send files with progress, wait
  for incoming files. Not `tsnet`, which would join the tailnet as a separate
  node instead of acting as this machine.
- **[Wails](https://wails.io)** for the window: one web UI for both systems,
  with file drop and clipboard access.

## Shortcut

A global shortcut opens the window: `⌃⌥T` (Control+Option+T, T for
Taildrop) by default, since hardly any app uses it, unlike `⌘⇧C` (the
browsers' "inspect element"). `install --shortcut` changes it, e.g.
`--shortcut hyper+shift+c` (Hyper is Control+Option+Command) or `none`.

- **macOS:** the receiver registers it, so it works without any window
  manager config. The receiver also puts an icon in the menu bar, with
  **Send Files…** and **Quit taildropper**; the app has no Dock icon. After
  quitting, opening the window starts the receiver again.
- **Linux:** Wayland doesn't let apps grab global keys, so the shortcut lives
  in the Hyprland config in the dotfiles (`~/.config/hypr/user.lua`),
  running `~/.local/bin/taildropper`.

Only one window opens at a time: the shortcut pressed again brings it
forward.

## Open questions

- Links: send as `.txt`, or as a format the receiver can open directly?

## First step

A prototype of step 1 only (drop zone, `Cmd+V` with files, text and images)
on both systems, because file drop and clipboard formats are what differ the
most between macOS and Linux.

The prototype collects files in a list and stops there: nothing is sent yet.
The clipboard is read natively, not through the web view, which only exposes
pasted files as anonymous blobs (and not at all on WebKitGTK):

- **macOS:** `NSPasteboard`, in this order: file URLs, PNG/TIFF image, text.
- **Linux:** `wl-paste` (wl-clipboard) on Wayland, `xclip` on X11, in this
  order: `text/uri-list` or `x-special/gnome-copied-files`, an image
  (converted to PNG), text.

The device list (step 2) comes from the local `tailscaled`: `Status` for the
user's own, untagged devices, and `FileTargets` for the ones that can receive
files. It refreshes every few seconds while shown.

Pasted text and images are saved in the user cache folder
(`taildropper/staging`) as `text-YYYY-MM-DD-HHMMSS.txt` and
`image-YYYY-MM-DD-HHMMSS.png`.

## Build

Needs Go, Node.js and the [Wails v2 CLI](https://wails.io/docs/gettingstarted/installation)
(`go install github.com/wailsapp/wails/v2/cmd/wails@latest`).

```sh
# macOS
wails build            # build/bin/taildropper.app

# Linux: webkit2gtk-4.1, and wl-clipboard (Wayland) or xclip (X11)
wails build -tags webkit2_41   # build/bin/taildropper
```

`wails dev` runs it with live reload (add `-tags webkit2_41` on Linux). On
Wayland the app id is `taildropper`, for a floating window rule; the macOS
bundle id is `com.wails.taildropper`.

## Install

Run `install` from the build:

```sh
# macOS: copies the app to /Applications and starts a LaunchAgent
build/bin/taildropper.app/Contents/MacOS/taildropper install

# Linux: copies the binary to ~/.local/bin and starts a systemd user unit
build/bin/taildropper install
```

`install --dir <folder>` changes where received files go, and
`install --shortcut <keys>` the macOS shortcut (see [Shortcut](#shortcut)).
On Linux, `install` also adds a desktop entry
(`~/.local/share/applications/taildropper.desktop`), so app launchers list
taildropper, and the icon in `~/.local/share/icons`. Running `install`
again updates the app and restarts the receiver; `taildropper uninstall`
removes both. Logs: `~/Library/Logs/taildropper.log` on macOS,
`journalctl --user -u taildropper-receive` on Linux.
