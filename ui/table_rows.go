package ui

// What a table needs to show rows another store holds and changes, as
// package widget's DataGridView does: its items are places in the store,
// and its cells follow the store themselves.

// KeepRows keeps the row made for a key when the item of the key changes,
// where a Table makes it again, with the focus and whatever its cells hold:
// for cells that follow what they show by themselves, of items that only
// tell where it is. It runs placed, when set, with the item of each row made
// and its index, and again as either may have changed. Set it before the
// table shows.
func (tb *TableElement[T, K]) KeepRows(placed func(item T, i int)) *TableElement[T, K] {
	v := tb.Rows.v
	v.same = func(a, b T) bool { return true }
	if placed != nil {
		then := v.placed
		v.placed = func(r *vrow[T, K]) {
			then(r)
			placed(r.item, r.i)
		}
	}
	return tb
}

// Cursor returns the index of the row the keys move from, the one last
// chosen, and false when there is none.
func (tb *TableElement[T, K]) Cursor() (int, bool) {
	if !tb.Valid() {
		return 0, false
	}
	return tb.Rows.ch.cursor()
}

// SetColumnWidth gives the column at index col of those the table was made
// with the width w, as its TableColumn's Width did: the one a layout the
// user gave the columns (Columns) wins over, but for a Fixed column.
func (tb *TableElement[T, K]) SetColumnWidth(col int, w float32) {
	if t := tb.t; tb.Valid() && t.cols[col].Width != w {
		t.cols[col].Width = w
		t.changed()
	}
}

// RowMenu gives the rows a context menu, which fill makes for the item of a
// row as it opens, anywhere on the row. Set it before the table shows.
func (tb *TableElement[T, K]) RowMenu(fill func(m *Menu, item T)) *TableElement[T, K] {
	v := tb.Rows.v
	mount := v.mount
	v.mount = func(r *vrow[T, K]) {
		mount(r)
		Element{c: v.c, id: r.node, gen: v.e.n(r.node).gen}.ContextMenu(func(m *Menu) { fill(m, r.item) })
	}
	return tb
}

// RowChanged names the row made for key k again (RowLabel), as a change of its
// item would: for a table keeping its rows (KeepRows).
func (tb *TableElement[T, K]) RowChanged(k K) {
	l := tb.Rows
	if r := l.v.rows[k]; tb.Valid() && r != nil && l.label != nil {
		l.c.e.x(r.node).label = l.label(r.item)
		l.c.e.mark(r.node, dirtyAccess)
	}
}
