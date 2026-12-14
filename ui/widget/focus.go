package widget

import "github.com/egoist/mygo/ui"

// focusTurn counts what moves the keyboard focus, in any window: a Focus, and
// the focus coming to a widget. The later of two has the higher turn. Under mu.
var focusTurn int

func nextFocusTurn() int { focusTurn++; return focusTurn }

// askFocus notes that the widget is to take the focus. Under mu.
func (b *core) askFocus() { b.wantFocus = nextFocusTurn() }

// focusState is where the keyboard focus of a window is among its widgets, on
// the window's thread.
type focusState struct {
	holder ui.Element // the widget's element that has the focus, or had it as it went
	turn   int        // the focusTurn at which the focus last came to a widget
	// wanted waits for the focus, with its element: the last one asked.
	wanted  *core
	element ui.Element
	// back is the element of a widget that went with the focus and shows again,
	// to have it back unless the focus moved after backTurn.
	back     ui.Element
	backTurn int
	giving   bool // giveFocus is moving it
	moved    bool // it moves, and has its turn (leaves)
}

// focusIn is where the focus is to an element: in it, and on itself.
type focusIn struct{ within, self bool }

// followFocus has the window know whether the focus is in e, a widget's element.
func (w *window) followFocus(e ui.Element) {
	f := &w.focus
	ui.Watch(func() focusIn { return focusIn{e.FocusWithin(), e.Focused()} }, func(now, was focusIn) {
		if now.self {
			f.holder = e
		} else if f.holder == e {
			f.holder = ui.Element{}
		}
		if f.giving || !now.self && (was.within || !now.within) {
			return
		}
		// The user moved it, or the program by other means: a Focus before it
		// is past.
		if !f.moved {
			f.take()
		}
	})
}

// take gives a move of the focus its turn.
func (f *focusState) take() {
	mu.Lock()
	defer mu.Unlock()
	f.turn = nextFocusTurn()
}

// leaves takes the turn of a move of the focus as it leaves a widget for
// another element, before the widget's OnFocusOut is posted: a Focus that it
// asks for is the later one, however soon it runs. A widget that loses the
// focus as it hides or goes takes none: nothing moved it.
//
// shortcut: an overlay is in no tree of the window's, so a move into one takes
// its turn after the OnFocusOut was posted. A hook of ui's that says where the
// focus goes would tell.
func (w *window) leaves() {
	f := &w.focus
	if f.giving || !w.c.Root().FocusWithin() {
		return
	}
	f.take()
	f.moved = true
	w.c.Post(func() { f.moved = false })
}

// keepFocus has the widget that goes with the focus on its element, which
// element returns, take it back as it shows again, if none took it meanwhile. A
// widget that has the focus further in, as a Custom of several fields, does not:
// ui does not tell which element has it.
func (b *core) keepFocus(w Control, win *window, element func() ui.Element) {
	f := &win.focus
	keep(w, "focus", func() any {
		if e := element(); e == (ui.Element{}) || f.holder != e {
			return nil
		}
		f.holder = ui.Element{}
		return f.turn
	}, func(turn any) {
		e := element()
		if f.turn != turn || f.holder != (ui.Element{}) || e == (ui.Element{}) || win.c.Root().FocusWithin() {
			return
		}
		f.back, f.backTurn = e, f.turn
	})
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
	if b := f.wanted; b != nil {
		mu.Lock()
		turn := b.wantFocus
		waits := turn > f.turn
		if !waits {
			b.wantFocus = 0
		}
		mu.Unlock()
		given := waits && f.give(f.element)
		if given {
			mu.Lock()
			f.turn, b.wantFocus = turn, 0
			mu.Unlock()
		}
		if given || !waits {
			f.wanted, f.element = nil, ui.Element{}
		}
	}
	// A widget that cannot take the focus yet goes on waiting, and keeps no
	// other from having its own back meanwhile.
	if f.back != (ui.Element{}) && (f.turn != f.backTurn || w.c.Root().FocusWithin() || f.give(f.back)) {
		f.back = ui.Element{}
	}
}

// give moves the focus to e, and reports whether e took it.
func (f *focusState) give(e ui.Element) bool {
	func() {
		f.giving = true
		defer func() { f.giving = false }() // also where a handler panics
		e.Focus()
		ui.Flush() // followFocus hears of it
	}()
	if !e.Focused() {
		return false
	}
	f.holder = e
	return true
}
