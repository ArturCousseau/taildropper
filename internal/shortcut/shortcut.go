// Package shortcut parses the global shortcut that opens the window, such as
// "ctrl+option+t" or "hyper+shift+c", into what macOS needs to register it.
package shortcut

import (
	"fmt"
	"strings"
)

// Default is the shortcut when none is set: two modifiers that hardly any
// app uses, T for Taildrop.
const Default = "ctrl+option+t"

// Modifier bits, the same as Carbon's cmdKey, shiftKey, optionKey and
// controlKey.
const (
	Cmd     = 1 << 8
	Shift   = 1 << 9
	Option  = 1 << 11
	Control = 1 << 12
)

// Shortcut is a parsed shortcut.
type Shortcut struct {
	Key       string // lowercase key name, e.g. "t" or "space"
	KeyCode   int    // macOS virtual key code
	Modifiers int    // Cmd, Shift, Option and Control bits
}

var modifiers = map[string]int{
	"cmd": Cmd, "command": Cmd,
	"shift":  Shift,
	"option": Option, "opt": Option, "alt": Option,
	"ctrl": Control, "control": Control,
	// Hyper is the usual Caps Lock remap: Control+Option+Command.
	"hyper": Control | Option | Cmd,
}

// keyCodes are the macOS virtual key codes (kVK_ANSI_* and friends).
var keyCodes = map[string]int{
	"a": 0, "s": 1, "d": 2, "f": 3, "h": 4, "g": 5, "z": 6, "x": 7, "c": 8, "v": 9,
	"b": 11, "q": 12, "w": 13, "e": 14, "r": 15, "y": 16, "t": 17,
	"1": 18, "2": 19, "3": 20, "4": 21, "6": 22, "5": 23, "9": 25, "7": 26, "8": 28, "0": 29,
	"o": 31, "u": 32, "i": 34, "p": 35, "l": 37, "j": 38, "k": 40, "n": 45, "m": 46,
	"space": 49,
}

// Parse reads a shortcut written as modifiers and a key joined by "+", in
// any case. It needs at least one modifier, since a bare key would be taken
// from every app.
func Parse(s string) (Shortcut, error) {
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(s, " ", "")), "+")
	var sc Shortcut
	for i, p := range parts {
		if i < len(parts)-1 {
			m, ok := modifiers[p]
			if !ok {
				return Shortcut{}, fmt.Errorf("shortcut %q: unknown modifier %q (use cmd, shift, option, ctrl or hyper)", s, p)
			}
			sc.Modifiers |= m
			continue
		}
		code, ok := keyCodes[p]
		if !ok {
			return Shortcut{}, fmt.Errorf("shortcut %q: unknown key %q (use a letter, a digit or space)", s, p)
		}
		sc.Key, sc.KeyCode = p, code
	}
	if sc.Modifiers == 0 {
		return Shortcut{}, fmt.Errorf("shortcut %q needs at least one modifier", s)
	}
	return sc, nil
}

// String writes the shortcut the macOS way, e.g. "⌃⌥T".
func (sc Shortcut) String() string {
	var b strings.Builder
	for _, m := range []struct {
		bit    int
		symbol string
	}{{Control, "⌃"}, {Option, "⌥"}, {Shift, "⇧"}, {Cmd, "⌘"}} {
		if sc.Modifiers&m.bit != 0 {
			b.WriteString(m.symbol)
		}
	}
	if sc.Key == "space" {
		b.WriteString("Space")
	} else {
		b.WriteString(strings.ToUpper(sc.Key))
	}
	return b.String()
}
