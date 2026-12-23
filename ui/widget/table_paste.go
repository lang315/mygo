package widget

import (
	"errors"
	"slices"
	"strings"
)

// PasteCells makes the grid choose cells (SelectCells) and take what the user
// pastes in them, as a spreadsheet does: Ctrl+V and the Edit menu's Paste write
// the cells of the text on the clipboard, a line a row and apart by tabs, as
// Excel copies them. One value fills the block; more go in from its first cell,
// on the rows and columns shown from there, and those past the last are left
// out. A cell that does not edit (EditColumn, CanEdit, SetReadOnly) keeps what
// it holds.
//
// A paste is whole or not at all. Every cell's Validate is asked first, each of
// the row as it was before the paste, and one refusal writes nothing: that cell
// opens its editor with the text refused and why. OnCellEndEdit runs for each
// cell written. A Set that panics leaves its row as it was, and the other rows
// are written.
func (t *DataGridViewWidget[T, K]) PasteCells() *DataGridViewWidget[T, K] {
	t.SelectCells()
	t.change(func() {
		t.enableEdit()
		t.cells.paste = t.paste
		t.remade()
	})
	return t
}

// paste is cellChoosing's paste. On the window's thread, without mu.
func (t *DataGridViewWidget[T, K]) paste(f *gridFrame[T, K]) {
	values := parseCells(f.c.Clipboard().Text())
	if len(values) == 0 {
		return
	}
	t.change(func() {
		if t.ed().readOnly || t.commitEditLocked(nil) != nil {
			return
		}
		writes, rows := t.pasted(values)
		if len(rows) == 0 || !t.writeCells(writes, "Nothing was pasted: ") {
			return
		}
		if len(values) > 1 || len(values[0]) > 1 {
			// The block is what was pasted, the current cell its first.
			wide := slices.MaxFunc(values[:len(rows)], func(a, b []string) int { return len(a) - len(b) })
			order := t.shownOrder()
			first := slices.Index(order, writes[0].col)
			last := min(first+len(wide), len(order)) - 1
			t.ed().pendingCur = &curCell[K]{key: rows[0], col: t.cols[order[first]].Title, to: t.cols[order[last]].Title}
			if !slices.Equal(rows, t.shown(&t.chosen.value)) {
				t.setSelected(rows)
				t.selectionChanged()
			}
		}
	})
	t.flushEdit()
}

// cellWrite is a text to write in a cell.
type cellWrite[K comparable] struct {
	key  K
	col  int // an index into the grid's columns
	text string
}

// pasted returns where values go in the grid, row by row, and the keys of the
// rows. Under mu.
func (t *DataGridViewWidget[T, K]) pasted(values [][]string) (writes []cellWrite[K], rows []K) {
	chosen, cols := t.shown(&t.chosen.value), t.blockColumns()
	if t.fold != nil {
		chosen = t.fold.unfolded(chosen) // a folded row is not written
	}
	if len(chosen) == 0 || len(cols) == 0 {
		return nil, nil
	}
	if len(values) == 1 && len(values[0]) == 1 {
		for _, k := range chosen {
			for _, ci := range cols {
				writes = append(writes, cellWrite[K]{k, ci, values[0][0]})
			}
		}
		return writes, chosen
	}
	order := t.shownOrder()
	order = order[slices.Index(order, cols[0]):]
	at := t.positionOf(chosen[0])
	for _, line := range values {
		for t.fold != nil && at < t.view.Len() && t.lineAt(at) < 0 {
			at++
		}
		if at >= t.view.Len() {
			break
		}
		k := t.key(&t.src.rows[t.view.Row(at)])
		at++
		rows = append(rows, k)
		for j, text := range line[:min(len(line), len(order))] {
			writes = append(writes, cellWrite[K]{k, order[j], text})
		}
	}
	return writes, rows
}

// writeCells writes the cells of writes, which are row by row, or none and
// reports false when a Validate refuses one: its editor then shows the text and,
// after refused, why. Those that do not edit, or hold the text already, are left
// out. Under mu, in change; flushEdit delivers what it wrote.
func (t *DataGridViewWidget[T, K]) writeCells(writes []cellWrite[K], refused string) bool {
	d := t.ed()
	var do []cellWrite[K]
	for _, w := range writes {
		i, there := t.src.index[w.key]
		if !there {
			continue
		}
		r := &t.src.rows[i]
		if !t.canEdit(r, w.col) || t.editText(r, w.col) == w.text {
			continue
		}
		if validate := t.cols[w.col].editor().Validate; validate != nil {
			var err error
			if v, stack, panicked := runColumnFn(func() { err = validate(r, w.text) }); panicked {
				d.panics = append(d.panics, reported{v, stack})
				return false
			}
			if err != nil {
				t.refuseCell(w, errors.New(refused+err.Error()))
				return false
			}
		}
		do = append(do, w)
	}
	if step := t.setCells(do); t.editing.record != nil {
		t.editing.record(step)
	}
	return true
}

// setCells writes the cells of do, row by row, and returns those it changed: a Set
// that panics leaves its row as it was. Under mu, in change; flushEdit tells of
// them.
func (t *DataGridViewWidget[T, K]) setCells(do []cellWrite[K]) (wrote []cellChange[K]) {
	d := t.ed()
	for len(do) > 0 {
		n := slices.IndexFunc(do, func(w cellWrite[K]) bool { return w.key != do[0].key })
		if n < 0 {
			n = len(do)
		}
		cells := do[:n]
		do = do[n:]
		row := &t.src.rows[t.src.index[cells[0].key]]
		changes := make([]cellChange[K], n)
		for i, w := range cells {
			changes[i] = cellChange[K]{key: w.key, column: t.cols[w.col].Title, before: t.editText(row, w.col)}
		}
		if v, stack, panicked := runColumnFn(func() {
			t.src.updateLocked(cells[0].key, func(r *T) {
				c := *r
				for _, w := range cells {
					t.cols[w.col].editor().Set(&c, w.text)
				}
				*r = c
			})
		}); panicked {
			d.panics = append(d.panics, reported{v, stack})
			continue
		}
		for i, w := range cells {
			changes[i].after = t.editText(row, w.col)
			d.ended = append(d.ended, endedEdit[K]{w.key, changes[i].column})
			if changes[i].after != changes[i].before {
				wrote = append(wrote, changes[i])
			}
		}
	}
	return wrote
}

// refuseCell opens the editor of the cell of w with its text and err, as when
// the user typed it and it was refused. Under mu, in change.
func (t *DataGridViewWidget[T, K]) refuseCell(w cellWrite[K], err error) {
	if !t.beginLocked(w.key, w.col, nil) {
		return
	}
	d := t.ed()
	d.edit.draft, d.edit.err, d.edit.errDraft = w.text, err.Error(), w.text
	d.pendingCur = &curCell[K]{key: w.key, col: d.edit.title}
}

// parseCells returns the cells of a text a spreadsheet copied (cellsText): nil
// for no text. A quote that does not enclose a whole cell is one of its text.
func parseCells(text string) [][]string {
	if text == "" {
		return nil
	}
	text = strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var cells [][]string
	var row []string
	for {
		cell, n := quotedCell(text)
		if n == 0 {
			if n = strings.IndexAny(text, "\t\n"); n < 0 {
				n = len(text)
			}
			cell = text[:n]
		}
		row = append(row, cell)
		if n == len(text) {
			return append(cells, row)
		}
		if text[n] == '\n' {
			cells, row = append(cells, row), nil
		}
		text = text[n+1:]
	}
}

// quotedCell returns what the quoted cell text begins with holds and how long
// it is with its quotes, or 0 when it begins with none.
func quotedCell(text string) (cell string, n int) {
	if !strings.HasPrefix(text, `"`) {
		return "", 0
	}
	var b strings.Builder
	for i := 1; i < len(text); i++ {
		if text[i] != '"' {
			b.WriteByte(text[i])
			continue
		}
		if i++; i < len(text) && text[i] == '"' {
			b.WriteByte('"')
			continue
		}
		if i == len(text) || text[i] == '\t' || text[i] == '\n' {
			return b.String(), i
		}
		return "", 0
	}
	return "", 0
}
