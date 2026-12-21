package ui

// What a program that moves the focus itself asks of the elements shown, as a
// form whose labels have access keys does: Alt and a label's letter go to the
// field after it.

// TabOrder returns the elements Tab goes through now, in its order: those that
// take the focus and are shown and enabled, in the layer on top alone while it
// is modal.
func (c *Context) TabOrder() []Element {
	ids := c.e.focusOrder()
	out := make([]Element, len(ids))
	for i, id := range ids {
		out[i] = Element{c: c, id: id, gen: c.e.n(id).gen}
	}
	return out
}

// Contains reports whether other is in el, or is el.
func (el Element) Contains(other Element) bool {
	id, o := el.node(), other.node()
	return id != 0 && o != 0 && el.c.e == other.c.e && el.c.e.within(o, id)
}

// Precedes reports whether other comes after el in the window, in the order Tab
// goes: neither is in the other, nor in another layer.
func (el Element) Precedes(other Element) bool {
	a, b := el.node(), other.node()
	if a == 0 || b == 0 || el.c.e != other.c.e {
		return false
	}
	e := el.c.e
	if e.within(a, b) || e.within(b, a) {
		return false
	}
	for ; a != 0; a = e.n(a).parent { // up to the one beside what holds b
		for at := b; at != 0; at = e.n(at).parent {
			if e.n(at).parent != e.n(a).parent {
				continue
			}
			for next := e.n(a).next; next != 0; next = e.n(next).next {
				if next == at {
					return true
				}
			}
			return false
		}
	}
	return false
}

// FocusedElement returns the element with the keyboard focus, the zero Element
// for none: to give the focus back to it, once what takes it for a while, as
// the titles of a menu bar, is done. It tracks nothing.
func (c *Context) FocusedElement() Element {
	e := c.e
	if e.focused == 0 {
		return Element{}
	}
	return Element{c: c, id: e.focused, gen: e.n(e.focused).gen}
}

// ClearFocus takes the keyboard focus off the element that has it.
func (c *Context) ClearFocus() { c.e.setFocus(0, false) }

// Available reports whether the element can be used now: it shows, and neither
// it nor what it is in is disabled.
func (el Element) Available() bool {
	id := el.node()
	return id != 0 && el.c.e.shown(id) && !el.c.e.disabledIn(id, 0)
}

// Showing reports whether the element shows: neither it nor what it is in
// is hidden, removed or leaving. Unlike Available, a disabled one shows.
func (el Element) Showing() bool {
	id := el.node()
	return id != 0 && el.c.e.shown(id)
}

// ShortcutWhen is Shortcut taking the key only while when reports true, as it
// is pressed: one it leaves goes on, as an Escape that closes the window
// (mygo.WindowOptions.CloseOnEscape).
func ShortcutWhen(mods Modifiers, key Key, when func() bool, fn func()) {
	shortcutWhen(here(), mods, key, when, fn)
}
