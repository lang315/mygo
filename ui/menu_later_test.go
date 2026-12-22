package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
)

// laterView is a row whose menu is made Later; it counts the builds that
// open the menu, and the ones that fill it.
type laterView struct {
	opens, fills int
	open         func()
	disabled     *Signal[bool]
	items        []string
	chosen       string
	row          Element
}

func newLaterView() *laterView {
	return &laterView{disabled: NewSignal(false), items: []string{"A", "B"}}
}

func (v *laterView) view() {
	v.row = Row().Style(style.Padding(8)).Disabled(v.disabled).Children(func() {
		Text("Row")
	}).ContextMenu(func(m *Menu) {
		if o := m.Later(); o != nil {
			v.opens++
			v.open = o
			return
		}
		v.fills++
		for _, it := range v.items {
			m.Item(it).OnClick(func() { v.chosen = it })
		}
	})
}

func rightClickRow(t *testing.T, tt *Tester) {
	t.Helper()
	if err := tt.RightClick("Row"); err != nil {
		t.Fatal(err)
	}
}

func TestMenuLaterOpensWhenTheItemsAreKnown(t *testing.T) {
	v := newLaterView()
	tt := NewTester(v.view, 300, 200)
	rightClickRow(t, tt)
	if tt.Menu() != nil || v.open == nil {
		t.Fatalf("menu %v before the items are known, open %v", tt.Menu(), v.open != nil)
	}
	v.open()
	tt.Frame()
	if m := tt.Menu(); !slices.Equal(m, []string{"A", "B"}) {
		t.Fatalf("menu %q", m)
	}
	if err := tt.ChooseMenuItem("B"); err != nil || v.chosen != "B" {
		t.Fatalf("chosen %q, %v", v.chosen, err)
	}
	// A key since the click: the menu is no longer wanted.
	tt.CloseMenu()
	rightClickRow(t, tt)
	tt.Key(0, KeyEscape)
	v.open()
	tt.Frame()
	if tt.Menu() != nil {
		t.Fatalf("menu %q opened after a key", tt.Menu())
	}
}

func TestMenuLaterReopenFlagDoesNotLeak(t *testing.T) {
	v := newLaterView()
	v.items = []string{}
	tt := NewTester(v.view, 300, 200)
	rightClickRow(t, tt)
	v.open() // opens nothing: no items came
	tt.Frame()
	rightClickRow(t, tt)
	if v.opens != 2 || v.fills != 1 || tt.Menu() != nil {
		t.Fatalf("Later opened %d times, want 2; fills %d, menu %q: a stale reopen flag skipped it", v.opens, v.fills, tt.Menu())
	}
}

func TestMenuLaterDroppedByBlurScrollAndAnotherAsk(t *testing.T) {
	for name, undo := range map[string]func(tt *Tester, v *laterView){
		"blur":   func(tt *Tester, _ *laterView) { tt.SetFocused(false) },
		"scroll": func(tt *Tester, _ *laterView) { tt.Scroll(Point{10, 10}, 0, 5) },
		"asked": func(tt *Tester, v *laterView) {
			// A menu asked for without a press, as assistive technology does.
			tt.e.x(v.row.id).onMenu(Point{1, 1}, false)
		},
		"disabled": func(_ *Tester, v *laterView) { v.disabled.Set(true) },
	} {
		t.Run(name, func(t *testing.T) {
			v := newLaterView()
			tt := NewTester(v.view, 300, 200)
			rightClickRow(t, tt)
			open := v.open
			undo(tt, v)
			tt.CloseMenu()
			open()
			tt.Frame()
			if tt.Menu() != nil || v.fills != 0 {
				t.Fatalf("menu %q opened after %s", tt.Menu(), name)
			}
		})
	}
}

// A menu made Later is shown at the point the user asked for, in the
// window's DIPs, as one made at once.
func TestZoomLaterMenuOpensAtTheWindowsPoint(t *testing.T) {
	menuAt := func(z float32) Point {
		v := newLaterView()
		tt := NewTester(func() { Current().SetZoom(z); v.view() }, 400, 300)
		rightClickRow(t, tt)
		if v.open == nil {
			t.Fatalf("zoom %v: the menu was not made Later", z)
		}
		v.open()
		tt.Frame()
		if m := tt.Menu(); !slices.Equal(m, []string{"A", "B"}) {
			t.Fatalf("zoom %v: menu %q", z, m)
		}
		return tt.h.menuAt
	}
	m1, m2 := menuAt(1), menuAt(2)
	if m1 == (Point{}) {
		t.Fatal("the unzoomed menu opened at the origin")
	}
	if m2 != (Point{2 * m1.X, 2 * m1.Y}) {
		t.Errorf("a menu made Later opened at %v zoomed 2 times, %v unzoomed: want twice", m2, m1)
	}
}
