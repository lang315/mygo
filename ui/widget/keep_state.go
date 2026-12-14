package widget

import (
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
// widget noted as it changed, and returns nil for nothing to keep. restore
// gets that on the window's thread at the next place the widget shows in the
// same window, once all the changes the window was told are done and before it
// draws. Both run without mu and may call ui. Nothing is kept for another
// window, nor from the first of two places while the second still shows.
//
// What is not handed over is lost, as the caret of a text input without the
// focus.

// kept is what save returned, for the window it was kept in.
type kept struct {
	win weak.Pointer[window]
	v   any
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
			b.kept = map[string]kept{}
		}
		b.kept[part] = kept{weak.Make(win), v}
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
		k, ok := a.b.kept[a.part]
		if !ok {
			continue
		}
		delete(a.b.kept, a.part)
		if k.win.Value() == w {
			a.restore(k.v)
		}
	}
}
