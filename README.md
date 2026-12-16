# taildropper

A small drop window for [Taildrop](https://tailscale.com/kb/1106/taildrop):
press a shortcut, drop or paste files, pick one of your devices, done.
Runs on macOS and Linux.

> Work in progress: this README is the spec. Nothing is implemented yet.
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

The window opens from a global shortcut (`Hyper+Shift+C` on both machines)
and goes through three steps.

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

## Text

Taildrop only sends files. Pasted text is saved as
`text-YYYY-MM-DD-HHMMSS.txt` and sent like any other file; a pasted image
becomes a `.png` the same way.

When a `text-*.txt` arrives on a machine running taildropper, it copies the
content to the clipboard, shows a notification ("Text from dcos-nagi copied")
and deletes the file. On devices without taildropper (Android, Windows) it
arrives as a plain `.txt` in the usual Taildrop folder.

## Receiving

- **macOS:** the Tailscale app receives files and you choose the folder in
  its settings. taildropper does not take over receiving; it only watches
  that folder for `text-*.txt` files.
- **Linux:** files wait in `tailscaled` until something runs
  `tailscale file get`. taildropper sets up a user service running
  `tailscale file get --loop --conflict=rename <folder>`, with the folder as
  a setting, and notifies when a file arrives. This needs a one-time
  `sudo tailscale set --operator=$USER`.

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

The app does not register a global shortcut itself (for now). The shortcut
lives in the window manager config in the dotfiles:

- macOS: AeroSpace (`~/.aerospace.toml`)
- Linux: Hyprland (`~/.config/hypr/user.lua`)

## Open questions

- Send to several devices at once? Easy to do, but the list would need
  checkboxes instead of a single selection.
- Register the global shortcut inside the app instead of the window manager?
- Links: send as `.txt`, or as a format the receiver can open directly?

## First step

A prototype of step 1 only (drop zone, `Cmd+V` with files, text and images)
on both systems, because file drop and clipboard formats are what differ the
most between macOS and Linux.
