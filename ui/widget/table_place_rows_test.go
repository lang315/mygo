package widget

import "testing"

// Rows deleted after the window took the grid's lines, and before what it does
// once it has them: the place of a row is that of the rows left.
func TestRowPlacesAfterADelete(t *testing.T) {
	tt, g := placeGrid(t, nil)
	tt.Frame()
	g.DeleteRows(1, 2)
	var line, gone int
	locked(func() { line, gone = g.lineOf(5), g.lineOf(1) })
	if line != 2 || gone != -1 {
		t.Errorf("row 5 is on line %d and row 1 on %d, want 2 and -1", line, gone)
	}

	// SetCurrentCell moves the cursor once ui has the lines, which a setter may
	// change first.
	g.SetCurrentCell(60, "Name")
	var move func()
	locked(func() { g.sync(); move = g.takeEdit(g.frame) })
	g.DeleteRows(3, 4, 60)
	move()
	settlePosts(t, tt)
	if k, _, ok := g.CurrentCell(); ok {
		t.Errorf("the current cell is in row %v, which is gone", k)
	}
}
