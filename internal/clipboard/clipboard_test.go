package clipboard

import (
	"reflect"
	"testing"
)

func TestParseURIList(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "uri list",
			in:   "file:///home/artur/a.txt\r\nfile:///home/artur/My%20Photo.png\r\n",
			want: []string{"/home/artur/a.txt", "/home/artur/My Photo.png"},
		},
		{
			name: "gnome copied files",
			in:   "copy\nfile:///tmp/x.pdf",
			want: []string{"/tmp/x.pdf"},
		},
		{
			name: "comments, remote and other schemes",
			in:   "# comment\nhttps://example.com/a\nfile://other-host/a\nfile://localhost/b",
			want: []string{"/b"},
		},
		{
			name: "empty",
			in:   "",
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseURIList(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parseURIList(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
