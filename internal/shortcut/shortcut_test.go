package shortcut

import "testing"

func TestParse(t *testing.T) {
	tests := []struct {
		in        string
		keyCode   int
		modifiers int
		str       string
	}{
		{Default, 17, Control | Option, "⌃⌥T"},
		{"Cmd+Shift+C", 8, Cmd | Shift, "⇧⌘C"},
		{"hyper+shift+c", 8, Control | Option | Shift | Cmd, "⌃⌥⇧⌘C"},
		{"alt + space", 49, Option, "⌥Space"},
	}
	for _, tt := range tests {
		sc, err := Parse(tt.in)
		if err != nil {
			t.Errorf("Parse(%q): %v", tt.in, err)
			continue
		}
		if sc.KeyCode != tt.keyCode || sc.Modifiers != tt.modifiers || sc.String() != tt.str {
			t.Errorf("Parse(%q) = %+v (%s), want code %d, modifiers %d, %s", tt.in, sc, sc, tt.keyCode, tt.modifiers, tt.str)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{"t", "ctrl+", "ctrl+f13", "super+t", ""} {
		if _, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) succeeded", in)
		}
	}
}
