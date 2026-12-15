package ui

import "github.com/egoist/mygo/style"

// What a table needs to show rows another store holds and changes, as
// package widget's DataGridView does: its items are places in the store,
// and its cells follow the store themselves.

// KeepRows keeps the row made for a key when the item of the key changes,
// where a Table makes it again, with the focus and whatever its cells hold:
// for cells that follow what they show by themselves, of items that only
// tell where it is. It runs placed, when set, with the item of each row made
// and its index, and again as either may have changed. A row keeps the name
// RowLabel gave it until SetRowName. Set it before the table shows.
func (tb *TableElement[T, K]) KeepRows(placed func(item T, i int)) *TableElement[T, K] {
	l := tb.Rows
	v := l.v
	v.same = func(a, b T) bool { return true }
	then := v.placed
	v.placed = func(r *vrow[T, K]) {
		if label := l.label; v.e.x(r.node).label != "" {
			l.label = nil
			defer func() { l.label = label }()
		}
		then(r)
		if placed != nil {
			placed(r.item, r.i)
		}
	}
	return tb
}

// ColumnsMovable says whether the user may reorder the columns by dragging
// their headers, as at first; their edges resize them either way.
func (tb *TableElement[T, K]) ColumnsMovable(on bool) { tb.t.still = !on }

// FollowsEnd has the rows follow their end as they come (FollowEnd of
// Rows), or not, in a table that may show already: one that shows its end
// follows it from now on, and any other stays where it is until it does.
func (tb *TableElement[T, K]) FollowsEnd(on bool) {
	v := tb.Rows.v
	v.follow, v.following = on, on && v.atEnd
}

// TablePlace is where a table is scrolled, the row the keys move from and the
// one Shift chooses from.
type TablePlace[K comparable] struct {
	row       int
	off       float64
	x         float32
	following bool
	cursor    K
	at        int  // where cursor was
	ok        bool // a row is cursor's, or was (recordKeys.past)
	// What choice keeps of the pivot.
	pivot, span int
	pivotKey    K
	pivoted     bool
}

// Place returns where the table is, which may be gone, for SetPlace of the one
// made in its place.
func (tb *TableElement[T, K]) Place() TablePlace[K] {
	v, ch := tb.Rows.v, tb.Rows.ch
	p := TablePlace[K]{row: v.anchor, off: v.off, following: v.following}
	if v.side != nil {
		p.x = v.side.sx
	}
	if ch.sel != nil && (ch.ok || ch.past()) {
		p.cursor, p.at, p.ok = ch.sel.Peek(), ch.at, true
	}
	p.pivot, p.span, p.pivotKey, p.pivoted = ch.pivot, ch.span, ch.pivotKey, ch.pivoted
	return p
}

// SetPlace scrolls a table not shown yet where p is, and has the keys move,
// and Shift choose, from its rows: wherever they are now, if the rows differ.
func (tb *TableElement[T, K]) SetPlace(p TablePlace[K]) {
	v, ch := tb.Rows.v, tb.Rows.ch
	v.anchor, v.off, v.keyed, v.following = p.row, p.off, false, v.follow && p.following
	if v.side != nil {
		v.side.sx = p.x
	}
	if ch.sel != nil && p.ok {
		ch.sel.Set(p.cursor)
		ch.at, ch.atKey, ch.ok = p.at, p.cursor, true
	}
	ch.pivot, ch.span, ch.pivotKey, ch.pivoted = p.pivot, p.span, p.pivotKey, p.pivoted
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

// SetRowName gives the row made for key k the name a change of its item would
// (RowLabel), in a table keeping its rows (KeepRows).
func (tb *TableElement[T, K]) SetRowName(k K, name string) {
	l := tb.Rows
	if r := l.v.rows[k]; tb.Valid() && r != nil && l.label != nil {
		l.c.e.x(r.node).label = name
		l.c.e.mark(r.node, dirtyAccess)
	}
}

// LeastHeights makes the header head high (HeaderHeight), and rows that are
// measured (RowHeight 0) at least row, its cells padded at their sides alone;
// each is 0 for 8 units of the theme's Spacing. Set them before the table
// shows.
func (tb *TableElement[T, K]) LeastHeights(row, head float32) {
	tb.t.least = row
	if row > 0 {
		tb.t.padY = 0
	}
	if head > 0 {
		tb.HeaderHeight(head)
	}
}

// HeaderHeight makes the header h high.
func (tb *TableElement[T, K]) HeaderHeight(h float32) {
	id := tb.t.head.holder
	Element{c: tb.c, id: id, gen: tb.c.e.n(id).gen}.Style(style.Height(h))
}

// RowLines draws a line under each row, within the row's height, given or least:
// only a row as high as what it holds is higher by the line. Call it before
// RowLook.
func (tb *TableElement[T, K]) RowLines() {
	l := tb.Rows
	l.rowStyle = style.Of(l.rowStyle, style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border))
	tb.t.line = 1
}

// RowLook styles the rows with s, fills the one under the pointer with hover
// unless it is chosen, and those chosen with chosen, their text in text: each
// color left unset is the theme's, the accent's of a List for the last two.
// The rows' SelectionLook, set before it, styles those chosen while the
// table has the focus over that. Set it before the table shows.
func (tb *TableElement[T, K]) RowLook(s style.Attr, hover, chosen, text style.Color) {
	l := tb.Rows
	if !hover.IsSet() {
		hover = style.Palette.SurfaceHover
	}
	t := &l.c.e.styles
	s = style.Of(l.rowStyle, s)
	dim, focus := selectionStyles(chosen, text)
	if l.selLook != nil {
		focus = style.Of(append([]style.Attr{focus}, l.selLook...)...)
	}
	l.styles = chosenStyles{t.pin(t.styleID(s, style.Hover(style.Background(hover)))), t.pin(t.styleID(s, dim)), t.pin(t.styleID(s, focus))}
	l.v.rowStyle = l.styles[0]
	tb.t.chosenText = text
}

// RowCell gives fn the cell of each column of the rows, once cell has made what
// is in it, to style it over the table's own look or to add to it. Set it
// before the table shows.
func (tb *TableElement[T, K]) RowCell(fn func(cell Element, col int)) {
	t := tb.t
	then := t.look
	t.look = func(s *tableStrip, j int) {
		if then != nil {
			then(s, j)
		}
		id := s.cells[j]
		fn(Element{c: t.c, id: id, gen: t.e.n(id).gen}, j)
	}
}

// SectionLook styles the headers of the sections (Header) with attrs over the
// table's own look: style.Grow(1) has the background go across the row. Set it
// before the table shows.
func (tb *TableElement[T, K]) SectionLook(attrs ...style.Attr) { tb.t.sectionLook = attrs }

// ColumnsToEdge has the columns take the room rows leave after the last one for
// their scroll bar, which then lies over it: for columns parted by lines, which
// end at the table's edge. Set it before the table shows.
func (tb *TableElement[T, K]) ColumnsToEdge() { tb.t.toEdge = true }

// TabRowsFirst has Tab come from outside straight to the rows: the headers that
// sort take the focus from assistive technology alone, and what HeaderCell adds
// comes after the rows. Set it once HeaderCell is.
func (tb *TableElement[T, K]) TabRowsFirst() {
	t := tb.t
	t.e.x(t.head.holder).tabLast = true
	for j, h := range tb.heads {
		if t.cols[j].sortable() {
			h.TabStop(false)
		}
	}
}
