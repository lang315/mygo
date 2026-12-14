package widget

import "github.com/egoist/mygo/ui"

// focusTurn counts what moves the keyboard focus, in any window: a Focus, and
// the focus coming to a widget. The later of two has the higher turn. Under mu.
var focusTurn int

// askFocus notes that the widget is to take the focus. Under mu.
func (b *core) askFocus() {
	focusTurn++
	b.wantFocus = focusTurn
}

// focusState is where the keyboard focus of a window is among its widgets, on
// the window's thread.
type focusState struct {
	holder *core // the widget with the focus, or that had it as it went; nil for none
	turn   int   // the focusTurn at which holder took it
	// wanted waits for the focus, with its element: the last one asked.
	wanted  *core
	element ui.Element
}

// followFocus has the window know whether the focus is in e, b's element.
func (w *window) followFocus(b *core, e ui.Element) {
	ui.Watch(e.FocusWithin, func(on, _ bool) {
		switch {
		case on:
			w.focusCame(b)
		case w.focus.holder == b:
			w.focus.holder = nil
		}
	})
}

// focusCame notes that b has the focus: a Focus before it is past, but b's own
// is done.
func (w *window) focusCame(b *core) {
	if w.focus.holder == b {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	w.focus.holder = b
	if b.wantFocus > w.focus.turn {
		w.focus.turn, b.wantFocus = b.wantFocus, 0
		return
	}
	focusTurn++
	w.focus.turn = focusTurn
}

// want has b take the focus in e once all that the window was told is done,
// unless what moved the focus came later.
func (w *window) want(b *core, e ui.Element) {
	locked(func() {
		f := &w.focus
		if o := f.wanted; o != nil && o != b {
			if o.wantFocus > b.wantFocus {
				b.wantFocus = 0
				return
			}
			o.wantFocus = 0
		}
		f.wanted, f.element = b, e
		w.mark()
	})
}

// giveFocus gives the focus to the widget that waits for it, if it can take it
// yet: it, or what it is in, may be hidden or disabled. The window tries again
// each time it takes changes.
//
// shortcut: the window hears of the focus, and of what shows, from widgets
// alone. One waiting in elements of the program's own that show takes the focus
// at the next change of a widget, and the user moving it to a field that is in
// no widget cancels nothing. Hooks of ui for both would tell.
func (w *window) giveFocus() {
	f := &w.focus
	if f.wanted == nil {
		return
	}
	b := f.wanted
	mu.Lock()
	waits := b.wantFocus > f.turn
	if !waits {
		b.wantFocus = 0
	}
	mu.Unlock()
	if waits {
		f.element.Focus()
		if !f.element.Focused() {
			return
		}
		f.holder = nil // it has the focus anew, if it had it already
		w.focusCame(b)
	}
	f.wanted, f.element = nil, ui.Element{}
}
