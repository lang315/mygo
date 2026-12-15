package ui

import (
	"slices"
	"sort"

	"github.com/egoist/mygo/style"
)

// gridHeads is what Headers gives a GridView: the items that head a group,
// each on a row of its own across the grid, the items of a group starting a
// row of theirs under it.
type gridHeads struct {
	heads func() []int
	// at are the headers' items and first their rows, as of the items'
	// generation gen and the grid's columns cols; n is how many rows.
	at, first []int
	gen       uint32
	cols, n   int
	ok        bool
}

// Headers makes the items at the indexes heads returns, in order, headers:
// each takes a row across the grid, as high as what it shows, as a group's
// title, and the items after it start a row of their own. The keys and
// clicks pass over them, and they are not chosen. heads is read as the
// items change, which is when it may. Set it before the grid shows.
func (g *GridElement[T, K]) Headers(heads func() []int) *GridElement[T, K] {
	g.hd = &gridHeads{heads: heads}
	g.v.lines = func() []int {
		g.hd.sync(len(g.items), g.gen, g.cols)
		return g.hd.first
	}
	g.ch.skip = g.hd.isHead
	step := g.step
	g.ch.step = func(i int, k Key) int { return g.stepOver(step, i, k) }
	return g
}

// sync works out the rows again if the items (n of generation gen) or the
// columns changed, and returns how many there are.
func (h *gridHeads) sync(n int, gen uint32, cols int) int {
	if h.ok && h.gen == gen && h.cols == cols {
		return h.n
	}
	h.ok, h.gen, h.cols = true, gen, cols
	h.at = append(h.at[:0], h.heads()...)
	h.first = h.first[:0]
	rows := func(from, to int) int { return (max(to-from, 0) + cols - 1) / cols }
	r := rows(0, n)
	for k, at := range h.at {
		if k == 0 {
			r = rows(0, at)
		}
		h.first = append(h.first, r)
		r += 1 + rows(at+1, h.end(k, n))
	}
	h.n = r
	return r
}

// end returns where the items of the group of header k end.
func (h *gridHeads) end(k, n int) int {
	if k+1 < len(h.at) {
		return h.at[k+1]
	}
	return n
}

// isHead reports whether item i is a header.
func (h *gridHeads) isHead(i int) bool {
	_, ok := slices.BinarySearch(h.at, i)
	return ok
}

// chunkAt returns the items of row r: a header alone, or those of a group
// the row shows.
func (h *gridHeads) chunkAt(n int, gen uint32, cols, r int) gridChunk {
	h.sync(n, gen, cols)
	k := sort.Search(len(h.first), func(k int) bool { return h.first[k] > r }) - 1
	start, end := r*cols, n
	if len(h.at) > 0 {
		end = h.at[0]
	}
	if k >= 0 {
		if r == h.first[k] {
			return gridChunk{h.at[k], 1, gen}
		}
		start = h.at[k] + 1 + (r-h.first[k]-1)*cols
		end = h.end(k, n)
	}
	return gridChunk{start, max(0, min(cols, end-start)), gen}
}

// rowAt returns the row of item i.
func (h *gridHeads) rowAt(n int, gen uint32, cols, i int) int {
	h.sync(n, gen, cols)
	k, found := slices.BinarySearch(h.at, i)
	if found {
		return h.first[k]
	}
	if k == 0 {
		return i / cols
	}
	k--
	return h.first[k] + 1 + (i-h.at[k]-1)/cols
}

func (g *GridElement[T, K]) chunkOf(r int) gridChunk {
	return g.hd.chunkAt(len(g.items), g.gen, g.cols, r)
}

// stepOver is how the keys move through the cells, over the headers: up and
// down to the item in the same column of the row of items above or below,
// or the last of a shorter one.
func (g *GridElement[T, K]) stepOver(step func(int, Key) int, i int, k Key) int {
	h, n := g.hd, len(g.items)
	rows := g.rows()
	over := func(j, d int) int {
		for j >= 0 && j < n && h.isHead(j) {
			j += d
		}
		if j < 0 || j >= n {
			return i
		}
		return j
	}
	if i < 0 || i >= n {
		if k == KeyEnd {
			return over(n-1, -1)
		}
		return over(0, 1)
	}
	switch k {
	case KeyLeft:
		return over(i-1, -1)
	case KeyRight:
		return over(i+1, 1)
	case KeyHome:
		return over(0, 1)
	case KeyEnd:
		return over(n-1, -1)
	case KeyUp, KeyDown, KeyPageUp, KeyPageDown:
		if (k == KeyPageUp || k == KeyPageDown) && macKeys {
			return -1
		}
		r := g.rowOf(i)
		col := i - g.chunkOf(r).start
		d := 1
		if k == KeyUp || k == KeyPageUp {
			d = -1
		}
		by := 1
		if k == KeyPageUp || k == KeyPageDown {
			by = max(1, int(g.v.h/(g.cellH+g.v.gap)))
		}
		to := r
		for left := by; left > 0; {
			next := to + d
			if next < 0 || next >= rows {
				break
			}
			to = next
			if c := g.chunkOf(to); !h.isHead(c.start) {
				left--
			}
		}
		c := g.chunkOf(to)
		if to == r || h.isHead(c.start) {
			return i
		}
		return c.start + min(col, c.cols-1)
	}
	return step(i, k)
}

// Place returns where the grid is scrolled, by the first item of its top
// row, or of the next while less than half of it shows, for SetPlace of the
// one made in its place.
func (g *GridElement[T, K]) Place() ListPlace {
	row, off := g.v.anchor, g.v.off
	if h := g.v.height(row); off > h/2 && row+1 < g.v.n {
		row, off = row+1, off-h-float64(g.v.gap)
	}
	return ListPlace{g.firstOf(row), off, g.v.following, g.cellH}
}

// SetPlace scrolls a grid not shown yet where p is: to the row of the item
// at the top of the grid p is of, whose cells may be of another size, as an
// icon view's are in another view.
func (g *GridElement[T, K]) SetPlace(p ListPlace) {
	g.v.anchor, g.v.off, g.v.keyed = g.rowOf(min(max(p.row, 0), max(len(g.items)-1, 0))), p.off, false
	if p.h != g.cellH {
		g.v.off = 0
	}
}

// BeforePress has fn run before a press of the pointer on an item chooses or
// does anything, as a List's BeforePress does. Set it before the grid shows.
func (g *GridElement[T, K]) BeforePress(fn func()) { g.v.pressing = fn }

// ChoiceKeys are the keys of the item the keys move from and of the one Shift
// chooses from, which a list or a grid made in place of another takes on.
type ChoiceKeys[K comparable] struct {
	Cursor, Pivot       K
	HasCursor, HasPivot bool
}

// keysOf returns what ch moves from.
func (ch *choice[K]) keysOf() (ks ChoiceKeys[K]) {
	if i, ok := ch.cursor(); ok {
		ks.Cursor, ks.HasCursor = ch.key(i), true
	}
	if p := ch.pivotAt(); p >= 0 && p < ch.count() {
		ks.Pivot, ks.HasPivot = ch.key(p), true
	}
	return ks
}

// give has ch move from ks, found as it is asked.
func (ch *choice[K]) give(ks ChoiceKeys[K]) {
	if ks.HasCursor && ch.sel != nil {
		ch.sel.Set(ks.Cursor)
		ch.at, ch.atKey, ch.ok, ch.miss = 0, ks.Cursor, true, false // cursor looks for it
	}
	if ks.HasPivot {
		ch.pivot, ch.pivotKey, ch.pivoted, ch.span, ch.rangeSet = 0, ks.Pivot, true, 0, nil
	} else {
		ch.pivot, ch.pivoted = -1, false
	}
}

// ChoiceKeys returns the keys the grid's keys and Shift move from.
func (g *GridElement[T, K]) ChoiceKeys() ChoiceKeys[K] { return g.ch.keysOf() }

// SetChoiceKeys has the grid's keys and Shift move from ks.
func (g *GridElement[T, K]) SetChoiceKeys(ks ChoiceKeys[K]) { g.ch.give(ks) }

// ChoiceKeys returns the keys the list's keys and Shift move from.
func (l *ListElement[T, K]) ChoiceKeys() ChoiceKeys[K] { return l.ch.keysOf() }

// SetChoiceKeys has the list's keys and Shift move from ks.
func (l *ListElement[T, K]) SetChoiceKeys(ks ChoiceKeys[K]) { l.ch.give(ks) }

// Keys returns the keys the table's keys and Shift moved from.
func (p TablePlace[K]) Keys() ChoiceKeys[K] {
	return ChoiceKeys[K]{Cursor: p.cursor, HasCursor: p.ok, Pivot: p.pivotKey, HasPivot: p.pivoted}
}

// SelectionLook styles the items chosen while the grid has the focus with
// look, over the accent, as a List's SelectionLook does; with AccentChoice,
// also those of a grid without it. Set it before the grid shows.
func (g *GridElement[T, K]) SelectionLook(look ...style.Attr) *GridElement[T, K] {
	t := &g.c.e.styles
	g.styles[2] = t.pin(t.styleID(gridCellStyle.get(), style.Of(append([]style.Attr{chosenFocus.get()}, look...)...)))
	return g
}

// KeepLookInactive is a List's KeepLookInactive for the grid. Set it before
// the grid shows.
func (g *GridElement[T, K]) KeepLookInactive() *GridElement[T, K] {
	g.away = true
	return g
}

// AccentChoice shows the items chosen in the accent with the focus or
// without, as an icon view does. Set it after SelectionLook, before the
// grid shows.
func (g *GridElement[T, K]) AccentChoice() *GridElement[T, K] {
	g.styles[1] = g.styles[2]
	return g
}

// ExtendWithCmd is a List's ExtendWithCmd for the grid, with the arrows
// across too. Set it before the grid shows.
func (g *GridElement[T, K]) ExtendWithCmd() *GridElement[T, K] {
	extendWithCmd(g.Element, g.ch, KeyUp, KeyDown, KeyLeft, KeyRight, KeyHome, KeyEnd, KeyPageUp, KeyPageDown)
	return g
}
