package widget

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

// An entry moved to another box keeps its caret: typing goes where the
// caret was, not to the end.
func TestReparentedWidgetKeepsItsState(t *testing.T) {
	e := TextBox().SetText("abcdef")
	left, right := VBox(0).Add(e), VBox(0)
	tt := tester(t, HBox(0).Add(left, right))
	e.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	left.Remove(e)
	right.Add(e)
	tt.Frame()
	e.Focus()
	tt.Frame()
	tt.Type("X")
	tt.Frame()
	if got := e.Text(); got != "abXcdef" {
		t.Fatalf("text %q after moving the entry and typing X, want abXcdef", got)
	}
}

// A widget moved to another window leaves the keeper of the first, which
// would otherwise keep its old state there for as long as the app holds it.
func TestWidgetMovedToAnotherWindowLeavesTheFirst(t *testing.T) {
	e := TextBox()
	a := NewForm("Move A", 300, 200).SetContent(e)
	b := NewForm("Move B", 300, 200).SetContent(Label("b"))
	a.Show()
	defer a.Close()
	b.Show()
	defer b.Close()
	fa, fb := waitFake(t, "Move A"), waitFake(t, "Move B")
	frame(fa)
	frame(fb)
	a.SetContent(Label("a"))
	b.SetContent(e)
	frame(fb)
	frame(fa)
	mu.Lock()
	_, held := a.keep.widgets[e.id]
	mu.Unlock()
	if held {
		t.Fatal("the first window still keeps the entry moved to another")
	}
}

// An entry moved to another window keeps the focus and where its caret
// was.
func TestWidgetMovedToAnotherWindowKeepsItsCaret(t *testing.T) {
	e := TextBox().SetText("abc").Focus()
	a := NewForm("Caret A", 300, 200).SetContent(e)
	b := NewForm("Caret B", 300, 200).SetContent(Label("b"))
	a.Show()
	defer a.Close()
	b.Show()
	defer b.Close()
	fa, fb := waitFake(t, "Caret A"), waitFake(t, "Caret B")
	frame(fa)
	mygo.RunOnMain(func() {
		s := fa.FakeSurface()
		s.Send(platform.SurfaceEvent{Kind: platform.KeyPressed, Key: platform.Key(ui.KeyHome)})
		s.Frame()
	})
	if st := fa.FakeSurface().TextInputState(); !st.Active || st.Start != 0 {
		t.Fatalf("first window: text input %+v, want active with the caret at 0", st)
	}
	a.SetContent(Label("a"))
	b.SetContent(e)
	frame(fa)
	frame(fb)
	frame(fb)
	if st := fb.FakeSurface().TextInputState(); !st.Active || st.Start != 0 || st.End != 0 {
		t.Fatalf("other window: text input %+v, want active with the caret at 0", st)
	}
}
