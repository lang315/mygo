package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SetEmptyState draws e over the list while it shows no item. nil removes it.
func (l *ListBoxWidget[T, K]) SetEmptyState(e *EmptyStateWidget) *ListBoxWidget[T, K] {
	l.change(func() {
		l.overlay = nil
		if e != nil {
			l.overlay = func(f *listFrame[T, K]) {
				ui.Show(func() bool { f.moved.Get(); return len(f.order) == 0 }, func() {
					// Clipped: a state taller than the list stays in its box.
					ui.Column().Style(style.Position(style.Absolute), style.Insets(0), style.Overflow(style.Clip)).Children(func() {
						render(e, vertical, nil)
					})
				})
			}
		}
		l.overlays++
	})
	return l
}
