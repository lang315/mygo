package widget

import (
	"slices"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

// cellChange is a cell written, with the texts its editor starts with before
// and after.
type cellChange[K comparable] struct {
	key           K
	column        string // its title
	before, after string
}

// editSteps are the steps a grid can take back and do again, the last ones
// last. Under mu.
type editSteps[K comparable] struct {
	limit      int
	undo, redo [][]cellChange[K]
}

// SetUndoLimit keeps the last n steps of what the user wrote in the cells, an
// edit, a paste or a fill each, for Ctrl+Z and the Edit menu's Undo to take back, and
// Ctrl+Y or Shift+Ctrl+Z (Shift+Cmd+Z) and Redo to do again. 0, the default,
// keeps none, and forgets those kept. What the program writes (UpdateRow,
// SetRows) is no step.
//
// A cell goes back by its CellEditor's Set, given the text its editor started
// with, without Validate, and OnCellEndEdit runs for it. One whose text is no
// longer what the step left, as another writer changed it, stays as it is, and
// so does one whose row went: so Set must read what EditText (or Text) gives.
func (t *DataGridViewWidget[T, K]) SetUndoLimit(n int) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.enableEdit()
		t.editing.record, t.editing.undo, t.editing.state.steps = nil, nil, nil
		if n > 0 {
			t.editing.record, t.editing.undo, t.editing.state.steps = t.recordStep, t.takeBack, &editSteps[K]{limit: n}
		}
		t.remade()
	})
	return t
}

// Undo takes back the last step the user wrote (SetUndoLimit), and reports
// whether it changed a cell. An edit in progress is written first.
func (t *DataGridViewWidget[T, K]) Undo() bool { return t.takeBack(false) }

// Redo does again the step Undo took back last, and reports whether it changed
// a cell.
func (t *DataGridViewWidget[T, K]) Redo() bool { return t.takeBack(true) }

// recordStep is cellEditing's record.
func (t *DataGridViewWidget[T, K]) recordStep(step []cellChange[K]) {
	s := t.ed().steps
	if len(step) == 0 {
		return
	}
	s.redo = nil
	s.undo = append(s.undo, step)
	if n := len(s.undo) - s.limit; n > 0 {
		s.undo = slices.Delete(s.undo, 0, n)
	}
}

// takeBack is cellEditing's undo: Undo, or Redo with again. Steps with nothing
// left to change are dropped on the way.
func (t *DataGridViewWidget[T, K]) takeBack(again bool) (changed bool) {
	t.change(func() {
		d := t.ed()
		if d == nil || d.steps == nil || d.readOnly || t.commitEditLocked(nil) != nil {
			return
		}
		from, to := &d.steps.undo, &d.steps.redo
		if again {
			from, to = to, from
		}
		for !changed && len(*from) > 0 {
			step := (*from)[len(*from)-1]
			*from = (*from)[:len(*from)-1]
			var do []cellWrite[K]
			for _, c := range step {
				is, want := c.after, c.before
				if again {
					is, want = want, is
				}
				ci := slices.IndexFunc(t.cols, func(cl Column[T]) bool { return cl.Title == c.column })
				i, there := t.src.index[c.key]
				if !there || ci < 0 || t.cols[ci].edit == nil || t.editText(&t.src.rows[i], ci) != is {
					continue
				}
				do = append(do, cellWrite[K]{c.key, ci, want})
			}
			if len(t.setCells(do)) == 0 {
				continue
			}
			changed = true
			*to = append(*to, step)
			d.pendingCur = &curCell[K]{do[0].key, t.cols[do[0].col].Title}
		}
	})
	t.flushEdit()
	return changed
}

// undoKeys has the keys and the Edit menu's items of f's rows take back and do
// again what the user wrote, and returns the items' names.
func undoKeys(rows ui.Element, take func(again bool) bool) []string {
	undo, redo := func() { take(false) }, func() { take(true) }
	rows.OnShortcut(ui.Cmd, ui.KeyZ, undo)
	rows.OnShortcut(ui.Cmd|ui.Shift, ui.KeyZ, redo)
	if !platform.MacKeys {
		rows.OnShortcut(ui.Ctrl, ui.KeyY, redo)
	}
	return []string{"undo", "redo"}
}
