package widget

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
)

// EditMode says what starts the edit of a cell of a DataGridView whose
// columns have a Set.
type EditMode int

const (
	// EditOnEnterOrF2 starts it with F2, Enter or a double click on an
	// editable cell; on a read-only cell Enter and the double click activate
	// the row as they do in a grid that edits nothing. The default.
	EditOnEnterOrF2 EditMode = iota
	// EditOnF2 starts it with F2 only; Enter and the double click keep
	// activating the row (OnActivate).
	EditOnF2
	// EditProgrammatically starts it with BeginEdit only.
	EditProgrammatically
)

// editState is the edit of a cell in progress: its core, which names no type, and
// the row's key. Under mu.
type editState[K comparable] struct {
	editCore
	key K
}

// curCell is a current cell asked for by SetCurrentCell or BeginEdit, which
// the window takes next.
type curCell[K comparable] struct {
	key K
	col string
	// to is the column the block of cells goes to, "" for the cell alone,
	// chosen: the rows of a block are chosen already.
	to string
}

// cellEditing is what a grid calls of in-cell editing, nil in one that edits
// nothing: method values, made once by enableEdit. Nothing else refers to them,
// and they are called, not reached through an interface, so the code of editing
// is linked only for the table shapes (T, K) of programs that call EditColumn
// or another method of editing.
type cellEditing[T any, K comparable] struct {
	// frame gives f, before its rows are made, what its cells and keys do.
	frame func(f *gridFrame[T, K])
	// take has f show the changes of the edit: under mu, after the lines moved,
	// it returns what is left to do without mu.
	take func(f *gridFrame[T, K]) func()
	// cell makes what the cell of ln in column ci shows, show what it shows
	// while it is not edited.
	cell func(f *gridFrame[T, K], ln *gridLine[T, K], ci int, show func())
	// prune ends the edit of a row that went. Under mu.
	prune func()
	// record keeps the cells the user wrote as a step, and undo has the keys of
	// rows take the last back or do it again, and names the Edit menu's commands
	// that do: nil without SetUndoLimit. record is under mu.
	record func(step []cellChange[K])
	undo   func(rows ui.Element) (commands []string)
	state  *tableEditing[T, K]
}

// enableEdit turns in-cell editing on: EditColumn and the other editing methods
// call it. Under mu.
func (t *DataGridViewWidget[T, K]) enableEdit() {
	if t.editing != nil {
		return
	}
	d := &tableEditing[T, K]{}
	t.editing = &cellEditing[T, K]{state: d, frame: t.editFrame, take: t.takeEdit, cell: t.editCell,
		prune: func() {
			if e := d.edit; e != nil {
				if _, ok := t.src.index[e.key]; !ok { // the row of the edit went
					t.closeEdit()
				}
			}
		}}
}

// tableEditing is the state of in-cell editing of a table. Under mu.
type tableEditing[T any, K comparable] struct {
	edit       *editState[K] // the edit in progress
	editable   bool          // a column is editable
	readOnly   bool
	editMode   EditMode
	onEndEdit  func(K, string)
	pendingCur *curCell[K] // a current cell asked for, for the window to take
	curKey     K           // the current cell the window shows
	curCol     string
	curOK      bool
	curLine    int            // its line
	refocus    bool           // an edit ended while its editor had the focus: the table takes it
	ended      []endedEdit[K] // edits written, for OnCellEndEdit, delivered by flushEdit
	panics     []reported     // panics of column functions, for OnPanic
	steps      *editSteps[K]  // SetUndoLimit's, nil for none
}

// ed returns the table's editing state, nil until editing is turned on.
func (t *DataGridViewWidget[T, K]) ed() *tableEditing[T, K] {
	if t.editing == nil {
		return nil
	}
	return t.editing.state
}

// EditColumn makes the cells of the column titled title editable in place, as
// the CellEditor says: F2, Enter or a double click on a cell of the current row
// edit it (SetEditMode changes that), Enter writes, Escape cancels. A column
// not given to EditColumn is read-only. It panics for a title no column has,
// or an editor without a Set.
//
// Calling it is also what links the code of editing into the program, for this
// table's types only: a table that never calls it pays nothing for editing.
//
//	grid := widget.DataGridView(key, cols...).
//		EditColumn("Name", widget.CellEditor[Account]{Set: func(a *Account, s string) { a.Name = s }})
func (t *DataGridViewWidget[T, K]) EditColumn(title string, e CellEditor[T]) *DataGridViewWidget[T, K] {
	if e.Set == nil {
		panic("widget: EditColumn needs a Set")
	}
	t.change(func() {
		found := false
		for i := range t.cols {
			if t.cols[i].Title == title {
				t.cols[i].edit, found = &e, true
			}
		}
		if !found {
			panic("widget: EditColumn: no column is titled " + strconv.Quote(title))
		}
		t.enableEdit()
		t.ed().editable = true
		t.remade()
	})
	return t
}

// SetReadOnly makes every cell of the grid read-only, as WinForms'
// DataGridView.ReadOnly does: no cell edits, whatever its column's Set.
func (t *DataGridViewWidget[T, K]) SetReadOnly(on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.enableEdit()
		t.ed().readOnly = on
		if t.cells != nil && t.cells.fill != nil {
			t.remade() // with its handle, or without
		}
		if on {
			t.closeEdit()
		}
	})
	return t
}

// ReadOnly reports whether the grid is read-only (SetReadOnly).
func (t *DataGridViewWidget[T, K]) ReadOnly() bool {
	mu.Lock()
	defer mu.Unlock()
	d := t.ed()
	return d != nil && d.readOnly
}

// SetEditMode sets what starts the edit of a cell: EditOnEnterOrF2 by default.
// The cells of the columns given to EditColumn are the editable ones.
func (t *DataGridViewWidget[T, K]) SetEditMode(m EditMode) *DataGridViewWidget[T, K] {
	t.change(func() { t.enableEdit(); t.ed().editMode = m })
	return t
}

// CurrentCell returns the key of the row and the title of the column of the
// current cell, as of the last frame: the one the keys act on. A grid with no
// editable column (EditColumn) keeps none.
func (t *DataGridViewWidget[T, K]) CurrentCell() (k K, column string, ok bool) {
	mu.Lock()
	defer mu.Unlock()
	if d := t.ed(); d != nil && d.editable {
		return d.curKey, d.curCol, d.curOK
	}
	return k, "", false
}

// SetCurrentCell makes the cell of the row of key k and the column titled
// column the current one, chooses its row, and scrolls it into view at the
// next frame. It reports false for a row that is not there or a column that is
// hidden or unknown, and for a grid with no editable column (EditColumn),
// which keeps no current cell.
func (t *DataGridViewWidget[T, K]) SetCurrentCell(k K, column string) bool {
	ok := false
	t.change(func() {
		d := t.ed()
		if d == nil || !d.editable {
			return
		}
		if _, _, found := t.cellOf(k, column); found {
			d.pendingCur, ok = &curCell[K]{key: k, col: column}, true
		}
	})
	return ok
}

// BeginEdit starts editing the cell of the row of key k and the column titled
// column, which becomes the current cell; the editor shows at the next frame.
// An edit already open is written first (EndEdit); if that is refused the new
// one does not open and BeginEdit reports false, the refused edit keeping its
// draft and the focus. It also reports false for a cell that is read-only,
// hidden, or not there, and for a grid with no editable column (EditColumn).
func (t *DataGridViewWidget[T, K]) BeginEdit(k K, column string) bool {
	ok := false
	t.change(func() {
		d := t.ed()
		if d == nil || !d.editable {
			return
		}
		if _, ci, found := t.cellOf(k, column); !found {
			return
		} else if ok = t.beginLocked(k, ci, nil); ok {
			d.pendingCur = &curCell[K]{key: k, col: column}
		}
	})
	t.flushEdit()
	return ok
}

// CancelEdit ends the edit in progress and discards the draft.
func (t *DataGridViewWidget[T, K]) CancelEdit() { t.cancelEdit(nil) }

// cancelEdit ends the edit only, or the one in progress when only is nil: a
// cancel posted by the editor must not end an edit begun after it.
func (t *DataGridViewWidget[T, K]) cancelEdit(only *editState[K]) {
	t.change(func() {
		if d := t.ed(); d != nil && (only == nil || d.edit == only) {
			t.closeEdit()
		}
	})
}

// IsEditing reports whether a cell is being edited.
func (t *DataGridViewWidget[T, K]) IsEditing() bool {
	mu.Lock()
	defer mu.Unlock()
	d := t.ed()
	return d != nil && d.edit != nil
}

// EditingCell returns the row's key and the column's title of the cell being
// edited.
func (t *DataGridViewWidget[T, K]) EditingCell() (k K, column string, ok bool) {
	mu.Lock()
	defer mu.Unlock()
	if d := t.ed(); d != nil && d.edit != nil {
		return d.edit.key, t.cols[d.edit.col].Title, true
	}
	return k, "", false
}

// OnCellEndEdit runs fn, on the event goroutine with no lock held, with the
// row's key and the column's title of each edit that was written.
func (t *DataGridViewWidget[T, K]) OnCellEndEdit(fn func(k K, column string)) *DataGridViewWidget[T, K] {
	t.change(func() { t.enableEdit(); t.ed().onEndEdit = fn })
	return t
}

// editDraft returns the draft of the edit in progress, for tests.
func (t *DataGridViewWidget[T, K]) editDraft() string {
	mu.Lock()
	defer mu.Unlock()
	if d := t.ed(); d == nil || d.edit == nil {
		return ""
	} else {
		return d.edit.draft
	}
}

// cellOf finds the row of key k in the source and the visible column titled
// column, as indexes into src.rows and cols. Under mu.
func (t *DataGridViewWidget[T, K]) cellOf(k K, column string) (row, col int, ok bool) {
	row, ok = t.src.index[k]
	if !ok {
		return 0, 0, false
	}
	for _, ci := range t.visCols {
		if t.cols[ci].Title == column {
			return row, ci, true
		}
	}
	return 0, 0, false
}

// canEdit reports whether the cell of row r in column ci may be edited: the
// grid is not read-only, the column has a Set, and CanEdit allows it. Under mu.
func (t *DataGridViewWidget[T, K]) canEdit(r *T, ci int) bool {
	cl := &t.cols[ci]
	if t.ed().readOnly || cl.edit == nil || cl.editor().Set == nil || t.icons != nil { // a ListView never edits
		return false
	}
	if cl.editor().CanEdit == nil {
		return true
	}
	allowed := false
	if v, stack, panicked := runColumnFn(func() { allowed = cl.editor().CanEdit(r) }); panicked {
		Post(func() { report(v, stack) })
		return false
	}
	return allowed
}

// editText returns the text the editor of the cell starts with. Under mu.
func (t *DataGridViewWidget[T, K]) editText(r *T, ci int) string {
	cl := &t.cols[ci]
	text := ""
	if v, stack, panicked := runColumnFn(func() {
		if cl.edit != nil && cl.editor().EditText != nil {
			text = cl.editor().EditText(r)
		} else {
			text = cl.Text(r)
		}
	}); panicked {
		Post(func() { report(v, stack) })
	}
	return text
}

// beginLocked starts the edit of the cell of key k in column ci, writing the one
// open before it: with the caret where at, in the window, is in its text, or all
// of it selected for a nil at. It reports false when the open edit was refused
// (it stays, to be fixed) or the cell does not edit. Under mu, in change.
func (t *DataGridViewWidget[T, K]) beginLocked(k K, ci int, at *ui.Point) bool {
	d := t.ed()
	i, found := t.src.index[k]
	if !found {
		return false
	}
	if old := d.edit; old != nil {
		if old.key == k && old.col == ci { // already editing this cell
			return true
		}
		focused := old.focused
		if err := t.commitEditLocked(nil); err != nil {
			// Refused: it stays open, with its error, and takes the focus back
			// if the editor held it, not from elsewhere.
			old.fresh = focused
			return false
		}
	}
	// Asked once the open edit is written: CanEdit may read what it wrote.
	if !t.canEdit(&t.src.rows[i], ci) {
		return false
	}
	text := t.editText(&t.src.rows[i], ci)
	e := &editState[K]{key: k, col: ci, title: t.cols[ci].Title, orig: text, draft: text,
		fresh: true, selectAll: at == nil}
	if at != nil {
		e.at.has, e.at.x, e.at.y = true, at.X, at.Y
	}
	e.end = func() {
		t.change(func() { _ = t.commitEditLocked(e) })
		t.deliverEdits(func(fn func()) { fn() })
	}
	e.cancel = func() { t.cancelEdit(e) }
	e.tab = func(dir int) { t.tabFrom(e, dir) }
	e.canTab = func(dir int) bool {
		mu.Lock()
		defer mu.Unlock()
		_, _, ok := t.nextEditable(e, dir)
		return ok
	}
	d.edit, d.refocus = e, false // the new editor takes the focus, not the table
	return true
}

// maxTabScan bounds how many rows Tab looks through for a cell that may edit.
//
// shortcut: a table whose next 10000 rows all refuse CanEdit does not tab past
// them; lift the bound when someone has such a table.
const maxTabScan = 10000

// lineOnScreen returns the line the window shows the row of key k at, which is
// not the view's when rows changed since: -1 if it is not there. Under mu.
func (t *DataGridViewWidget[T, K]) lineOnScreen(k K) int {
	f := t.frame
	if f == nil {
		return -1
	}
	if r := f.rowAt(t.ed().curLine); r != nil && t.key(r) == k { // the usual case: the edit is on the current row
		return t.ed().curLine
	}
	return slices.IndexFunc(f.order, func(i int) bool { return i >= 0 && t.key(&f.rows[i]) == k })
}

// nextEditable finds the cell Tab (dir 1) or Shift+Tab (dir -1) goes to from
// the edit e: the next editable cell of its row, then the first of the next row
// in the order on the screen, before any commit re-sorts it. The editor takes
// Tab only when there is such a cell, so that a Tab with nowhere to go moves the
// focus on. Under mu.
func (t *DataGridViewWidget[T, K]) nextEditable(e *editState[K], dir int) (k K, ci int, ok bool) {
	at := slices.Index(t.visCols, e.col)
	row, there := t.src.index[e.key]
	if at < 0 || !there {
		return k, 0, false
	}
	for j := at + dir; j >= 0 && j < len(t.visCols); j += dir {
		if t.canEdit(&t.src.rows[row], t.visCols[j]) {
			return e.key, t.visCols[j], true
		}
	}
	line := t.lineOnScreen(e.key)
	if line < 0 {
		return k, 0, false
	}
	for n, p := 0, line+dir; n < maxTabScan && p >= 0 && p < len(t.frame.order); n, p = n+1, p+dir {
		r := t.frame.rowAt(p)
		if r == nil {
			continue // a group's header
		}
		for j := range t.visCols {
			if dir < 0 {
				j = len(t.visCols) - 1 - j
			}
			if t.canEdit(r, t.visCols[j]) {
				return t.key(r), t.visCols[j], true
			}
		}
	}
	return k, 0, false
}

// tabFrom is Tab (dir 1) or Shift+Tab (dir -1) in the editor of e: the draft is
// written and the next editable cell edits, all under one hold of the lock. The
// cell is chosen before the write, which may re-sort the rows. A refusal keeps
// the edit where it is. When the write leaves no cell to edit (a search now
// hides the row, CanEdit changed), the edit ends and the table has the focus.
func (t *DataGridViewWidget[T, K]) tabFrom(e *editState[K], dir int) {
	t.change(func() {
		d := t.ed()
		if d.edit != e { // an edit that already ended
			return
		}
		k, ci, ok := t.nextEditable(e, dir)
		if err := t.commitEditLocked(e); err != nil || !ok {
			return
		}
		if t.beginLocked(k, ci, nil) {
			d.pendingCur = &curCell[K]{key: k, col: t.cols[ci].Title}
		}
	})
	t.flushEdit()
}

// closeEdit ends the edit without writing it. Under mu.
func (t *DataGridViewWidget[T, K]) closeEdit() {
	if e := t.ed().edit; e != nil {
		t.ed().refocus = t.ed().refocus || e.focused // the table takes the focus the editor held
		t.ed().edit = nil
	}
}

// editFrame gives f, being made, the current cell, and what starts an edit.
func (t *DataGridViewWidget[T, K]) editFrame(f *gridFrame[T, K]) {
	f.column = ui.NewSignal("")
	mu.Lock()
	editable := t.ed().editable
	f.column.Set(t.ed().curCol)
	mu.Unlock()
	if !editable {
		return
	}
	f.tb.CurrentCell(f.column, func(item, col int, by ui.CellPress) bool { return t.startEdit(f, item, col, by) }, f.noteCurrent)
}

// startEdit edits the cell of f's line item in column col of ui's, as the user
// asks with by, and reports whether it is one that edits so.
func (t *DataGridViewWidget[T, K]) startEdit(f *gridFrame[T, K], item, col int, by ui.CellPress) (edits bool) {
	t.change(func() {
		d := t.ed()
		if d.readOnly || d.editMode == EditProgrammatically || d.editMode == EditOnF2 && by.Key != ui.KeyF2 {
			return
		}
		ci, r := f.columnAt(col), &f.rows[item]
		if edits = ci >= 0 && t.canEdit(r, ci); !edits {
			return
		}
		var at *ui.Point
		if by.Key == 0 {
			at = &by.Point
		}
		t.beginLocked(t.key(r), ci, at)
	})
	t.flushEdit() // the end of the edit it wrote, and the panics of CanEdit, Validate and Set
	return edits
}

// columnAt returns the column, an index into t.cols, that ui shows at col of
// the grid's, -1 for the check boxes' and the index column. Under mu.
func (f *gridFrame[T, K]) columnAt(col int) int {
	if f.t.checks {
		col--
	}
	if f.t.numbered {
		col--
	}
	if col < 0 || col >= len(f.vis) {
		return -1
	}
	return f.vis[col]
}

// noteCurrent keeps the current cell for CurrentCell and Tab. On the window's
// thread.
func (f *gridFrame[T, K]) noteCurrent() {
	line, ok := f.tb.Cursor()
	col := f.column.Peek()
	mu.Lock()
	defer mu.Unlock()
	t, d := f.t, f.t.ed()
	r := f.rowAt(line)
	if !ok || r == nil {
		d.curOK = false
		return
	}
	if !slices.ContainsFunc(t.columns, func(c ui.TableColumn) bool { return c.Title == col }) && len(t.visCols) > 0 {
		col = t.cols[t.visCols[0]].Title
	}
	d.curKey, d.curCol, d.curLine, d.curOK = t.key(r), col, line, true
}

// takeEdit is cellEditing's take. The edit of a column or a row that no longer
// shows (a hidden column, a search that filters the row out) is cancelled: its
// editor is gone, and a later commit would write a draft nobody sees.
func (t *DataGridViewWidget[T, K]) takeEdit(f *gridFrame[T, K]) func() {
	d := t.ed()
	if e := d.edit; e != nil && (!slices.Contains(t.visCols, e.col) || t.positionOf(e.key) < 0) {
		t.closeEdit()
	}
	if f.tb == nil || windows[f.c].measuring {
		return nil
	}
	e, refocus, cur, line := d.edit, d.refocus, d.pendingCur, -1
	d.refocus, d.pendingCur = false, nil
	if cur != nil {
		if line = t.lineOf(cur.key); line >= 0 && cur.to == "" {
			t.setSelected([]K{cur.key})
		}
	}
	cells := t.cells
	refusal, focus := "", e != nil && e.fresh && e.in != nil // it was refused: its editor takes the focus back
	if focus {
		refusal, e.fresh = e.err, false
	}
	return func() {
		// It may run after a key the user pressed since, which started or
		// ended an edit, or after the rows moved again.
		var now *editState[K]
		locked(func() { // the program's column functions may panic
			now = d.edit
			if line >= 0 {
				if line = t.lineOf(cur.key); line >= 0 {
					if r := f.rowAt(line); r == nil || t.key(r) != cur.key {
						line = -1 // a change the window did not take yet
					}
				}
			}
		})
		if refocus && now == nil {
			f.tb.Rows.Focus(ui.FocusOptions{PreventScroll: true})
		}
		if line >= 0 {
			if cells != nil {
				cells.shown.Set(ui.ColumnRange{Cursor: cur.col, Anchor: cmp.Or(cur.to, cur.col)})
			}
			f.column.Set(cur.col)
			f.tb.MoveCursor(line)
		}
		for k, ln := range f.lines {
			if ln.edit != nil {
				ln.edit.Set(now.of(k))
			}
		}
		if focus && now == e {
			e.in.Focus()
			f.c.Announce(refusal)
		}
		f.noteCurrent()
	}
}

// of returns the edit for the row of key k, nil when it is of another's.
func (e *editState[K]) of(k lineKey[K]) *editCore {
	if e == nil || k.head != 0 || e.key != k.k {
		return nil
	}
	return &e.editCore
}

// editCell is cellEditing's cell: the editor, while the cell is edited.
func (t *DataGridViewWidget[T, K]) editCell(f *gridFrame[T, K], ln *gridLine[T, K], ci int, show func()) {
	if ln.edit == nil {
		mu.Lock()
		e := t.ed().edit
		mu.Unlock()
		ln.edit = ui.NewSignal(e.of(ln.key))
	}
	ui.DynamicOn(func() *editCore {
		if e := ln.edit.Get(); e != nil && e.col == ci {
			return e
		}
		return nil
	}, func(e *editCore) {
		if e != nil {
			e.build(f.c, &t.core)
			return
		}
		show()
	})
}

// endedEdit is an edit that was written, for OnCellEndEdit.
type endedEdit[K comparable] struct {
	key    K
	column string
}

// EndEdit commits the edit in progress now, with the draft the table holds: it
// asks the column's Validate, and when that allows it writes the draft with
// the column's Set, in the row as it is. It returns the refusal's error, which
// the editor then shows (the edit stays open with its draft); nil when it
// wrote, when the draft is the text the editor started with (nothing is
// written, nothing reported), or when nothing was being edited. A Save
// button's handler calls it before it saves.
//
// A panic in Validate or Set is recovered and reported with OnPanic, and the
// edit is cancelled; EndEdit returns nil then. Do not call it from a column
// function: those run under the package's lock.
func (t *DataGridViewWidget[T, K]) EndEdit() error { return t.endEdit(nil) }

// endEdit is EndEdit for the edit only, or for the one in progress when only is
// nil: a commit posted by the editor must not end an edit begun after it.
func (t *DataGridViewWidget[T, K]) endEdit(only *editState[K]) (err error) {
	t.change(func() { err = t.commitEditLocked(only) })
	t.flushEdit()
	return err
}

// commitEditLocked writes the draft of the edit, or refuses it. Under mu, in
// change. The row is changed through updateLocked on a copy, assigned back only
// when Set returns: a Set that panics after writing a field leaves the row, its
// generation and the views as they were.
func (t *DataGridViewWidget[T, K]) commitEditLocked(only *editState[K]) error {
	d := t.ed()
	if d == nil {
		return nil
	}
	e := d.edit
	if e == nil || only != nil && e != only {
		return nil
	}
	i, rowThere := t.src.index[e.key]
	ed := t.cols[e.col].editor()
	var validate func(string) error
	if rowThere && ed.Validate != nil {
		r := &t.src.rows[i]
		validate = func(draft string) error { return ed.Validate(r, draft) }
	}
	record, before := t.editing.record, ""
	out := commitCore(&e.editCore, rowThere, validate, func(draft string) {
		if record != nil {
			before = t.editText(&t.src.rows[i], e.col)
		}
		t.src.updateLocked(e.key, func(row *T) {
			n := *row
			ed.Set(&n, draft)
			*row = n
		})
	})
	switch out.kind {
	case committedRefused:
		return out.err
	case committedWrote:
		d.ended = append(d.ended, endedEdit[K]{e.key, e.title})
		if record != nil {
			if after := t.editText(&t.src.rows[i], e.col); after != before {
				record([]cellChange[K]{{e.key, e.title, before, after}})
			}
		}
	case committedPanicked:
		d.panics = append(d.panics, out.panic)
	}
	t.closeEdit()
	return nil
}

// flushEdit delivers what commits collected under the lock: the edits written
// to OnCellEndEdit, the panics to OnPanic, both on the event goroutine.
func (t *DataGridViewWidget[T, K]) flushEdit() { t.deliverEdits(Post) }

// deliverEdits is flushEdit with OnCellEndEdit run by run. What the editor
// posts runs it there and then: a click that ended the edit by choosing another
// row posted OnSelectionChanged already, which comes after it.
func (t *DataGridViewWidget[T, K]) deliverEdits(run func(func())) {
	mu.Lock()
	d := t.ed()
	if d == nil {
		mu.Unlock()
		return
	}
	ended, panics, fn := d.ended, d.panics, d.onEndEdit
	d.ended, d.panics = nil, nil
	mu.Unlock()
	postReports(panics)
	if fn == nil {
		return
	}
	for _, e := range ended {
		run(func() { fn(e.key, e.column) })
	}
}
