package ui

// WatchFocus runs fn with true as the element takes the focus and false as it
// loses it, after its OnFocus, which it neither replaces nor is replaced by: a
// library hears the focus of an element whose own handler is its program's,
// or ui's, as a selectable or rich text's.
func (el Element) WatchFocus(fn func(bool)) Element {
	if id := el.node(); id != 0 {
		el.c.e.x(id).watchFocus = fn
		runWatchFocus = watchFocused
	}
	return el
}

// runWatchFocus is watchFocused once a program calls WatchFocus: setFocus,
// which every app reaches, links it only then.
var runWatchFocus func(e *engine, id nodeID, on bool)

// watchFocused runs the WatchFocus handler of id, if it has one.
func watchFocused(e *engine, id nodeID, on bool) {
	if x := e.ext[id]; x != nil && x.watchFocus != nil {
		e.handle(func() { x.watchFocus(on) })
	}
}
