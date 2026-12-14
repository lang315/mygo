package ui

import (
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

var tableOverStyle = &lazyStyle{make: func() style.Attr {
	return style.Of(style.Position(style.Absolute), style.Insets(0), style.Overflow(style.Clip))
}}

// Totals makes, where it is called, a row of cells with the look of the header,
// each under the column whose index cell gets: they go with the columns as they
// are resized, moved and scrolled, as the header's cells do. Call it after the
// table, for a row of totals under it.
func (tb *TableElement[T, K]) Totals(cell func(cell Element, col int)) Element {
	t, c := tb.t, tb.c
	row := c.add(kindBox).baseStyle(tableHeadStyle.get())
	s := t.newStrip(row.id, true)
	for _, j := range t.order() {
		c.in(s.parentOf(j), 0, func() {
			look := t.cellStyle(j)
			el := c.add(kindBox).baseStyle(look[:]...).Role(RoleCell)
			t.cellMade(s, j, el.id)
			el.Children(func() { cell(el, j) })
		})
	}
	row.Placer(s)
	place := func() {
		if row.Valid() {
			t.e.mark(row.id, dirtyWindow|dirtyPaint|dirtyAccess)
		}
	}
	reactive.Bind(t.verSig.Get, func(int) { place() })
	moved := t.side.moved
	t.side.moved = func() { moved(); place() }
	return row
}

// SectionCells makes cells on the headers of the sections (Header), over what
// the table's cell made of them: one for the item of the header in each column,
// as wide, for totals of the section under their columns. Set it before the
// table shows.
func (tb *TableElement[T, K]) SectionCells(cell func(item T, col int)) {
	t, c, v := tb.t, tb.c, tb.Rows.v
	strips := map[nodeID]*tableStrip{} // by row
	mount, laid, dropped := v.mount, v.laidRow, v.dropped
	v.mount = func(r *vrow[T, K]) {
		mount(r)
		if tb.section == nil || !tb.section(r.item) {
			return
		}
		over := c.add(kindBox).baseStyle(tableOverStyle.get())
		s := t.newStrip(over.id, false)
		for _, j := range t.order() {
			c.in(s.parentOf(j), 0, func() {
				look := t.rowCellStyle(j)
				el := c.add(kindBox).baseStyle(look[:]...)
				s.cells[j] = el.id
				s.made = append(s.made, j)
				el.Children(func() { cell(r.item, j) })
			})
		}
		strips[r.node] = s
		over.Placer(s)
	}
	v.laidRow = func(r *vrow[T, K]) {
		laid(r)
		if s := strips[r.node]; s != nil && s.follows() && s.s != t.side.sx {
			t.e.x(s.holder).virt.layout(false)
		}
	}
	v.dropped = func(r *vrow[T, K]) {
		dropped(r)
		if s := strips[r.node]; s != nil {
			delete(strips, r.node)
			delete(t.strips, s.holder)
		}
	}
}
