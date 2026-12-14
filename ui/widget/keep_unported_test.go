//go:build widget_unported

package widget

import (
	"slices"
	"testing"
	"weak"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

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
	ws := map[*Form]*window{}
	for _, w := range windows {
		ws[w.form] = w
	}
	mu.Unlock()
	held := slices.ContainsFunc(ws[a].kept, func(k weak.Pointer[kept]) bool {
		at := k.Value()
		return at != nil && at.b == &e.core
	})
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
