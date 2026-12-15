package ui

import (
	"testing"
)

// BeforeInput's function runs before the window handles a key or text, which
// start from what it changed, and not for the pointer.
func TestBeforeInput(t *testing.T) {
	text, shown, runs := NewSignal("old"), NewSignal(true), 0
	var late func()
	tt := NewTester(func() {
		Current().BeforeInput(func() {
			runs++
			if late != nil {
				late()
				late = nil
			}
		})
		Show(shown.Get, func() { TextInput(text) })
	}, 200, 100)
	tt.Frame()
	tt.Key(0, KeyTab)
	tt.Key(0, KeyEnd)
	late = func() { text.Set("new") }
	tt.Type("1")
	if text.Peek() != "new1" {
		t.Errorf("typed after the app's change: %q, want new1", text.Peek())
	}
	runs = 0
	tt.ClickAt(Point{X: 190, Y: 5})
	if runs != 0 {
		t.Errorf("it ran %d times for the pointer", runs)
	}
	// An input method edits through the client, with no event of the surface.
	client := tt.h.input.Client
	late = func() { text.Set("abcd") }
	client.ReplaceText(nil, "2")
	if text.Peek() != "abcd2" {
		t.Errorf("committed after the app's change: %q, want abcd2", text.Peek())
	}
	late = func() { shown.Set(false) }
	client.ReplaceText(nil, "3") // its input goes first
	if text.Peek() != "abcd2" {
		t.Errorf("committed in an input gone: %q, want abcd2 still", text.Peek())
	}
}

// TestBeforeInputRemakeKeepsTheKey: a key right after BeforeInput remade
// what holds the focus goes to the element in its place, not nowhere.
func TestBeforeInputRemakeKeepsTheKey(t *testing.T) {
	gen, text := NewSignal(0), NewSignal("")
	var late func()
	tt := NewTester(func() {
		Current().BeforeInput(func() {
			if late != nil {
				late()
				late = nil
			}
		})
		DynamicOn(gen.Get, func(int) { TextInput(text) })
	}, 200, 100)
	tt.Frame()
	tt.Key(0, KeyTab)
	late = func() { gen.Set(1) }
	tt.Type("x")
	if text.Peek() != "x" {
		t.Errorf("typed right after a remake: %q, want x", text.Peek())
	}
}
