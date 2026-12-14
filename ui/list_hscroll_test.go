package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// hBarTop returns where the horizontal bar's track of the table's list starts,
// and whether it shows one: its content is wider than it.
func hBarTop(tt *Tester, l *ListElement[int, int]) (float32, bool) {
	e := l.c.e
	g := e.barGeometry(l.id, e.absRect(l.id))
	return g.hTrack.Y, g.horizontal
}

// hTable is a table of n rows whose columns, 900 DIPs, are wider than its
// 400 DIPs.
func hTable(n int, rtl, follow bool) (*Tester, *ListElement[int, int]) {
	var l *ListElement[int, int]
	cols := []TableColumn{{Title: "A", Width: 300, Fixed: true}, {Title: "B", Width: 300, Fixed: true}, {Title: "C", Width: 300, Fixed: true}}
	tt := NewTester(func() {
		tb := Table(ints(n), self, cols, func(row, col int) { Textf("r%dc%d", row, col) }).SelectMany(NewSet[int]())
		if follow {
			tb.Rows.FollowEnd()
		}
		l = tb.Rows
	}, 400, 300)
	if rtl {
		tt.SetDirection(RightToLeft)
	}
	tt.Frame()
	return tt, l
}

func wantLastAboveBar(t *testing.T, tt *Tester, l *ListElement[int, int], n int, what string) {
	t.Helper()
	tt.Frame()
	tt.Frame()
	top, ok := hBarTop(tt, l)
	if !ok {
		t.Fatalf("%s: no horizontal bar", what)
	}
	r, ok := rowBox(l, n-1)
	if !ok {
		t.Fatalf("%s: the last row is not built", what)
	}
	if r.Y+r.H > top {
		t.Errorf("%s: the last row ends at %v, under the bar's track at %v", what, r.Y+r.H, top)
	}
}

func TestTableScrolledToEndKeepsLastRowAboveHorizontalBar(t *testing.T) {
	const n = 100000
	tt, l := hTable(n, false, false)
	l.ScrollToEnd()
	wantLastAboveBar(t, tt, l, n, "ScrollToEnd")
}

func TestTableCtrlEndKeepsLastRowAboveHorizontalBar(t *testing.T) {
	const n = 100000
	tt, l := hTable(n, false, false)
	tt.Click("r0c0")
	tt.Key(0, KeyEnd)
	wantLastAboveBar(t, tt, l, n, "End")
	if macKeys {
		return // Ctrl+End moves the cursor only elsewhere
	}
	tt, l = hTable(n, false, false)
	tt.Click("r0c0")
	tt.Key(Ctrl, KeyEnd)
	wantLastAboveBar(t, tt, l, n, "Ctrl+End")
}

func TestTableScrollIntoViewLastRowKeepsItAboveHorizontalBar(t *testing.T) {
	const n = 1000
	tt, l := hTable(n, false, false)
	l.ScrollTo(n-1, style.Start)
	wantLastAboveBar(t, tt, l, n, "ScrollTo")
}

func TestTableFollowEndKeepsLastRowAboveHorizontalBar(t *testing.T) {
	const n = 1000
	tt, l := hTable(n, false, true)
	wantLastAboveBar(t, tt, l, n, "FollowEnd")
}

func TestTableRTLScrolledToEndKeepsLastRowAboveHorizontalBar(t *testing.T) {
	const n = 1000
	tt, l := hTable(n, true, false)
	l.ScrollToEnd()
	wantLastAboveBar(t, tt, l, n, "RTL ScrollToEnd")
}

// A List that scrolls sideways, with rows wider than it, is the same.
func TestListScrollXScrolledToEndKeepsLastRowAboveHorizontalBar(t *testing.T) {
	const n = 1000
	var l *ListElement[int, int]
	tt := NewTester(func() { l = List(ints(n), self, textRow).RowHeight(30).RowWidth(900) }, 400, 300)
	tt.Frame()
	l.ScrollToEnd()
	wantLastAboveBar(t, tt, l, n, "List RowWidth")
}

// A table that fits sideways reserves nothing: its last row ends at the
// bottom, as before.
func TestTableWithoutHorizontalScrollKeepsItsLastRowAtTheBottom(t *testing.T) {
	const n = 1000
	var l *ListElement[int, int]
	cols := []TableColumn{{Title: "A", Width: 100, Fixed: true}, {Title: "B", Width: 100, Fixed: true}}
	tt := NewTester(func() {
		l = Table(ints(n), self, cols, func(row, col int) { Textf("r%dc%d", row, col) }).Rows
	}, 400, 300)
	l.ScrollToEnd()
	tt.Frame()
	tt.Frame()
	if r, ok := rowBox(l, n-1); !ok || r.Y+r.H != 300 {
		t.Errorf("the last row is at %v (built %v); want it to end at 300", r, ok)
	}
}

// A list as high as its rows does not scroll for the room of its bar.
func TestListAsHighAsItsRowsKeepsNoRoomForItsBar(t *testing.T) {
	var l *ListElement[int, int]
	tt := NewTester(func() {
		Column().Children(func() {
			l = List(ints(4), self, textRow).RowHeight(30).RowWidth(900).Style(style.Padding(0), style.Grow(0))
		})
	}, 400, 300)
	tt.Frame()
	if off, content, view := l.v.bar(); content > view || off != 0 {
		t.Errorf("it scrolls: %v of rows in %v", content, view)
	}
}

// The room is kept whether the bar shows or not: the pointer coming over
// moves no row.
func TestTableHoverDoesNotMoveRowsOfAHorizontalBar(t *testing.T) {
	const n = 1000
	tt, l := hTable(n, false, false)
	l.ScrollToEnd()
	tt.Frame()
	tt.Frame()
	before, _ := rowBox(l, n-1)
	tt.MoveTo(Point{200, 150})
	tt.Frame()
	tt.Frame()
	if after, _ := rowBox(l, n-1); after != before {
		t.Errorf("hover moved the last row from %v to %v", before, after)
	}
}
