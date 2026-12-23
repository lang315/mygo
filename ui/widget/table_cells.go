package widget

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// cellChoosing is what a grid calls to choose cells, nil in one that chooses
// whole rows: functions made once by SelectCells, which nothing else refers to,
// so that its code is linked only for the table shapes (T, K) of programs that
// call it (see cellEditing).
type cellChoosing[T any, K comparable] struct {
	// frame gives f, before its rows are made and before cellEditing's, the
	// block of cells.
	frame func(f *gridFrame[T, K])
	// copy returns the cells of the block in the lines rows of those f shows as
	// text. Under mu.
	copy func(f *gridFrame[T, K], rows []int) string
	// paste writes what is on the clipboard in the block, nil without
	// PasteCells. On the window's thread, without mu.
	paste func(f *gridFrame[T, K])
	// fill gives f's block its handle, nil without SetFillHandle.
	fill func(f *gridFrame[T, K])

	// shown is the block's columns in ui, on the window's thread, and block the
	// grid's, under mu.
	shown *ui.Signal[ui.ColumnRange]
	block ui.ColumnRange
}

// SelectCells makes the user choose a block of cells rather than whole rows, as
// in a spreadsheet (WinForms' CellSelect): a click chooses a cell, a drag, a
// Shift-click and Shift with the arrows the cells from it, Ctrl+A (Cmd+A) all.
// A click in the index column or beside a check box chooses the whole row, and
// one on the index column's title every cell. Selected returns the rows of the
// block, SelectedCells its columns too, and the current cell, which F2 and Enter
// edit (EditColumn), is the one the block was last extended to.
//
// Ctrl+C and the Edit menu's Copy copy the block as Excel does: the cells of a
// row apart by tabs, a row a line, a cell holding a tab or a line break, or beginning
// with a quote, in quotes. A CopyFunc still decides what is copied.
//
// Calling it is also what links its code into the program, as with EditColumn.
func (t *DataGridViewWidget[T, K]) SelectCells() *DataGridViewWidget[T, K] {
	t.change(func() {
		if t.cells != nil {
			return
		}
		t.cells = &cellChoosing[T, K]{frame: t.cellsFrame, copy: t.copyCells, shown: ui.NewSignal(ui.ColumnRange{})}
		t.columns = t.uiColumns()
		t.remade()
	})
	return t
}

// SelectedCells returns the block of cells chosen (SelectCells): the keys of its
// rows and the titles of its columns, both in the order shown, without the rows
// of folded groups (SetGroupsCollapsible). In a grid that chooses whole rows
// the columns are all those shown.
func (t *DataGridViewWidget[T, K]) SelectedCells() (keys []K, columns []string) {
	mu.Lock()
	defer mu.Unlock()
	keys = t.shown(&t.chosen.value)
	if t.fold != nil {
		keys = t.fold.unfolded(keys)
	}
	for _, ci := range t.blockColumns() {
		columns = append(columns, t.cols[ci].Title)
	}
	return keys, columns
}

// cellsFrame is cellChoosing's frame.
func (t *DataGridViewWidget[T, K]) cellsFrame(f *gridFrame[T, K]) {
	mu.Lock()
	shown, fill := t.cells.shown, t.cells.fill
	mu.Unlock()
	f.tb.CellSelect(shown)
	if fill != nil {
		fill(f)
	}
	ui.Effect(func() {
		block := shown.Get()
		mu.Lock()
		t.cells.block = block
		mu.Unlock()
	})
}

// blockColumns returns the columns of the block, indexes into t.cols, in the
// order shown: every one shown in a grid that chooses whole rows. Under mu.
func (t *DataGridViewWidget[T, K]) blockColumns() []int {
	order := t.shownOrder()
	if t.cells == nil || t.cells.block.All {
		return order
	}
	at := func(title string) int {
		return slices.IndexFunc(order, func(ci int) bool { return t.cols[ci].Title == title })
	}
	a, b := at(t.cells.block.Anchor), at(t.cells.block.Cursor)
	if a < 0 || b < 0 {
		return nil
	}
	return order[min(a, b) : max(a, b)+1]
}

// copyCells is cellChoosing's copy.
func (t *DataGridViewWidget[T, K]) copyCells(f *gridFrame[T, K], rows []int) string {
	cols := t.blockColumns()
	var cells [][]string
	for _, line := range rows {
		r := f.rowAt(line)
		if r == nil {
			continue // a group's header
		}
		row := make([]string, len(cols))
		for j, ci := range cols {
			row[j] = t.cols[ci].Text(r)
		}
		cells = append(cells, row)
	}
	return cellsText(cells)
}

// cellsText returns cells as the text a spreadsheet copies: the cells of a row
// apart by tabs, a row a line, a cell holding either, or beginning with a quote,
// in quotes. An empty last line ends too, or it would read as none.
func cellsText(cells [][]string) string {
	var b strings.Builder
	for i, row := range cells {
		if i > 0 {
			b.WriteByte('\n')
		}
		for j, s := range row {
			if j > 0 {
				b.WriteByte('\t')
			}
			if strings.ContainsAny(s, "\t\r\n") || strings.HasPrefix(s, `"`) {
				s = `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
			}
			b.WriteString(s)
		}
	}
	if n := len(cells); n > 1 && len(cells[n-1]) == 1 && cells[n-1][0] == "" {
		b.WriteByte('\n')
	}
	return b.String()
}
