package ui

// IndentGap adds px between the indentation of an item below the roots and
// its arrow, as the fork's trees spaced them, whose rows had a gap between
// all they held.
func (t *TreeElement[T, K]) IndentGap(px float32) *TreeElement[T, K] {
	t.tree.gap = max(px, 0)
	return t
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
