package ui

import "github.com/egoist/mygo/style"

// What an OutlineTable needs to show a tree another store holds, as package
// widget's TreeView in columns does: the methods of the same names of its
// Table (table_rows.go) and of a List (list_skip.go), whose rows hold the
// tree's own items.

// Skip says which items cannot be chosen, as a List's Skip does.
func (o *OutlineTableElement[T, K]) Skip(fn func(item T) bool) *OutlineTableElement[T, K] {
	o.table.Rows.Skip(func(en treeEntry[T]) bool { return fn(en.item) })
	return o
}

// SetRowName gives the row of key k the name RowLabel would.
func (o *OutlineTableElement[T, K]) SetRowName(k K, name string) {
	if r := o.table.Rows.v.rows[k]; o.table.Rows.Valid() && r != nil && o.table.Rows.label != nil {
		o.table.Rows.c.e.x(r.node).label = name
		o.table.Rows.c.e.mark(r.node, dirtyAccess)
	}
}

// Place returns where the table is scrolled, as a Table's Place does.
func (o *OutlineTableElement[T, K]) Place() TablePlace[K] { return o.table.Place() }

// SetPlace scrolls the table to p, as a Table's SetPlace does.
func (o *OutlineTableElement[T, K]) SetPlace(p TablePlace[K]) { o.table.SetPlace(p) }

// HeaderCell adds to the header of each column with fn, as a Table's does.
func (o *OutlineTableElement[T, K]) HeaderCell(fn func(cell Element, col int)) *OutlineTableElement[T, K] {
	o.table.HeaderCell(fn)
	return o
}

// LeastHeights sets the least height of the rows and of the header, as a
// Table's does.
func (o *OutlineTableElement[T, K]) LeastHeights(row, head float32) { o.table.LeastHeights(row, head) }

// RowLook styles the rows, as a Table's RowLook does: s, and hover under
// the pointer; the chosen rows show in the theme's gray while the table
// has not the focus, and with focus (the accent's, as a List's, when
// empty) while it has, as a List's SelectionLook. Set it before the table
// shows.
func (o *OutlineTableElement[T, K]) RowLook(s style.Attr, hover style.Color, focus ...style.Attr) {
	o.table.RowLook(s, hover, style.Color{}, style.Color{})
	l := o.table.Rows
	l.selLook = focus
	t := &l.c.e.styles
	_, chosen := selectionStyles(style.Color{}, style.Color{})
	l.styles[2] = t.pin(t.styleID(style.Of(l.rowStyle, s), style.Of(append([]style.Attr{chosen}, focus...)...)))
}

// ColumnsToEdge has the header's ground reach the table's end edge, as a
// Table's does.
func (o *OutlineTableElement[T, K]) ColumnsToEdge() { o.table.ColumnsToEdge() }

// BeforePress runs fn before a press on a row is handled, as a List's does.
func (o *OutlineTableElement[T, K]) BeforePress(fn func()) { o.table.Rows.BeforePress(fn) }

// ReadInside has assistive technology read what is inside each row, as a
// tree grid's cells, where a tree item is read alone, named by what it
// holds. Set it before the table shows.
func (o *OutlineTableElement[T, K]) ReadInside() *OutlineTableElement[T, K] {
	o.table.Rows.readInside()
	return o
}

// ReadInside has assistive technology read what is inside each row, as a
// check box a row holds, where a tree item is read alone, named by what it
// holds. Set it before the tree shows.
func (t *TreeElement[T, K]) ReadInside() *TreeElement[T, K] {
	t.ListElement.readInside()
	return t
}

// readInside marks the rows placed as read with what is inside them.
func (l *ListElement[T, K]) readInside() {
	v := l.v
	then := v.placed
	v.placed = func(r *vrow[T, K]) {
		then(r)
		v.e.x(r.node).readsInside = true
	}
}
