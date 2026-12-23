package ui

import (
	"slices"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// fillHandle is how large the handle shows, in the corner of its cell, and
// fillReach how far from the corner a press takes it.
const (
	fillHandle = 6
	fillReach  = 9
)

// cellFill is the handle of a table's block of cells (FillHandle): functions
// only FillHandle refers to, so that tables without one link none of it.
type cellFill[T any, K comparable] struct {
	// last reports whether k is the block's last row, whose corner has the
	// handle, and style shows it in the cell of column j of strip s, chosen
	// when on and its text in fg, or no longer.
	last  func(k K) bool
	style func(s *tableStrip, j int, on bool, fg style.Color)
	// placed looks for the last row again, as rows are placed.
	placed func()
	// pointer drags the handle, and reports whether the event was its.
	pointer func(r *vrow[T, K], s *tableStrip, ev PointerEvent) bool
}

// fillDrag is a drag of the handle: the block's rows lo to hi as it began, from
// their keys, and at to end those it shows now.
type fillDrag[K comparable] struct {
	lo, hi, at, end int
	from            []K
}

// FillHandle gives the block of cells (CellSelect, given first) a handle in its
// last cell's corner, as a spreadsheet's: dragging it up or down extends the
// block over the rows it reaches, scrolling near the edges, and fill then has
// the keys of the block's rows, in the order shown, and of the rows to fill,
// going away from them, down or up. The columns are SelectedColumns. Rows chosen
// apart have no handle, and rows that move while it is dragged end the drag,
// filling none.
func (tb *TableElement[T, K]) FillHandle(fill func(from, to []K, down bool)) *TableElement[T, K] {
	if tb.cells == nil {
		panic("ui: a table fills (FillHandle) from the cells CellSelect chooses: give CellSelect first")
	}
	t, l := tb.t, tb.Rows
	e, ch, v := t.e, l.ch, l.v
	header := func(i int) bool { return v.header != nil && v.header(i) }
	// block returns the first and the last of the rows chosen, when they follow
	// each other.
	block := func() (lo, hi int, ok bool) {
		at, ok := ch.cursor()
		if !ok || !ch.set.PeekHas(ch.key(at)) {
			return 0, 0, false
		}
		lo, hi = at, at
		n := 1
		for i := at - 1; i >= 0 && (header(i) || ch.set.PeekHas(ch.key(i))); i-- {
			if !header(i) {
				lo, n = i, n+1
			}
		}
		for i := at + 1; i < ch.count() && (header(i) || ch.set.PeekHas(ch.key(i))); i++ {
			if !header(i) {
				hi, n = i, n+1
			}
		}
		return lo, hi, n == ch.set.PeekLen()
	}

	var end K
	var has, looked bool
	var at K
	var rev uint64
	var gen uint32
	look := func() {
		if looked && rev == reactive.SetRevision(ch.set) && gen == v.gen && at == ch.sel.Peek() {
			return
		}
		looked, rev, gen, at = true, reactive.SetRevision(ch.set), v.gen, ch.sel.Peek()
		was, had := end, has
		_, hi, ok := block()
		if has = ok; ok {
			end = ch.key(hi)
		}
		if was == end && had == has {
			return
		}
		for _, k := range []K{was, end} {
			r := v.rows[k]
			if r == nil {
				continue
			}
			if s := t.strips[r.node]; s != nil && s.look != nil {
				s.look.last = has && k == end
				for _, j := range s.made {
					tb.styleCell(s, j)
				}
			}
		}
	}

	var drag *fillDrag[K]
	// show makes the rows a to b the ones chosen, of those the drag showed.
	show := func(a, b int) {
		reactive.Batch(func() {
			for i := min(a, drag.at); i <= max(b, drag.end); i++ {
				if !header(i) && ch.set.Set(ch.key(i), i >= a && i <= b) {
					ch.dirty = true
				}
			}
		})
		drag.at, drag.end = a, b
	}
	// moved reports whether the rows are no longer those the drag shows.
	moved := func() bool {
		if drag.end >= ch.count() || ch.key(drag.lo) != drag.from[0] || ch.key(drag.hi) != drag.from[len(drag.from)-1] {
			return true
		}
		for i := drag.at; i <= drag.end; i++ {
			if !header(i) && !ch.set.PeekHas(ch.key(i)) {
				return true
			}
		}
		return false
	}
	// stop ends the drag with the block as it was, of the rows still there.
	stop := func() {
		ch.set.Replace(slices.DeleteFunc(drag.from, func(k K) bool { return !ch.set.PeekHas(k) })...)
		drag = nil
		l.endDrag()
	}
	tb.fill = &cellFill[T, K]{
		last:   func(k K) bool { return has && k == end },
		style:  tb.styleHandle,
		placed: look,
		pointer: func(r *vrow[T, K], s *tableStrip, ev PointerEvent) bool {
			if ev.Kind == PointerPress {
				if drag != nil && ev.Button == 0 {
					stop() // the row that heard its release went
				}
				if ev.Button != 0 || e.byFinger || !tb.onHandle(s, ev.Window) {
					return false
				}
				lo, hi, ok := block()
				if !ok {
					return false
				}
				v.comes(ev)
				l.endDrag()
				drag = &fillDrag[K]{lo: lo, hi: hi, at: lo, end: hi}
				for i := lo; i <= hi; i++ {
					if !header(i) {
						drag.from = append(drag.from, ch.key(i))
					}
				}
				d := l.drag
				d.on, d.pressed, d.at = true, true, ev.Window
				d.to = func(to int) {
					if moved() {
						stop()
						return
					}
					show(min(lo, to), max(hi, to))
				}
				return true
			}
			if drag == nil {
				return false
			}
			switch {
			case ev.Kind == PointerMove:
				l.drag.at = ev.Window
				l.dragTo(ev.Window.Y)
				if drag != nil {
					l.dragScroll()
				}
			case ev.Kind == PointerCancel || ev.Kind == PointerRelease && ev.Button == 0 && moved():
				stop()
			case ev.Kind == PointerRelease && ev.Button == 0:
				d := *drag
				drag = nil
				l.endDrag()
				var to []K
				from, last := d.lo, d.end
				for i := d.hi + 1; i <= d.end; i++ {
					if !header(i) {
						to = append(to, ch.key(i))
					}
				}
				if d.at < d.lo {
					from, last = d.hi, d.at
					for i := d.lo - 1; i >= d.at; i-- {
						if !header(i) {
							to = append(to, ch.key(i))
						}
					}
				}
				if len(to) == 0 {
					break
				}
				ch.setPivot(from)
				ch.span = last - from
				ch.lead(last, false)
				fill(d.from, to, last > from)
			}
			return true
		},
	}
	WatchFunc(func() int { ch.sel.Get(); return ch.set.Len() }, func(int, int) { look() }, nil)
	return tb
}

// handleRect returns the part of a cell's box b its handle takes, size DIPs a
// side: the corner where its row and its column end.
func (tb *TableElement[T, K]) handleRect(b Rect, size float32) Rect {
	x := b.X + b.W - size
	if tb.t.e.rtlAt(tb.Rows.id) {
		x = b.X
	}
	return Rect{x, b.Y + b.H - size, size, size}
}

// onHandle reports whether the window's point p is on the handle, in strip s.
func (tb *TableElement[T, K]) onHandle(s *tableStrip, p Point) bool {
	e := tb.t.e
	for _, j := range s.made {
		if id := s.cells[j]; id != 0 && s.look.handle[j].IsSet() {
			r := tb.handleRect(e.absRect(id), fillReach)
			p = e.unpose(id, p)
			return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
		}
	}
	return false
}

// styleHandle is cellFill's style.
func (tb *TableElement[T, K]) styleHandle(s *tableStrip, j int, on bool, fg style.Color) {
	if s.look.handle == nil {
		s.look.handle = make([]style.Color, len(tb.t.cols))
	}
	var c style.Color
	if _, hi := tb.block(s.look.st.cells); on && s.look.last && tb.t.pos[j] == hi {
		if c = fg; !c.IsSet() {
			c = style.Palette.Text
		}
	}
	if s.look.handle[j] != c {
		s.look.handle[j] = c
		tb.t.e.mark(s.cells[j], dirtyPaint)
	}
}
