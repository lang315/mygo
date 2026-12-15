package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The form's accept button taken away by another goroutine between the check
// of its key and its click clicks nothing, and does not panic on the window's
// thread.
func TestADefaultButtonTakenAwayAfterItsCheckIsNotClicked(t *testing.T) {
	clicks := 0
	ok := Button("OK").OnClick(func() { clicks++ })
	f := NewForm("f", 300, 200).SetContent(VBox(4).Add(ok)).SetAcceptButton(ok)
	TestForm(t, f)
	mu.Lock()
	var win *window
	for _, p := range ok.views {
		win = p.win
	}
	mu.Unlock()
	when, act := defaultKey(win, ui.KeyEnter, &f.accept)
	if !when() {
		t.Fatal("the accept button cannot take Enter")
	}
	f.SetAcceptButton(nil)
	act()
	flushEvents(t)
	if clicks != 0 {
		t.Fatalf("clicked %d times", clicks)
	}
}
