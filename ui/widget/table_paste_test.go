package widget

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// pasteGrid is cellGrid that takes what is pasted.
func pasteGrid(t *testing.T) (*ui.Tester, *DataGridViewWidget[acct, int], chan string) {
	t.Helper()
	tt, grid, ends := editGrid(t)
	grid.PasteCells()
	settleTable(tt)
	return tt, grid, ends
}

// paste presses Ctrl+V with text on the clipboard.
func paste(tt *ui.Tester, text string) {
	tt.SetClipboard(text)
	tt.Key(ui.Cmd, ui.KeyV)
	settleTable(tt)
}

// rowsAre fails unless the grid shows rows, each "name score".
func rowsAre(t *testing.T, grid *DataGridViewWidget[acct, int], rows ...string) {
	t.Helper()
	_, cells := grid.ShownCells()
	var got []string
	for _, c := range cells {
		got = append(got, c[1]+" "+c[2])
	}
	if !slices.Equal(got, rows) {
		t.Fatalf("the rows are %q, want %q", got, rows)
	}
}

func TestPasteABlockFromTheFirstCell(t *testing.T) {
	tt, grid, ends := pasteGrid(t)
	click(t, tt, "bob")
	paste(tt, "\"Đỗ\tVăn\"\t7\r\nLan\t8\r\nbelow the last row\t9\r\n")
	rowsAre(t, grid, "ann 30", "Đỗ\tVăn 7", "Lan 8")
	blockIs(t, grid, []int{2, 3}, "Name", "Score")
	var got []string
	for range 4 {
		got = append(got, <-ends)
	}
	if want := []string{"2:Name", "2:Score", "3:Name", "3:Score"}; !slices.Equal(got, want) {
		t.Fatalf("OnCellEndEdit ran for %q, want %q", got, want)
	}
	if k, col, _ := grid.CurrentCell(); k != 2 || col != "Name" {
		t.Fatalf("the current cell is %v %q, want the first pasted, 2 Name", k, col)
	}
}

func TestPasteOneValueFillsTheBlock(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	click(t, tt, "30")
	if err := clickWith(tt, ui.Shift, "20"); err != nil {
		t.Fatal(err)
	}
	paste(tt, "5\r\n")
	rowsAre(t, grid, "ann 5", "bob 5", "cat 5")
}

// Nothing is written when one cell is refused, and the user sees which and why.
func TestPasteIsAllOrNothing(t *testing.T) {
	tt, grid, ends := pasteGrid(t)
	click(t, tt, "ann")
	paste(tt, "x\t1\ny\ttwo\nz\t3")
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
	if len(ends) != 0 {
		t.Fatalf("OnCellEndEdit ran for %q", <-ends)
	}
	if k, col, ok := grid.EditingCell(); !ok || k != 2 || col != "Score" {
		t.Fatalf("the cell edited is %v %q %v, want the refused, 2 Score", k, col, ok)
	}
	if got := grid.editDraft(); got != "two" {
		t.Fatalf("the editor holds %q, want what was refused", got)
	}
	if !shows(tt, "Nothing was pasted: Score must be a number") {
		t.Fatalf("no message in %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	settleTable(tt)
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
}

// A cell that does not edit takes its place in the pasted text, and stays.
func TestPasteStepsOverReadOnlyCells(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	click(t, tt, "ann")
	tt.Key(0, ui.KeyLeft) // Id
	paste(tt, "#9\tAnna\t31")
	rowsAre(t, grid, "Anna 31", "bob 10", "cat 20")
	grid.SetReadOnly(true)
	settleTable(tt)
	paste(tt, "#9\tno\t1")
	rowsAre(t, grid, "Anna 31", "bob 10", "cat 20")
}

// The rows are those shown as the user pastes, though the first write sorts
// them again.
func TestPasteIntoASortedColumn(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	grid.Sort("Name", false)
	settleTable(tt)
	click(t, tt, "ann")
	paste(tt, "z\ny\nx")
	names := map[int]string{}
	for _, k := range []int{1, 2, 3} {
		a, _ := grid.Row(k)
		names[k] = a.name
	}
	if names[1] != "z" || names[2] != "y" || names[3] != "x" {
		t.Fatalf("the names are %v, want 1 z, 2 y, 3 x", names)
	}
}

// Headers of groups are stepped over.
func TestPasteAcrossGroups(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	grid.SetGroupBy(func(a *acct) string { return strings.Repeat("g", a.id) })
	settleTable(tt)
	click(t, tt, "ann")
	paste(tt, "a\nb\nc")
	rowsAre(t, grid, "a 30", "b 10", "c 20")
}

func TestPasteSetThatPanicsLeavesItsRow(t *testing.T) {
	got := reports(t)
	tt, grid, _ := pasteGrid(t)
	setErr := errors.New("set")
	grid.EditColumn("Name", CellEditor[acct]{Set: func(a *acct, s string) {
		a.name = s
		if s == "bad" {
			panic(setErr)
		}
	}})
	settleTable(tt)
	click(t, tt, "ann")
	paste(tt, "a\nbad\nc")
	rowsAre(t, grid, "a 30", "bob 10", "c 20")
	// The report is posted: take it, so that it cannot reach a later test.
	if r := received(t, got); r.v != setErr {
		t.Fatalf("reported %v, want %v", r.v, setErr)
	}
}

func TestPasteFromTheEditMenu(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	click(t, tt, "bob")
	tt.SetClipboard("Bo")
	tt.Command("paste")
	settleTable(tt)
	rowsAre(t, grid, "ann 30", "Bo 10", "cat 20")
}

// While a cell is edited the paste is its editor's.
func TestPasteInTheEditor(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	click(t, tt, "bob")
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	paste(tt, "Bo")
	if got := grid.editDraft(); got != "Bo" {
		t.Fatalf("the editor holds %q, want what was pasted over its text", got)
	}
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
}

// Without PasteCells Ctrl+V changes nothing.
func TestSelectCellsAloneDoesNotPaste(t *testing.T) {
	tt, grid, _ := cellGrid(t)
	click(t, tt, "ann")
	paste(tt, "x")
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
}

func TestParseCells(t *testing.T) {
	for _, c := range []struct {
		text string
		want [][]string
	}{
		{"", nil},
		{"\r\n", [][]string{{""}}}, // an empty cell of Excel's
		{"a", [][]string{{"a"}}},
		{"a\tb\r\nc\t\r\n", [][]string{{"a", "b"}, {"c", ""}}},
		{"\"x\ty\"\t\"q\"\"q\"\n\"l1\nl2\"", [][]string{{"x\ty", `q"q`}, {"l1\nl2"}}},
		{"5\" pipe\t\"open", [][]string{{`5" pipe`, `"open`}}},
		{"\"a\"b\tc", [][]string{{`"a"b`, "c"}}},
		{"a\n\nb", [][]string{{"a"}, {""}, {"b"}}},
	} {
		if got := parseCells(c.text); !slices.EqualFunc(got, c.want, slices.Equal) {
			t.Errorf("parseCells(%q) = %q, want %q", c.text, got, c.want)
		}
	}
}

// Pasted, the block is as wide as the widest line, and its first cell is the
// current one, wherever the drag that chose the block ended.
func TestPasteRaggedLines(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	ran := make(chan struct{}, 8)
	click(t, tt, "ann")
	if err := clickWith(tt, ui.Shift, "cat"); err != nil {
		t.Fatal(err)
	}
	settleTable(tt)
	grid.OnSelectionChanged(func() { ran <- struct{}{} })
	paste(tt, "Lan\t7\nMai")
	rowsAre(t, grid, "Lan 7", "Mai 10", "cat 20")
	blockIs(t, grid, []int{1, 2}, "Name", "Score")
	if k, col, _ := grid.CurrentCell(); k != 1 || col != "Name" {
		t.Fatalf("the current cell is %v %q, want 1 Name", k, col)
	}
	received(t, ran)
}

// What the grid copies it pastes back, an empty last cell among it.
func TestPasteWhatWasCopiedWithAnEmptyCell(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	grid.UpdateRow(2, func(a *acct) { a.name = "" })
	settleTable(tt)
	click(t, tt, "ann")
	tt.Key(ui.Shift, ui.KeyDown)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := parseCells(tt.Clipboard()); len(got) != 2 {
		t.Fatalf("copied %q, which pastes as %q, want 2 rows", tt.Clipboard(), got)
	}
}

// SetCurrentCell chooses one cell, on the column the block was on too.
func TestSetCurrentCellLeavesOneCell(t *testing.T) {
	tt, grid, _ := pasteGrid(t)
	click(t, tt, "30")
	if err := clickWith(tt, ui.Shift, "bob"); err != nil {
		t.Fatal(err)
	}
	blockIs(t, grid, []int{1, 2}, "Name", "Score")
	grid.SetCurrentCell(3, "Name")
	settleTable(tt)
	blockIs(t, grid, []int{3}, "Name")
	tt.Key(ui.Cmd, ui.KeyA)
	grid.SetCurrentCell(3, "Name")
	settleTable(tt)
	blockIs(t, grid, []int{3}, "Name")
}
