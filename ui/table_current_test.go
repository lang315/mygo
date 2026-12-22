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
