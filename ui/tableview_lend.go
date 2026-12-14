package ui

// Lend returns the rows shown, as Row gives them, without a copy: the view
// writes the slice no more, and neither does the caller. A Sync that changes
// the order makes another, in a slice given back if there is one. Lent again
// before that, it is the same slice.
func (v *TableView[T]) Lend() []int {
	v.lent = true
	return v.perm
}

// GiveBack gives the view a slice Lend returned, which nobody reads any more
// and is not the rows shown now, for the orders to come.
func (v *TableView[T]) GiveBack(rows []int) {
	if cap(v.out) < cap(rows) {
		v.out = rows[:0]
	}
}
