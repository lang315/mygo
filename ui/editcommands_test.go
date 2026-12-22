package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// The Edit menu's Copy does what the key does, once, in an element that names
// it, and its item is enabled while that has the focus; a field inside it keeps
// the commands.
func TestEditCommands(t *testing.T) {
	copies, pastes := 0, 0
	v := NewSignal("text")
	tt := NewTester(func() {
		Box().Focusable().Label("rows").EditCommands("copy").
			OnShortcut(Cmd, KeyC, func() { copies++ }).OnShortcut(Cmd, KeyV, func() { pastes++ }).
			Children(func() { TextInput(v).Label("field") })
		Button("elsewhere")
	}, 300, 200)
	enabled := func(name string) bool {
		return tt.e.event(platform.SurfaceEvent{Kind: platform.SurfaceCommandEnabled, Text: name})
	}
	tt.Focus("rows")
	if !enabled("copy") || enabled("paste") {
		t.Errorf("enabled: copy %v, paste %v, want copy alone", enabled("copy"), enabled("paste"))
	}
	if !tt.Command("copy") || copies != 1 {
		t.Errorf("the command copied %d times, want 1", copies)
	}
	if tt.Key(Cmd, KeyC); copies != 2 {
		t.Errorf("then the key: copied %d times, want 2", copies)
	}
	tt.Focus("field")
	tt.Command("selectAll")
	if tt.Command("copy"); copies != 2 || tt.Clipboard() != "text" {
		t.Errorf("in the field: %d copies of the rows and %q, want 2 and text", copies, tt.Clipboard())
	}
	tt.Focus("elsewhere")
	if tt.Command("copy"); copies != 2 || enabled("copy") {
		t.Errorf("elsewhere: %d copies of the rows, enabled %v, want 2, false", copies, enabled("copy"))
	}
}
