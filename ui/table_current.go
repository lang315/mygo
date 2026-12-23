package ui

import (
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// CellPress is what asks a table to edit its current cell (CurrentCell): a
// key, or, with Key zero, a double click at Point, in the window.
type CellPress struct {
	Key   Key
	Point Point
}

// cellMark is the current cell of a table, where its border shows.
type cellMark[K comparable] struct {
	key K
	col int
	on  bool
	ver int
}

// CurrentCell makes the table keep a current cell, as a grid edited in place
// does: the row the keys move from, and the column whose ID col holds, the
// first that has a title when it names none. A press on a cell sets the column,
// Left and Right move it, and a border shows the cell while the table has the
// focus. Rows are still chosen whole, unlike with CellSelect.
//
// Given after CellSelect, the current cell is the block's Cursor: a press and
// the arrows are CellSelect's, and col follows the Cursor and, set, makes a block
// of the one column.
//
// Enter, F2 and a double click ask edit whether the cell of item in column col
// edits; where it says yes they do nothing else, and what the cell shows then is
// the app's, as a TextInput. moved, when set, runs as the current cell
// may be another. It needs SelectMany, given first; set it before the table
// shows.
func (tb *TableElement[T, K]) CurrentCell(col *Signal[string], edit func(item T, col int, by CellPress) bool, moved func()) *TableElement[T, K] {
	l, t := tb.Rows, tb.t
	e := t.e
	if l.ch.set == nil {
		panic("ui: a table keeps a current cell (CurrentCell) of the rows SelectMany chooses: give SelectMany first")
	}
	l.inPlace = true
	asks := func(i, j int, by CellPress) bool {
		return j >= 0 && !(l.v.header != nil && l.v.header(i)) && edit(l.items[i], j, by)
	}
	mount := l.v.mount
	l.v.mount = func(r *vrow[T, K]) {
		mount(r)
		x := e.x(r.node)
		press := x.onPointer
		x.onPointer = func(ev PointerEvent) {
			l.v.comes(ev)
			i, ok := l.v.current(r)
			if ev.Kind == PointerPress && ok && !(l.v.header != nil && l.v.header(i)) {
				j := tb.columnAt(ev.Window)
				switch {
				case j < 0 || t.cols[j].Title == "" || tb.cells != nil && t.cols[j].RowHeader:
					j = -1
				case tb.cells == nil:
					col.Set(t.cols[j].id())
				}
				if ev.Button == 0 && ev.Clicks == 2 && ev.Mods == 0 && asks(i, j, CellPress{Point: ev.Window}) {
					ev.Clicks = 1 // chooses the row, and does not activate it
				}
			}
			press(ev)
		}
	}
	l.OnKey(func(k KeyEvent) bool {
		if k.Mods != 0 || e.focused != l.id || tb.cells != nil && (k.Key == KeyLeft || k.Key == KeyRight) {
			return false
		}
		d := 1
		switch k.Key {
		case KeyEnter, KeyF2:
			i, ok := l.ch.cursor()
			if !ok || !asks(i, tb.currentColumn(col.Peek()), CellPress{Key: k.Key}) {
				return false
			}
			l.ch.show(i)
			return true
		case KeyLeft:
			d = -1
		case KeyRight:
		default:
			return false
		}
		if e.rtlAt(l.id) {
			d = -d
		}
		order := t.order()
		if j := tb.currentColumn(col.Peek()); j >= 0 {
			for p := t.pos[j] + d; p >= 0 && p < len(order); p += d {
				if to := order[p]; t.cols[to].Title != "" {
					col.Set(t.cols[to].id())
					tb.revealColumn(to)
					break
				}
			}
		}
		return true
	})
	if tb.cells != nil {
		tb.shareCursor(col)
	}
	// The border, over what the cell shows; a block has its own.
	var at cellMark[K]
	look := t.look
	t.look = func(s *tableStrip, j int) {
		if look != nil {
			look(s, j)
		}
		if tb.cells != nil {
			return
		}
		row := s.holder
		x := e.x(s.cells[j])
		draw := x.draw
		x.draw = func(p *Painter, r Rect) {
			if draw != nil {
				draw(p, r)
			}
			if v := l.v.rows[at.key]; at.on && at.col == j && v != nil && v.node == row {
				c := style.Palette.Accent
				if l.ch.set.PeekHas(at.key) {
					c = t.chosenText
					if !c.IsSet() {
						c = style.Palette.AccentText
					}
				}
				p.Border(r, c, 1, 0)
			}
		}
	}
	repaint := func() {
		if r := l.v.rows[at.key]; r != nil {
			if s := t.strips[r.node]; s != nil && at.col >= 0 && s.cells[at.col] != 0 {
				e.mark(s.cells[at.col], dirtyPaint)
			}
		}
	}
	reactive.Bind(func() cellMark[K] {
		return cellMark[K]{key: l.ch.sel.Get(), on: l.focus.Get(), ver: t.verSig.Get(), col: tb.currentColumn(col.Get())}
	}, func(m cellMark[K]) {
		repaint()
		at = m
		repaint()
		if moved != nil {
			moved()
		}
	})
	return tb
}

// shareCursor keeps col, the column of the current cell, and the Cursor of the
// block of cells chosen the same.
func (tb *TableElement[T, K]) shareCursor(col *Signal[string]) {
	reactive.Bind(func() string { return tb.cells.Get().Cursor }, col.Set)
	reactive.Bind(col.Get, func(id string) {
		if id != tb.cells.Peek().Cursor && tb.colIndex(id) >= 0 {
			tb.cells.Set(ColumnRange{Cursor: id, Anchor: id})
		}
	})
}

// currentColumn returns the column of ID id, or else the first shown that has a
// title; -1 for none.
func (tb *TableElement[T, K]) currentColumn(id string) int {
	if j := tb.colIndex(id); j >= 0 && tb.t.cols[j].Title != "" {
		return j
	}
	for _, j := range tb.t.order() {
		if tb.t.cols[j].Title != "" {
			return j
		}
	}
	return -1
}

// MoveCursor has the keys move from the row at index i, without choosing it,
// and scrolls it into view.
func (tb *TableElement[T, K]) MoveCursor(i int) {
	if l := tb.Rows; tb.Valid() && l.ch.sel != nil && i >= 0 && i < len(l.items) {
		l.ch.lead(i, true)
	}
}

// CaretAt puts the caret of the input at the point p of the window, as a press
// there does, once the input is laid out: for an input shown in place of a text
// the user pressed.
func (t *TextInputElement) CaretAt(p Point) {
	e := t.ed.e
	e.beforeLayout = append(e.beforeLayout, func() {
		id := t.node()
		if id == 0 {
			return
		}
		r, at := e.absRect(id), e.unpose(id, p)
		t.ed.pointer(PointerEvent{Kind: PointerPress, X: at.X - r.X, Y: at.Y - r.Y, Window: p, Clicks: 1})
	})
	e.wake()
}
