package ui

import "slices"

// FitColumns makes each column whose ID (its Title without one) is in ids as
// wide as the widest of its cells in view, and its header, as a double click on
// the edge of its header does, once the next frame has laid them out. OnChange
// runs if a width changed. IDs of no column are passed over.
func (tb *TableElement[T, K]) FitColumns(ids ...string) {
	if !tb.Valid() {
		return
	}
	t := tb.t
	t.e.beforeLayout = append(t.e.beforeLayout, func() {
		if !tb.Valid() {
			return
		}
		for j := range t.cols {
			if slices.Contains(ids, t.cols[j].id()) {
				t.fit(j)
			}
		}
	})
	t.e.wake()
}
