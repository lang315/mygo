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
		el.c.e.x(el.id).widget = viewportFill{el.c.e, el.id}
		el.Relayout()
	}
	return el
}

// viewFiller is a widget that says, of an element that scrolls vertically,
// whether its children share its content box of iw by ih, as those of one that
// does not scroll.
type viewFiller interface {
	fillsView(iw, ih float32) bool
}

// viewportFill is FillViewport's.
type viewportFill struct {
	e  *engine
	id nodeID
}

func (v viewportFill) fillsView(iw, ih float32) bool {
	return ih < inf && v.e.contentHeight(v.id, v.e.style(v.id), iw) <= ih
}
