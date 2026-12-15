package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// Cmd+Home and Cmd+End go to the start and the end of a line's text on
// macOS, as before 1.0.
func TestTextInputCmdHomeEndInALine(t *testing.T) {
	if !platform.MacKeys {
		t.Skip("Cmd is Ctrl here, which goes there already")
	}
	v := NewSignal("abc")
	tt := NewTester(func() { TextInput(v).Label("field").Style(style.Width(200)) }, 300, 80)
	tt.Focus("field")
	tt.Key(Super, KeyHome)
	tt.Type("X")
	tt.Key(Super, KeyEnd)
	tt.Type("Y")
	if got := v.Peek(); got != "XabcY" {
		t.Fatalf("Cmd+Home X, Cmd+End Y made %q, want XabcY", got)
	}
}
