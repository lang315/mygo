package ui

// FillViewport makes an element that scrolls vertically, as ScrollView, lay
// its content out at least as high as itself, as Android's fillViewport: what
// grows (style.Grow) or sits at the end of a short page still takes the room,
// and a page taller than the room scrolls.
//
//	ui.ScrollView().FillViewport().Style(s.Grow(1)).Children(func() {
//		ui.Column().Style(s.Grow(1)).Children(page)
//	})
func (el Element) FillViewport() Element {
	if el.node() != 0 {
		// Beside the element's widget, as a Split's, which lays it out.
		if x := el.c.e.x(el.id); x.fill == nil {
			x.fill = &viewportFill{}
		}
		el.Relayout()
	}
	return el
}

// viewportFill is FillViewport's: the height of the element's content at
// a width, as last measured.
type viewportFill struct {
	cw, h float32
	ok    bool
}

// fillsView reports whether the children of id, which scrolls vertically
// and fills its viewport, share its content box of iw by ih, as those of
// one that does not scroll: whether their content fits it. It measures
// the content again only when what is inside id changed (changed) or iw
// did.
func (e *engine) fillsView(id nodeID, f *viewportFill, iw, ih float32, changed bool) bool {
	if ih >= inf {
		return false
	}
	if changed || !f.ok || f.cw != iw {
		f.cw, f.h, f.ok = iw, e.contentHeight(id, e.style(id), iw), true
	}
	return f.h <= ih
}
