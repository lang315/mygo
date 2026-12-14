package ui

import (
	"testing"
)

// BeforeInput's function runs before the window handles a key or text, which
// start from what it changed. It does not run for the pointer, and nil takes it
// away.
func TestBeforeInput(t *testing.T) {
	text, runs := NewSignal("old"), 0
	var late func()
	var ctx *Context
	tt := NewTester(func() {
		ctx = Current()
		ctx.BeforeInput(func() {
			runs++
			if late != nil {
				late()
				late = nil
			}
		})
		TextInput(text)
	}, 200, 100)
	tt.Frame()
	tt.Key(0, KeyTab)
	tt.Key(0, KeyEnd)
	late = func() { text.Set("new") }
	tt.Type("1")
	if text.Peek() != "new1" {
		t.Errorf("typed after the app's change: %q, want new1", text.Peek())
	}
	// An input method edits through the client, with no event of the surface.
	late = func() { text.Set("abcd") }
	tt.h.input.Client.ReplaceText(nil, "2")
	if text.Peek() != "abcd2" {
		t.Errorf("committed after the app's change: %q, want abcd2", text.Peek())
	}
	runs = 0
	tt.ClickAt(Point{X: 5, Y: 5})
	if runs != 0 {
		t.Errorf("it ran %d times for the pointer", runs)
	}
	ctx.BeforeInput(nil)
	tt.Key(0, KeyTab)
	if runs != 0 {
		t.Error("it ran after BeforeInput(nil)")
	}
}
