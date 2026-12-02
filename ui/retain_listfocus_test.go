package ui

import "testing"

// Rows that show whether their list has the focus (ListRow.ListFocused): kept
// while idle, and following the focus as it goes in, out and from one list to
// another, in the frame it moves (a click gives the focus in the first pass,
// and the rows are linked or built in the passes after).
func TestRetainRowsShowingTheFocusOfTheirList(t *testing.T) {
	p := newPair(t, 600, 400, func() func(c *Context) {
		mk := func() *ListState {
			sel := 0
			return &ListState{Key: func(i int) any { return i }, RowVersion: func(int) uint64 { return 0 }, Selected: &sel}
		}
		a, b := mk(), mk()
		return func(c *Context) {
			Row(c).Fill().Children(func() {
				for k, s := range []*ListState{a, b} {
					Column(c).Key(k).Grow(1).Children(func() {
						List(c, s, 30).Rows(func(r ListRow) {
							Textf(c, "list %d row %d focused=%v", k, r.Index, r.ListFocused())
						}).Grow(1)
					})
				}
			})
		}
	})
	p.idle(4)
	built, kept := p.kept.rt.rowsBuilt, p.kept.rt.rowsKept
	p.frame("idle")
	if b, k := p.kept.rt.rowsBuilt-built, p.kept.rt.rowsKept-kept; b != 0 || k == 0 {
		t.Errorf("idle: %d rows built, %d kept; want none built", b, k)
	}
	p.both(func(tt *Tester) { tt.ClickAt(100, 60) }) // list 0 takes the focus
	p.compare("click on list 0")
	p.frame("list 0 focused")
	p.frame("list 0 focused 2")
	built, kept = p.kept.rt.rowsBuilt, p.kept.rt.rowsKept
	p.frame("idle with the focus")
	if b, k := p.kept.rt.rowsBuilt-built, p.kept.rt.rowsKept-kept; b != 0 || k == 0 {
		t.Errorf("idle with the focus: %d rows built, %d kept; want none built", b, k)
	}
	p.both(func(tt *Tester) { tt.ClickAt(400, 60) }) // the focus goes to list 1
	p.compare("click on list 1")
	p.frame("list 1 focused")
	p.both(func(tt *Tester) { tt.SetFocused(false) }) // the window loses the focus
	p.compare("window blurred")
	p.frame("window blurred 2")
	p.both(func(tt *Tester) { tt.SetFocused(true) })
	p.compare("window focused")
	p.both(func(tt *Tester) { tt.Key(0, KeyTab) }) // out of the lists
	p.compare("tab")
	p.frame("tab 2")
	p.both(func(tt *Tester) { tt.Key(Shift, KeyTab) })
	p.compare("shift tab")
	p.frame("shift tab 2")
}

// The chosen rows of a list and of a table, gray while their list has no focus
// and in the accent while it has (ListState.KeepAccent), never asking it
// themselves: kept while idle, and as the focus goes in, across and out only
// the chosen rows are built again (rowKeep.emph), each showing what a fresh
// build shows.
func TestRetainChosenRowsFollowTheFocusOfTheirList(t *testing.T) {
	p := newPair(t, 600, 400, func() func(c *Context) {
		mk := func() *ListState {
			sel := 0
			return &ListState{Key: func(i int) any { return i }, RowVersion: func(int) uint64 { return 0 }, Selected: &sel}
		}
		a, b := mk(), mk()
		return func(c *Context) {
			Row(c).Fill().Children(func() {
				// Filling the window's height, for the pictures to show the rows.
				List(c, a, 30).Rows(func(r ListRow) { Textf(c, "list row %d", r.Index) }).Grow(1).Fill()
				Table(c, b, []TableColumn{{Title: "A"}, {Title: "B"}}, 30, func(row, col int) { Textf(c, "table %d %d", row, col) }).Grow(1).Fill()
			})
		}
	})
	p.idle(4)
	built := func(what string, want int, act func()) {
		t.Helper()
		b, k := p.kept.rt.rowsBuilt, p.kept.rt.rowsKept
		act()
		if got := p.kept.rt.rowsBuilt - b; got != want || p.kept.rt.rowsKept == k {
			t.Errorf("%s: %d rows built, %d kept; want %d built", what, got, p.kept.rt.rowsKept-k, want)
		}
	}
	built("idle", 0, func() { p.frame("idle") })
	built("tab into the list", 1, func() {
		p.both(func(tt *Tester) { tt.Key(0, KeyTab) })
		p.compare("tab into the list")
		p.frame("list focused")
	})
	built("idle with the focus", 0, func() { p.frame("idle with the focus") })
	built("tab into the table", 2, func() {
		p.both(func(tt *Tester) { tt.Key(0, KeyTab) })
		p.compare("tab into the table")
		p.frame("table focused")
	})
	built("shift tab back into the list", 2, func() {
		p.both(func(tt *Tester) { tt.Key(Shift, KeyTab) })
		p.compare("shift tab")
		p.frame("list focused again")
	})
}
