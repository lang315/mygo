package widget

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
)

func keysForm(content Control) *Form { return NewForm("Keys", 600, 400).SetContent(content) }

func TestFormShortcutReplacesAndRemoves(t *testing.T) {
	var a, b atomic.Int32
	f := keysForm(Button("x")).Shortcut(0, ui.KeyF5, func() { a.Add(1) })
	f.Shortcut(0, ui.KeyF5, func() { b.Add(1) })
	tt := TestForm(t, f)
	tt.Find(ByLabel("x")).Key(0, ui.KeyF5)
	if a.Load() != 0 || b.Load() != 1 {
		t.Fatalf("first handler %d, second %d: the same key replaces", a.Load(), b.Load())
	}
	f.Shortcut(0, ui.KeyF5, nil)
	tt.Settle()
	tt.Find(ByLabel("x")).Key(0, ui.KeyF5)
	if b.Load() != 1 {
		t.Fatalf("a removed shortcut ran: %d", b.Load())
	}
}

// Removing a shortcut gives its key back: Escape reaches the dialog's close
// request again.
func TestRemovingAnEscapeShortcutLetsEscapeCloseTheDialog(t *testing.T) {
	d := NewDialog(nil, "D", "", 300, 200, Label("x"))
	d.Shortcut(0, ui.KeyEscape, func() {})
	d.Shortcut(0, ui.KeyEscape, nil)
	dt := TestDialog(t, d)
	dt.Escape()
	flushEvents(t)
	if !dt.Closed() {
		t.Fatal("a removed Escape shortcut still swallows the key")
	}
}

func TestFormShortcutYieldsToAFocusedControlThatTakesTheKey(t *testing.T) {
	var space atomic.Int32
	clicks := 0
	f := keysForm(Button("B").OnClick(func() { clicks++ })).Shortcut(0, ui.KeySpace, func() { space.Add(1) })
	tt := TestForm(t, f)
	tt.Find(ByLabel("B")).Key(0, ui.KeySpace)
	if clicks != 1 || space.Load() != 0 {
		t.Fatalf("button clicks %d, shortcut %d: a focused button takes Space", clicks, space.Load())
	}
}
