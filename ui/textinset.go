package ui

// TextInsetEnd keeps the text of a single-line input v DIPs short of its end
// (the right, the left right to left): the text is clipped and scrolls before
// it, as if the box were narrower there, for something drawn over that end
// (Element.DrawOver). The element's size does not change: the room is not
// asked of its container.
func (t *TextInputElement) TextInsetEnd(v float32) *TextInputElement {
	if v = max(v, 0); t.ed.insetEnd != v {
		t.ed.insetEnd = v
		t.ed.e.mark(t.ed.id, dirtyPaint)
	}
	return t
}

// insetBox takes TextInsetEnd's room from the content box, at x0 and w wide,
// and from the clip of the text.
func (ed *textEdit) insetBox(x0, w float32, clip Rect) (float32, float32, Rect) {
	in := min(ed.insetEnd, w)
	if in <= 0 || ed.multi {
		return x0, w, clip
	}
	if ed.rtl {
		x0 += in
		clip.X += in
	}
	clip.W = max(clip.W-in, 0)
	return x0, w - in, clip
}
