package widget

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// focusTurn counts what moves the keyboard focus, in any window: a Focus, and
// the focus coming to a widget. The later of two has the higher turn. Under mu.
var focusTurn int

func nextFocusTurn() int { focusTurn++; return focusTurn }

// askFocus notes that the widget is to take the focus. Under mu.
func (b *core) askFocus() { b.wantFocus = nextFocusTurn() }

// focusState is where the keyboard focus of a window is among its widgets, on
// the window's thread.
type focusState struct {
	turn int // the focusTurn at which the focus last came to a widget
	// wanted waits for the focus: the last one asked.
	wanted *core
	// back is the element of a widget that went with the focus and shows again,
	// to have it back unless the focus moved after backTurn.
	back     ui.Element
	backTurn int
	// backIn, for a widget that hid with the focus, finds in back what had it,
	// which back may have made anew meanwhile; nil for back itself.
	backIn *ui.FocusPlace
	// tabs is the TabControl whose strip is made anew, from the cleanup of the
	// one that had the focus until ui gives it to the new one.
	tabs   *TabControlWidget
	giving bool // giveFocus is moving it
	moved  bool // it moves, and has its turn (leaves)
}

// focusIn is where the focus is to an element: in it, and on itself.
type focusIn struct{ within, self bool }

// takesFocus says, in the widget's build, that field, inside its element, is
// what takes the focus for it: the text of a number, in its box.
func (b *core) takesFocus(field ui.Element) {
	mu.Lock()
	defer mu.Unlock()
	b.views[ui.Current()].field = field
}

// takesFocusAt is takesFocus for group, whose elements take the focus and not
// itself, as a strip of tabs: at says which is to take it now.
func (b *core) takesFocusAt(group ui.Element, at func() ui.Element) {
	mu.Lock()
	defer mu.Unlock()
	p := b.views[ui.Current()]
	p.field, p.focusAt = group, at
}

// followFocus has the window know whether the focus is in e, the element of the
// widget at one of its places, for as long as it is there.
func (p *place) followFocus(e ui.Element) {
	p.at = append(p.at, e)
	ui.OnCleanup(func() { p.at = slices.DeleteFunc(p.at, func(o ui.Element) bool { return o == e }) })
	f := &p.win.focus
	ui.Watch(func() focusIn { return focusIn{e.FocusWithin(), e.Focused()} }, func(now, was focusIn) {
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

// hadFocus is what a widget that went with the focus keeps of it.
type hadFocus struct {
	place *ui.FocusPlace
	turn  int
}

// keepFocus has the widget that goes with the focus, on its element or further
// in, as a Custom of several fields, take it back in the same place as it shows
// again, in this window or another, if none took it there meanwhile; a text input goes on with its caret, its
// selection and its history of edits. made returns the widget's element and
// what follows the focus in it.
func (b *core) keepFocus(w Control, win *window, made func() (ui.Element, *ui.FocusPlace)) {
	f := &win.focus
	keep(w, "focus", func() any {
		if _, place := made(); place != nil && place.Take() {
			return hadFocus{place, f.turn}
		}
		return nil
	}, func(v any) {
		el, _ := made()
		had := v.(hadFocus)
		e := had.place.In(el)
		if e == (ui.Element{}) {
			e = el // what was inside is no more, or is not laid out yet
		}
		if f.turn <= had.turn && e != (ui.Element{}) && !win.c.Root().FocusWithin() {
			f.turn = had.turn // from another window too
			f.back, f.backTurn, f.backIn = e, f.turn, nil
		}
	})
}

// hides keeps the focus in e, which hides, for e to have it back as it shows
// again, unless the focus moved meanwhile, as the fork's ui kept a hidden
// element's focus.
func (w *window) hides(e ui.Element) {
	f := &w.focus
	if !e.FocusWithin() {
		return
	}
	if place := e.FocusPlace(); place.Take() {
		f.back, f.backTurn, f.backIn = e, f.turn, place
	}
}

// want has b take the focus once all that the window was told is done,
// unless what moved the focus came later.
func (w *window) want(b *core) {
	locked(func() {
		f := &w.focus
		if o := f.wanted; o != nil && o != b {
			if o.wantFocus > b.wantFocus {
				b.wantFocus = 0
				return
			}
			o.wantFocus = 0
		}
		f.wanted = b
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
		p := b.views[w.c]
		off := b.disabled || b.disabledBy != nil && b.disabledBy() || b.isHidden()
		mu.Unlock()
		// Any of its places will do, the last first.
		given := false
		if waits && p != nil {
			for _, e := range slices.Backward(slices.Clone(p.at)) {
				if p.focusAt != nil {
					e = p.focusAt()
				}
				if given = f.give(e); given {
					break
				}
			}
		}
		if given {
			mu.Lock()
			f.turn, b.wantFocus = turn, 0
			mu.Unlock()
		}
		if given || !waits {
			f.wanted = nil
		} else if p != nil && p.stripped && len(p.at) > 0 && !off && w.c.Root().FocusWithin() {
			// Shown and enabled, but in its strip's overflow menu: the focus
			// leaves what had it, as the fork's went to it unseen, and keys go
			// nowhere until it shows.
			w.c.ClearFocus()
		}
	}
	// A widget that cannot take the focus yet goes on waiting, and keeps no
	// other from having its own back meanwhile.
	if f.back != (ui.Element{}) {
		to := f.back
		if f.backIn != nil {
			to = f.backIn.In(f.back) // zero while what had it is not made again
		}
		if f.turn != f.backTurn || w.c.Root().FocusWithin() || to != (ui.Element{}) && f.give(to) {
			f.back, f.backIn = ui.Element{}, nil
		}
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
	return e.Focused()
}
