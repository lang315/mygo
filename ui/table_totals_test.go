package ui

import "testing"

// The totals of a table, under it (Totals) and on its sections' headers
// (SectionCells), stay under their columns as these are resized, reordered,
// scrolled sideways, and pinned.
func TestTableTotalsFollowTheColumns(t *testing.T) {
	lay := NewSignalFunc(TableLayout{}, TableLayout.Equal)
	cols := []TableColumn{{Title: "a", Width: 100, Frozen: true}, {Title: "b", Width: 200}, {Title: "c", Width: 300}}
	items := []int{-1, 1, 2, -2, 3}
	var tb *TableElement[int, int]
	tt := NewTester(func() {
		Column().Children(func() {
			tb = Table(items, func(i int) int { return i }, cols, func(i, c int) {
				if i > 0 && c == 1 {
					Text("cell")
				}
			}).Header(func(i int) bool { return i < 0 }).Columns(lay)
			tb.SectionCells(func(i, c int) {
				if i == -1 && c > 0 {
					Text("group " + cols[c].Title)
				}
			})
			tb.Totals(func(_ Element, c int) { Text("sum " + cols[c].Title) })
		})
	}, 300, 300)
	x := func(s string) float32 {
		t.Helper()
		r, ok := tt.Find(s)
		if !ok {
			t.Fatalf("no %q in %q", s, tt.Texts())
		}
		return r.X
	}
	under := func(what string) {
		t.Helper()
		at := x("cell")
		if s, g := x("sum b"), x("group b"); s != at || g != at {
			t.Errorf("%s: the cells of b are at %v, its total at %v, its group's at %v", what, at, s, g)
		}
	}
	under("at first")
	was := x("cell")
	lay.Set(TableLayout{Widths: map[string]float32{"a": 60}})
	tt.Frame()
	under("a narrower")
	if at := x("cell"); at != was-40 {
		t.Errorf("a 40 DIPs narrower, b went from %v to %v", was, at)
	}
	tt.Scroll(Point{150, 100}, 30, 0)
	tt.Advance(1e9)
	under("scrolled")
	if at, a := x("cell"), x("sum a"); at != was-70 || a != 10 {
		t.Errorf("scrolled 30 DIPs, b is at %v, the pinned a at %v", at, a)
	}
	lay.Set(TableLayout{Order: []string{"a", "c", "b"}})
	tt.Frame()
	tt.Scroll(Point{150, 100}, 300, 0)
	tt.Advance(1e9)
	under("moved")
}

// A cell styled with RowCell, in rows LeastHeights makes low.
func TestTableRowCell(t *testing.T) {
	var cells []Element
	tt := NewTester(func() {
		tb := Table([]int{1}, func(i int) int { return i }, []TableColumn{{Title: "a"}, {Title: "b"}}, func(i, c int) { Text("x") })
		tb.RowHeight(0)
		tb.LeastHeights(26, 0)
		tb.RowCell(func(cell Element, col int) {
			if col != len(cells) {
				t.Errorf("the cell %d is given as %d", len(cells), col)
			}
			cells = append(cells, cell)
		})
	}, 300, 300)
	tt.Frame()
	if len(cells) != 2 || cells[0].Bounds().H != 26 {
		t.Fatalf("%d cells: %v", len(cells), cells[0].Bounds())
	}
}
