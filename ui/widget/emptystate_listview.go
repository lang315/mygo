package widget

// SetEmptyState draws e over the list while it shows no row; in the details
// view the headers stay. nil removes it.
func (lv *ListViewWidget[T, K]) SetEmptyState(e *EmptyStateWidget) *ListViewWidget[T, K] {
	lv.t.SetEmptyState(e)
	return lv
}
