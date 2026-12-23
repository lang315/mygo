package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// cellGrid is editGrid with its cells chosen as a block (SelectCells).
func cellGrid(t *testing.T) (*ui.Tester, *DataGridViewWidget[acct, int], chan string) {
	t.Helper()
	tt, grid, ends := editGrid(t)
	grid.SelectCells()
	settleTable(tt)
	return tt, grid, ends
}

// blockIs fails unless the block chosen is of the rows keys and the columns.
func blockIs(t *testing.T, grid *DataGridViewWidget[acct, int], keys []int, columns ...string) {
	t.Helper()
	if ks, cols := grid.SelectedCells(); !slices.Equal(ks, keys) || !slices.Equal(cols, columns) {
		t.Fatalf("the block is rows %v of columns %q, want %v of %q", ks, cols, keys, columns)
	}
}

func TestSelectCellsChoosesABlock(t *testing.T) {
	tt, grid, _ := cellGrid(t)
	click(t, tt, "ann")
	blockIs(t, grid, []int{1}, "Name")
	if err := clickWith(tt, ui.Shift, "10"); err != nil { // bob's score
		t.Fatal(err)
	}
	blockIs(t, grid, []int{1, 2}, "Name", "Score")
	if got := grid.Selected(); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("Selected = %v, want the rows of the block, 1 and 2", got)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if ks, _ := grid.SelectedCells(); len(ks) != 1 {
		t.Fatalf("Down left %d rows chosen, want 1", len(ks))
	}
	tt.Key(ui.Cmd, ui.KeyA)
	blockIs(t, grid, []int{1, 2, 3}, "Id", "Name", "Score")
}

func TestSelectCellsCopiesTheBlockAsASpreadsheetDoes(t *testing.T) {
	tt, grid, _ := cellGrid(t)
	grid.UpdateRow(2, func(a *acct) { a.name = "bo\"b\tby\nx" })
	settleTable(tt)
	click(t, tt, "ann")
	if err := clickWith(tt, ui.Shift, "20"); err != nil {
		t.Fatal(err)
	}
	const want = "ann\t30\n\"bo\"\"b\tby\nx\"\t10\ncat\t20"
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
	grid.CopyFunc(func([]int) string { return "mine" })
	tt.Command("copy")
	if got := tt.Clipboard(); got != "mine" {
		t.Fatalf("copied %q with a CopyFunc, want what it returns", got)
	}
}

// The columns of the block are those between its ends as the header shows them.
func TestSelectCellsFollowsTheOrderShown(t *testing.T) {
	tt, grid, _ := cellGrid(t)
	grid.SetColumnsLayout(ui.TableLayout{Order: []string{"Score", "Id", "Name"}})
	settleTable(tt)
	click(t, tt, "30") // ann's score
	// "#2" names the row too: the press goes to the cell.
	r := find(t, tt, "10")
	clickAtWith(tt, ui.Shift, r.X+110, r.Y+r.H/2)
	tt.Frame()
	blockIs(t, grid, []int{1, 2}, "Score", "Id")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "30\t#1\n10\t#2" {
		t.Fatalf("copied %q", got)
	}
}

// The cell the keys and the program edit is the block's.
func TestSelectCellsKeepsTheCurrentCell(t *testing.T) {
	tt, grid, _ := cellGrid(t)
	click(t, tt, "bob")
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if k, col, ok := grid.CurrentCell(); !ok || k != 2 || col != "Score" {
		t.Fatalf("CurrentCell = %v %q %v after Right, want 2 Score", k, col, ok)
	}
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	if k, col, ok := grid.EditingCell(); !ok || k != 2 || col != "Score" {
		t.Fatalf("F2 edits %v %q %v, want 2 Score", k, col, ok)
	}
	grid.CancelEdit()
	if !grid.SetCurrentCell(3, "Name") {
		t.Fatal("SetCurrentCell refused 3 Name")
	}
	settleTable(tt)
	blockIs(t, grid, []int{3}, "Name")
}

// The index column and the check boxes stand for their rows.
func TestSelectCellsRowHeaders(t *testing.T) {
	tt, grid, _ := cellGrid(t)
	grid.IndexColumn().CheckboxColumn()
	settleTable(tt)
	r := find(t, tt, "bob")
	click(t, tt, "ann")
	index := find(t, tt, "2") // the number of bob's row
	tt.ClickAt(point(index.X+1, r.Y+r.H/2))
	tt.Frame()
	blockIs(t, grid, []int{2}, "Id", "Name", "Score")
	click(t, tt, "ann")
	for range 5 {
		tt.Key(0, ui.KeyLeft)
	}
	tt.Frame()
	blockIs(t, grid, []int{1}, "Id")
}

// A grid that did not ask for it chooses whole rows, as before.
func TestSelectedCellsOfWholeRows(t *testing.T) {
	tt, grid, _ := editGrid(t)
	click(t, tt, "bob")
	blockIs(t, grid, []int{2}, "Id", "Name", "Score")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "#2\tbob\t10" {
		t.Fatalf("copied %q, want the whole row", got)
	}
}
