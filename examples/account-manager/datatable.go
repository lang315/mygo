package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dataColumn is a column of a dataTable: a TableColumn, and how to get its
// cells from an account.
type dataColumn struct {
	ui.TableColumn
	// Text is the cell's text. The search and the copies read it too.
	Text func(x *account) string
	// Compare sorts by the column when set.
	Compare func(a, b *account) int
	// Cell builds the cell, when it is more than Text(x) in one line. Its
	// bindings call row for the account as it is now.
	Cell func(row func() *account)
}

// dataTable is what the app keeps of one tab's table: the order of its rows
// (a ui.TableView), the rows checked and chosen, the sort and the search. 1.0's
// ui has the table (ui.Table) and the view, not this state, which the
// pre-1.0 ui.DataTable kept. The rows stay the app's slice, which Rows
// returns; tell the table of rows that changed (Changed, Reset, Touch).
// Use it on the main thread.
type dataTable struct {
	// Rows returns the app's slice of accounts, and IndexOf the index in it
	// of the account whose ID is id.
	Rows    func() []account
	IndexOf func(id int) (int, bool)
	// Key is a row's identity: the checked and chosen rows are kept by it
	// across a sort, a search and changes of the rows.
	Key func(x *account) int
	// Columns are the table's columns, as many as at the first sync.
	Columns []dataColumn
	// Filter keeps the rows it returns true for, apart from the search; it
	// is read as the rows are filtered, which SetFilterKey asks for.
	Filter func(x *account) bool
	// RowMenu fills the rows' context menu for the rows chosen, in the
	// order shown.
	RowMenu func(m *ui.Menu, rows []*account)
	// Copy returns the text of the rows chosen, for Cmd+C.
	Copy func(rows []*account) string

	// Checked are the rows checked, Chosen the rows highlighted.
	Checked, Chosen *ui.Set[int]

	sort    *ui.Signal[ui.SortOrder]
	tick    *ui.Signal[int] // changes whenever the rows shown may have
	view    *ui.TableView[account]
	rows    []account
	shown   []int // the rows shown, as indexes into rows
	ids     []int // and as their IDs, which the table's rows are
	shownAt uint64
	have    bool
	filter  any

	// titles are the columns the search offers; applied is the search the
	// rows are filtered by, and match keeps the rows it finds, nil for none.
	titles  []string
	applied dataSearch
	match   func(x *account) bool
	keep    func(x *account) bool
}

// newDataTable returns a table of columns, its rows' identity key.
func newDataTable(key func(x *account) int, cols []dataColumn) *dataTable {
	t := &dataTable{
		Key: key, Columns: cols,
		Checked: ui.NewSet[int](), Chosen: ui.NewSet[int](),
		sort: ui.NewSignal(ui.SortOrder{}), tick: ui.NewSignal(0),
	}
	t.keep = func(x *account) bool {
		return (t.Filter == nil || t.Filter(x)) && (t.match == nil || t.match(x))
	}
	for _, c := range cols {
		t.titles = append(t.titles, c.Title)
	}
	return t
}

// start makes the view, once, from the columns.
func (t *dataTable) start() {
	if t.view != nil {
		return
	}
	compare := map[string]func(a, b *account) int{}
	for i := range t.Columns {
		col := &t.Columns[i]
		if col.Compare != nil {
			compare[col.Title] = col.Compare
		}
	}
	t.view = ui.NewTableView(compare)
}

// bump has what shows the rows read them again.
func (t *dataTable) bump() { t.tick.Set(t.tick.Peek() + 1) }

// sync brings the view up to date with the rows, the sort, the filter and
// the search. It costs nothing when none changed.
func (t *dataTable) sync() {
	t.start()
	t.rows = t.Rows()
	t.view.SetFilterKey(dataFilterKey{t.filter, t.applied}, t.keep)
	t.view.Sync(t.rows, t.sort.Peek())
	if v := t.view.Version(); !t.have || v != t.shownAt {
		t.shown, t.shownAt, t.have = t.view.AppendRows(t.shown[:0], 0, t.view.Len()), v, true
		t.ids = make([]int, len(t.shown))
		for i, row := range t.shown {
			t.ids[i] = t.Key(&t.rows[row])
		}
	}
}

// Sort returns the order shown.
func (t *dataTable) Sort() ui.SortOrder { return t.sort.Peek() }

// SetSort shows the rows in order o.
func (t *dataTable) SetSort(o ui.SortOrder) { t.sort.Set(o) }

// SetFilterKey says the rows Filter keeps changed: they are filtered again
// when key differs from the last one given.
func (t *dataTable) SetFilterKey(key any) {
	if t.filter != key {
		t.filter = key
		t.bump()
	}
}

// Len returns how many rows are shown.
func (t *dataTable) Len() int {
	t.sync()
	return len(t.shown)
}

// At returns the i-th row shown, a pointer into the app's slice.
func (t *dataTable) At(i int) *account {
	t.sync()
	return &t.rows[t.shown[i]]
}

// Version changes whenever the rows shown, or their order, change.
func (t *dataTable) Version() uint64 {
	t.sync()
	return t.view.Version()
}

// Changed says that the app changed the rows of its slice at these indexes,
// so the table places them again.
func (t *dataTable) Changed(rows ...int) {
	t.mark(rows...)
	t.bump()
}

// Reset says that the app removed or reordered rows: the table places them
// all again. It keeps Checked and Chosen: the app removes the keys of the rows
// it removed from them.
func (t *dataTable) Reset() {
	t.start()
	t.view.Reset()
	t.bump()
}

// mark is Changed without telling what shows the rows: a batch of changes
// calls it, then Touch once.
func (t *dataTable) mark(rows ...int) {
	t.start()
	t.view.Changed(rows...)
}

// Touch says the app appended rows, which the table places.
func (t *dataTable) Touch() { t.bump() }

// dataSearch is a search applied: a column's title, and the trimmed
// keyword; both empty for none.
type dataSearch struct{ column, keyword string }

// dataFilterKey is what decides the rows shown, to tell when they change.
type dataFilterKey struct {
	user   any
	search dataSearch
}

// Search returns the search applied: the title of the column and the
// keyword, both empty when none is.
func (t *dataTable) Search() (column, keyword string) {
	return t.applied.column, t.applied.keyword
}

// SetSearch searches column, by its Title, for keyword. An empty keyword
// shows all rows. It panics for a column that does not exist.
func (t *dataTable) SetSearch(column, keyword string) {
	if !slices.Contains(t.titles, column) {
		panic(fmt.Sprintf("account-manager: no searchable column %q", column))
	}
	applied := dataSearch{column, strings.TrimSpace(keyword)}
	if applied.keyword == "" {
		applied.column = ""
	}
	if applied == t.applied {
		return
	}
	t.applied, t.match = applied, nil
	if applied.column != "" {
		col := &t.Columns[slices.Index(t.titles, applied.column)]
		t.match = dataMatcher(col.Text, applied.keyword)
	}
	t.bump()
}

// dataMatcher returns what keeps the rows whose text matches keyword: a
// keyword with | lists the values to match exactly, as the pilot app's UID1|UID2
// search; another matches the texts containing it, case aside. It returns
// nil for a keyword that keeps all rows, as one listing nothing.
func dataMatcher(text func(x *account) string, keyword string) func(x *account) bool {
	if strings.Contains(keyword, "|") {
		set := map[string]bool{}
		for v := range strings.SplitSeq(keyword, "|") {
			if v = strings.TrimSpace(v); v != "" {
				set[v] = true
			}
		}
		if len(set) == 0 {
			return nil
		}
		return func(x *account) bool { return set[text(x)] }
	}
	kw := []byte(strings.ToLower(keyword))
	// The filter runs on one goroutine, so one buffer holds each text lowered
	// in turn.
	var buf []byte
	return func(x *account) bool {
		buf = appendLower(buf[:0], text(x))
		return bytes.Contains(buf, kw)
	}
}

// appendLower appends s as strings.ToLower lowers it, without allocating for
// a buffer large enough.
func appendLower(buf []byte, s string) []byte {
	for i := 0; i < len(s); {
		if c := s[i]; c < utf8.RuneSelf {
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			buf = append(buf, c)
			i++
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		buf = utf8.AppendRune(buf, unicode.ToLower(r))
		i += n
	}
	return buf
}

// chosenRows returns the rows chosen that are shown, in the order shown.
func (t *dataTable) chosenRows() []*account {
	t.sync()
	n := t.Chosen.PeekLen()
	var out []*account
	for _, row := range t.shown {
		if len(out) == n {
			break
		}
		if x := &t.rows[row]; t.Chosen.PeekHas(t.Key(x)) {
			out = append(out, x)
		}
	}
	return out
}

// tableColumns are the columns of the ui.Table: one for the check boxes, then
// those of t, sortable when they have a Compare.
func (t *dataTable) tableColumns() []ui.TableColumn {
	cols := []ui.TableColumn{{ID: checkColumn, Width: 40, Align: s.Center, Fixed: true}}
	for i := range t.Columns {
		col := t.Columns[i].TableColumn
		col.Sortable = t.Columns[i].Compare != nil
		cols = append(cols, col)
	}
	return cols
}

// checkColumn is the ID of the column of check boxes, one no column of the app has.
const checkColumn = "account-manager.check"

// blank stands for an account that left while its row was shown.
var blank account

// row returns what a binding calls to read the account id, as it is now.
func (t *dataTable) row(id int) func() *account {
	return func() *account {
		t.tick.Get()
		if i, ok := t.IndexOf(id); ok {
			return &t.Rows()[i]
		}
		return &blank
	}
}

// build makes the table in the window, as ui.DataTable did. Make it as the
// view runs: it follows the rows by itself.
func (t *dataTable) build() ui.Element {
	t.start()
	items := func() []int {
		t.tick.Get()
		t.sort.Get()
		t.sync()
		return t.ids
	}
	tb := ui.Table(items, func(id int) int { return id }, t.tableColumns(), func(id, col int) {
		if col == 0 {
			t.checkCell(id)
			return
		}
		c, get := &t.Columns[col-1], t.row(id)
		if c.Cell != nil {
			c.Cell(get)
			return
		}
		ui.Text(func() string { return c.Text(get()) }).Style(s.SingleLine(true))
	})
	// Sorted or searched again, the top row would take the view wherever it
	// went: the rows keep their places, the offset the user scrolled to.
	tb.Style(s.Grow(1)).KeepOffset(true)
	// Space checks the rows chosen, or unchecks them when all are.
	tb.Rows.OnShortcut(0, ui.KeySpace, t.toggleChosen)
	if t.Copy != nil {
		tb.Rows.OnShortcut(ui.Cmd, ui.KeyC, func() { ui.Current().Clipboard().SetText(t.Copy(t.chosenRows())) })
	}
	tb.Sort(t.sort).SelectMany(t.Chosen).RowLabel(func(id int) string { return t.Columns[0].Text(t.row(id)()) })
	tb.HeaderCell(func(cell ui.Element, col int) {
		if col == 0 {
			t.checkAllCell(cell)
		}
	})
	tb.CellMenu(func(m *ui.Menu, id, col int) {
		if t.RowMenu != nil {
			t.RowMenu(m, t.chosenRows())
		}
	})
	return tb.Element
}

// checkCell makes the check box of a row, named after the row's text.
func (t *dataTable) checkCell(k int) {
	label := "Check " + t.Columns[0].Text(t.row(k)())
	on := ui.NewSignal(t.Checked.PeekHas(k))
	ui.Watch(func() bool { return t.Checked.Has(k) }, func(v, _ bool) { on.Set(v) })
	ui.Checkbox(on, "").Label(label).TabStop(false).OnChange(func() { t.Checked.Set(k, on.Peek()) })
}

// checkAllCell puts the check box that checks the rows shown in the header's
// first cell.
func (t *dataTable) checkAllCell(cell ui.Element) {
	all := ui.NewMemo(func() ui.CheckState {
		t.tick.Get()
		n := t.Checked.Len()
		t.sync()
		if n == 0 || len(t.ids) == 0 {
			return ui.CheckOff
		}
		have := 0
		for _, k := range t.ids {
			if t.Checked.PeekHas(k) {
				have++
			}
		}
		switch have {
		case 0:
			return ui.CheckOff
		case len(t.ids):
			return ui.CheckOn
		}
		return ui.CheckMixed
	})
	state := ui.NewSignal(ui.CheckOff)
	ui.Watch(all.Get, func(v, _ ui.CheckState) { state.Set(v) })
	cell.Children(func() {
		ui.CheckboxState(state, "").Label("Check all").TabStop(false).OnChange(func() {
			t.checkShown(all.Peek() != ui.CheckOn)
		})
	})
}

// checkShown checks the rows shown, or unchecks them.
func (t *dataTable) checkShown(on bool) {
	keys := t.Checked.PeekKeys()
	if on {
		t.Checked.Replace(append(slices.Clone(keys), t.ids...)...)
		return
	}
	shown := make(map[int]bool, len(t.ids))
	for _, k := range t.ids {
		shown[k] = true
	}
	t.Checked.Replace(slices.DeleteFunc(slices.Clone(keys), func(k int) bool { return shown[k] })...)
}

// toggleChosen checks the rows chosen, or unchecks them when all are checked.
func (t *dataTable) toggleChosen() {
	keys := t.Chosen.PeekKeys()
	on := slices.ContainsFunc(keys, func(k int) bool { return !t.Checked.PeekHas(k) })
	for _, k := range keys {
		t.Checked.Set(k, on)
	}
}
