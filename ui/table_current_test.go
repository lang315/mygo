package ui

import (
	"fmt"
	"slices"
	"testing"
)

// A press and the arrows move the current cell, Enter and F2 and a double
// click ask to edit it, and a row double-clicked to edit is not activated.
func TestTableCurrentCell(t *testing.T) {
	col := NewSignal("")
	var asked []string
	activated, edits := 0, true
	var tb *TableElement[int, int]
	cols := []TableColumn{{ID: "check", Width: 40}, {Title: "a", Width: 100}, {Title: "b", Width: 100}}
	tt := NewTester(func() {
		tb = Table([]int{0, 1, 2}, func(i int) int { return i }, cols, func(i, c int) { Text(string(rune('p' + i*3 + c))) }).
			SelectMany(NewSet[int]()).
			CurrentCell(col, func(i, c int, by CellPress) bool {
				asked = append(asked, fmt.Sprint(i, cols[c].Title, by.Key == KeyF2, by.Key == 0))
				return edits
			}, nil)
		tb.OnActivate(func(int) { activated++ })
	}, 400, 300)
	r, _ := tt.Find("t") // row 1, column a
	tt.ClickAt(Point{r.X + 1, r.Y + 1})
	if col.Peek() != "a" {
		t.Fatalf("the current column is %q after a press on a", col.Peek())
	}
	tt.Key(0, KeyF2)
	tt.Key(0, KeyRight)
	tt.Key(0, KeyRight)
	tt.Key(0, KeyEnter)
	tt.Key(0, KeyLeft)
	tt.Key(0, KeyLeft) // the check boxes' column is no cell
	tt.Key(0, KeyF2)
	r, _ = tt.Find("x") // row 2, column b
	tt.ClickAt(Point{r.X + 1, r.Y + 1})
	tt.ClickCount(Point{r.X + 1, r.Y + 1}, 2)
	want := []string{"1atrue false", "1bfalse false", "1atrue false", "2bfalse true"}
	if !slices.Equal(asked, want) || activated != 0 {
		t.Fatalf("asked %q, activated %d", asked, activated)
	}
	edits = false
	tt.Key(0, KeyEnter)
	if activated != 1 {
		t.Fatalf("Enter on a cell that does not edit activated the row %d times", activated)
	}
}

// In a table choosing cells the current cell is the block's Cursor: a press and
// the arrows move both, Shift extends the block from it, the app's column moves
// the block, and Enter and a double click ask to edit it.
func TestTableCurrentCellOfABlock(t *testing.T) {
	col, cells := NewSignal(""), NewSignal(ColumnRange{})
	var asked []string
	cols := []TableColumn{{ID: "check", Width: 40, RowHeader: true}, {Title: "a", Width: 100}, {Title: "b", Width: 100}, {Title: "c", Width: 100}}
	tt := NewTester(func() {
		Table([]int{0, 1, 2}, func(i int) int { return i }, cols, func(i, c int) { Text(fmt.Sprint(cols[c].Title, i)) }).
			SelectMany(NewSet[int]()).CellSelect(cells).
			CurrentCell(col, func(i, c int, by CellPress) bool {
				asked = append(asked, fmt.Sprint(i, cols[c].Title))
				return true
			}, nil)
	}, 400, 300)
	t.Cleanup(tt.Close)
	is := func(when, current string, block ColumnRange) {
		t.Helper()
		if col.Peek() != current || cells.Peek() != block {
			t.Fatalf("%s: the current column is %q and the block %+v, want %q and %+v", when, col.Peek(), cells.Peek(), current, block)
		}
	}
	press := func(cell string, clicks int) {
		r, ok := tt.Find(cell)
		if !ok {
			t.Fatalf("no cell %s", cell)
		}
		tt.ClickCount(Point{r.X + 1, r.Y + 1}, clicks)
	}
	press("b1", 1)
	is("a press on b", "b", ColumnRange{Cursor: "b", Anchor: "b"})
	tt.Key(0, KeyRight)
	is("Right", "c", ColumnRange{Cursor: "c", Anchor: "c"})
	tt.Key(Shift, KeyLeft)
	is("Shift+Left", "b", ColumnRange{Cursor: "b", Anchor: "c"})
	tt.Key(0, KeyEnter)
	col.Set("a")
	tt.Frame()
	is("the app's a", "a", ColumnRange{Cursor: "a", Anchor: "a"})
	tt.Key(0, KeyLeft) // the row header is no cell
	is("Left at the first", "a", ColumnRange{Cursor: "a", Anchor: "a"})
	press("c2", 1)
	press("c2", 2)
	if want := []string{"1b", "2c"}; !slices.Equal(asked, want) {
		t.Fatalf("asked to edit %q, want %q", asked, want)
	}
}
