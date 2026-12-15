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
