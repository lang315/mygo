//go:build widget_unported

package widget

import "github.com/egoist/mygo/ui"

// SetEmptyState draws e over the list while it shows no item. nil removes it.
func (l *ListBoxWidget[T, K]) SetEmptyState(e *EmptyStateWidget) *ListBoxWidget[T, K] {
	l.change(func() {
		// The list builds in a box of its own from now on, items or not, and
		// after nil too: a box that came and went would move the list among
		// the elements and lose its state.
		l.overlay = func(*ui.Context) {}
		if e != nil {
			l.overlay = func(c *ui.Context) {
				// Clipped: a state taller than the list stays in its box.
				emptyOver(c, e, len(l.frame) == 0, 0).Clip()
			}
		}
	})
	return l
}

// SetEmptyState draws e over the list while it shows no row; in the details
// view the headers stay. nil removes it.
func (lv *ListViewWidget[T, K]) SetEmptyState(e *EmptyStateWidget) *ListViewWidget[T, K] {
	lv.t.SetEmptyState(e) // Details shows the table's, under its headers
	lv.change(func() {
		// The icon grid's box stays after nil, as a ListBox's; Details' is the
		// table's, which goes.
		lv.overlay = func(*ui.Context) {}
		if e != nil {
			lv.overlay = func(c *ui.Context) {
				emptyOver(c, e, lv.t.view.Len() == 0, 0).Clip()
			}
		}
	})
	return lv
}
