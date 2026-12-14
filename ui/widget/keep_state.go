package widget

import (
	"slices"
	"weak"

	"github.com/egoist/mygo/ui"
)

// What a widget keeps while no window shows it.
//
// ui keeps the state of an element (its focus, caret, selection, scroll offset,
// which tab is open) for as long as the element is there, and an element goes
// with the box it is in: a widget the program removes and adds again, or moves
// to another box, gets a new one. Hiding a widget, and packing it anew, keep the
// element (see boxRow).
//
// The core hands over where the focus is in the widget (keepFocus), and with it
// the caret, the selection and the history of edits of the text input that has
// it, while its text stays the same. A family whose elements hold other state
// hands it over with keep, called by its build with a name of its own for each
// part:
//
//	in := ui.TextInput(t.text)
//	keep(t, "caret", func() any { a, b := in.TextSelection(); return [2]int{a, b} },
//		func(v any) { s := v.([2]int); in.SetTextSelection(s[0], s[1]) })
//
// save runs as the element goes: ui took it out of the tree already, so save
// reads what outlives it, as an editor's selection or a signal, or what the
// widget noted as it changed, and returns nil for nothing to keep. restore gets
// that on the window's thread at the next place the widget shows in the same
// window, once all the changes the window was told are done and before it
// draws: what was kept in a window waits there while the widget shows in
// another, and a window that closes forgets all of it. Both run without mu and
// may call ui. Nothing is kept for another window, nor from the first of two
// places while the second still shows.
//
// What is not handed over is lost, as the caret of a text input without the
// focus.

// kept is what save returned, for the window it was kept in, which empties it
// as it closes: what is kept, as an editor with its text and the place of the
// focus, holds on to all of the window, and the widget may live on.
type kept struct {
	b   *core
	key keptKey
	v   any
}

// keptKey is what a widget keeps by: the part, and the window it was kept in.
type keptKey struct {
	part string
	win  weak.Pointer[window]
}

// keeps notes k, for the window to empty as it closes. It holds k weakly: a
// widget the program dropped takes what it kept with it.
func (w *window) keeps(k *kept) {
	if len(w.kept) == cap(w.kept) { // as holders: what went makes room first
		left := slices.DeleteFunc(w.kept, func(k weak.Pointer[kept]) bool { return k.Value() == nil })
		w.kept = slices.Grow(left, len(left)+1)
	}
	w.kept = append(w.kept, weak.Make(k))
}

// forget empties what the window's widgets kept, as it closes, and takes it
// from them.
func (w *window) forget() {
	for _, k := range w.kept {
		if k := k.Value(); k != nil {
			if k.b.kept[k.key] == k {
				delete(k.b.kept, k.key)
			}
			k.v = nil
		}
	}
	w.kept = nil
}

// arrival is a part of a widget that shows anew, to get what was kept of it.
type arrival struct {
	b       *core
	part    string
	restore func(any)
}

// keep hands the part of the state of w's element, being built, over to the
// next one (see above).
func keep(w Control, part string, save func() any, restore func(any)) {
	b, win := w.base(), windowOf(ui.Current())
	if win.measuring {
		return
	}
	a := &arrival{b, part, restore}
	if win.arrivals = append(win.arrivals, a); len(win.arrivals) == 1 {
		locked(win.mark)
	}
	ui.OnCleanup(func() {
		a.b = nil // gone before it got anything
		v := save()
		if v == nil {
			return
		}
		if b.kept == nil {
			b.kept = map[keptKey]*kept{}
		}
		k := &kept{b, keptKey{part, weak.Make(win)}, v}
		b.kept[k.key] = k
		win.keeps(k)
	})
}

// restoreKept gives the widgets that show anew what was kept of them.
func (w *window) restoreKept() {
	arrivals := w.arrivals
	w.arrivals = nil
	for _, a := range arrivals {
		if a.b == nil {
			continue
		}
		key := keptKey{a.part, weak.Make(w)}
		k, ok := a.b.kept[key]
		if !ok {
			continue
		}
		delete(a.b.kept, key)
		a.restore(k.v)
	}
}
