package ui

// Skip says which items cannot be chosen, as a row that says its parent's
// children are loading: clicks pass them, and the keys move over them, as
// over Header's, without keeping them at the top as Header does.
func (l *ListElement[T, K]) Skip(fn func(item T) bool) *ListElement[T, K] {
	skip := func(i int) bool { return fn(l.items[i]) }
	l.ch.skip = skip
	step := l.ch.step
	l.ch.step = func(i int, k Key) int {
		j := step(i, k)
		n := l.ch.count()
		if j < 0 || j >= n {
			return j
		}
		d := 1
		if k == KeyEnd || j < i && k != KeyHome {
			d = -1
		}
		for j >= 0 && j < n && skip(j) {
			j += d
		}
		if j < 0 || j >= n {
			return i // only skipped items that way: where it was
		}
		return j
	}
	return l
}

// Skip says which items cannot be chosen, as a List's Skip does.
func (t *TreeElement[T, K]) Skip(fn func(item T) bool) *TreeElement[T, K] {
	t.ListElement.Skip(func(en treeEntry[T]) bool { return fn(en.item) })
	return t
}
