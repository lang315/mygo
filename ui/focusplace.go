package ui

import "slices"

// FocusPlace is where the keyboard focus was in an element that goes, with
// the caret, the selection and the history of edits of the text input that had
// it, for an element made in its place later or elsewhere: ui.Dynamic keeps
// them in what it makes anew, and a For in a row it moves, but an element taken
// out of one box and made again in another is a new one. Take it as the element
// goes, and look it up in the new one:
//
//	place := field.FocusPlace()
//	ui.OnCleanup(func() { had = place.Take() })
//	...
//	if had {
//		place.In(again).Focus()
//	}
type FocusPlace struct {
	el Element
	// steps lead from the element to the one with the focus, by its index
	// among the children at each level; widget is that one's, as the editor of
	// a text input.
	steps  []int
	widget any
	taken  bool
}

// lastFocus is the element that had the focus last, also once it went: what
// takes it out of the tree clears the engine's before its cleanups run.
type lastFocus struct {
	id  nodeID
	gen uint32
}

// FocusPlace follows where the focus is, for Take.
func (el Element) FocusPlace() *FocusPlace {
	if el.node() != 0 {
		e := el.c.e
		if st := e.more(); st.lastFocus == nil {
			last := &lastFocus{}
			set := func(_, to nodeID) {
				if *last = (lastFocus{}); to != 0 {
					*last = lastFocus{to, e.n(to).gen}
				}
			}
			set(0, e.focused)
			st.lastFocus = last
			e.focusMoved = append(e.focusMoved, set)
		}
	}
	return &FocusPlace{el: el}
}

// Take notes where the focus is in the element, and reports whether it is
// there: on it, or inside it but for the overlays opened from it. It is for a
// cleanup of what made the element (OnCleanup), as ui took the element out of
// the tree already, and any time before; later than the frame in which the
// element goes, it reports false.
func (p *FocusPlace) Take() bool {
	p.steps, p.widget, p.taken = nil, nil, false
	if p.el.c == nil {
		return false
	}
	e := p.el.c.e
	st := e.more()
	if st.lastFocus == nil {
		return false
	}
	// What went this frame keeps its links and its marks until the frame ends:
	// neither node may be used for another element by then.
	id := st.lastFocus.id
	if id == 0 || int(id) >= len(e.nodes) || e.n(id).gen != st.lastFocus.gen ||
		int(p.el.id) >= len(e.nodes) || e.n(p.el.id).gen != p.el.gen || !e.within(id, p.el.id) {
		return false
	}
	for k := id; k != p.el.id; k = e.n(k).parent {
		i := 0
		for s := e.n(e.n(k).parent).first; s != k && s != 0; s = e.n(s).next {
			// One removed alone is in no list any more: those marked so went
			// with the element.
			if e.n(s).flags&flagExiting == 0 {
				i++
			}
		}
		p.steps = append(p.steps, i)
	}
	slices.Reverse(p.steps)
	if x := e.ext[id]; x != nil {
		p.widget = x.widget
	}
	p.taken = true
	return true
}

// In returns the element in the same place of el, to give it the focus
// (Element.Focus); a text input has the caret, the selection and the history of
// edits of the one Take found by then, if it edits the same value and its text
// did not change. It returns a zero Element if Take found none, or if there is
// nothing in el that takes the focus in that place, as in a list that did not
// lay out its rows yet.
func (p *FocusPlace) In(el Element) Element {
	id := el.node()
	if !p.taken || id == 0 {
		return Element{}
	}
	e := el.c.e
	path, ok := e.pathOf(id)
	if !ok {
		return Element{}
	}
	path.steps = append(path.steps, p.steps...)
	n := e.at(path)
	if n == 0 || e.n(n).flags&(flagFocusable|flagTextInput) == 0 {
		return Element{}
	}
	if x := e.ext[n]; x != nil && p.widget != nil {
		if c, ok := x.widget.(editCarrier); ok {
			c.carry(p.widget)
		}
	}
	return Element{el.c, n, e.n(n).gen}
}
