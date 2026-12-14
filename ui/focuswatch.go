package ui

// WatchFocus runs fn with true as the element takes the focus and false as it
// loses it, after its OnFocus, which it neither replaces nor is replaced by: a
// library hears the focus of an element whose own handler is its program's,
// or ui's, as a selectable or rich text's.
func (el Element) WatchFocus(fn func(bool)) Element {
	if id := el.node(); id != 0 {
		el.c.e.x(id).watchFocus = fn
	}
	return el
}
