package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A setter that gives back the value from before the user's edit, before the
// window took that edit, is what the window shows: what it read is the value it
// had read, and its signal holds the edit.
func TestSetterBackToTheValueBeforeTheEdit(t *testing.T) {
	m := mirror[bool]{value: true}
	var w *CustomWidget
	var s *ui.Signal[bool]
	w = Custom(func(*ui.Context) ui.Element { s = m.signal(&w.core, "on"); return ui.Box() })
	tt := tester(t, w)
	s.Set(false) // as ui does at the user's click
	locked(func() { m.commit(&w.core, s) })
	w.change(func() { m.set(true) })
	settle(tt)
	if !s.Peek() {
		t.Fatal("the window shows the user's edit, not the setter's value after it")
	}
}
