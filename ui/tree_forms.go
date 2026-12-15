package ui

// IndentGap adds px between the indentation of an item below the roots and
// its arrow, as the fork's trees spaced them, whose rows had a gap between
// all they held.
func (t *TreeElement[T, K]) IndentGap(px float32) *TreeElement[T, K] {
	t.tree.gap = max(px, 0)
	return t
}

// AltOpensAll has a click on an arrow open or close all inside the item with
// Alt (Option) alone on every system, as the fork's trees did: Shift-click
// then opens the item alone off the Mac too. The keys keep Shift there.
func (t *TreeElement[T, K]) AltOpensAll() *TreeElement[T, K] {
	t.tree.altAll = true
	return t
}

// AltOpensAll has a click on an arrow open or close all inside the item with
// Alt alone, as a Tree's AltOpensAll does.
func (o *OutlineTableElement[T, K]) AltOpensAll() *OutlineTableElement[T, K] {
	o.tree.altAll = true
	return o
}

// IndentGap adds px between the indentation of an item below the roots and
// its arrow, as a Tree's IndentGap does.
func (o *OutlineTableElement[T, K]) IndentGap(px float32) *OutlineTableElement[T, K] {
	o.tree.gap = max(px, 0)
	return o
}

// ChooseOneAsMany has a list choosing one item (Select) take what chooses
// several as moves of its one choice, as WinForms' TreeView and the fork's
// trees did: Shift with a move key moves it as the key alone, Cmd+A chooses
// the last item, and a Cmd-click on the item chosen chooses none, setting
// Select's signal to none, a key of no item. Set it before the list shows.
func (l *ListElement[T, K]) ChooseOneAsMany(none K) *ListElement[T, K] {
	l.ch.oneAsMany, l.ch.none = true, none
	return l
}

// ChooseOneAsMany has the table's rows take what chooses several as moves of
// its one choice, as a List's ChooseOneAsMany does.
func (o *OutlineTableElement[T, K]) ChooseOneAsMany(none K) *OutlineTableElement[T, K] {
	o.table.Rows.ChooseOneAsMany(none)
	return o
}

// clickOne chooses item i as a click with mods does in a list choosing one,
// and reports whether ChooseOneAsMany took it: a Cmd-click on the item chosen
// chooses none.
func (ch *choice[K]) clickOne(i int, mods Modifiers) bool {
	if !ch.oneAsMany || mods&Cmd == 0 || !ch.chosen(ch.key(i)) {
		return false
	}
	ch.ok = false
	ch.sel.Set(ch.none)
	ch.dirty = true
	ch.notify()
	return true
}

// lastOne chooses the last item that may be chosen, as Cmd+A does in a list
// choosing one under ChooseOneAsMany.
func (ch *choice[K]) lastOne() {
	for j := ch.count() - 1; j >= 0; j-- {
		if !ch.skipped(j) {
			ch.choose(j)
			return
		}
	}
}

// PageByTheBox has Page Down and Page Up, off the Mac, go a page from a row
// beyond the view by the list's whole height, its frame too, as the fork's
// lists did: a row further than by the view alone. Set it before the list
// shows.
func (l *ListElement[T, K]) PageByTheBox() *ListElement[T, K] {
	l.v.pageBox = true
	return l
}

// EditOnTheText has a click on the row chosen edit its EditableText only on
// the text's letters, not on the room its box fills after them, as WinForms'
// TreeView edits a node's label. Set it before the list shows.
func (l *ListElement[T, K]) EditOnTheText() *ListElement[T, K] {
	l.onInk = true
	return l
}

// EditOnTheText has a click on the row chosen edit its EditableText only on
// the text's letters, as a List's EditOnTheText does.
func (o *OutlineTableElement[T, K]) EditOnTheText() *OutlineTableElement[T, K] {
	o.table.Rows.EditOnTheText()
	return o
}

// inkOf returns where the letters of the first text inside id are, or id's
// bounds when it holds none: a click on the text of a row edits it, not one
// on the room the text's box fills after it.
func inkOf(e *engine, id nodeID) Rect {
	t := textIn(e, id)
	r := e.absRect(id)
	if t == 0 || int(t) >= len(e.tcache) || e.tcache[t].l == nil || len(e.tcache[t].l.Lines) == 0 {
		return r
	}
	r = e.absRect(t)
	lines := e.tcache[t].l.Lines
	x0, x1 := lines[0].X, lines[0].X+lines[0].Width
	for _, ln := range lines[1:] {
		x0, x1 = min(x0, ln.X), max(x1, ln.X+ln.Width)
	}
	return Rect{X: r.X + x0, Y: r.Y, W: x1 - x0, H: r.H}
}

// textIn returns the first text inside id, or id itself, 0 for none.
func textIn(e *engine, id nodeID) nodeID {
	if e.n(id).kind == kindText {
		return id
	}
	for c := e.n(id).first; c != 0; c = e.n(c).next {
		if t := textIn(e, c); t != 0 {
			return t
		}
	}
	return 0
}
