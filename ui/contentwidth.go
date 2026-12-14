package ui

// ContentWidth has the input ask its container for v DIPs of text, besides its
// padding and border, where nothing gives it a width: in a row, or at the end
// of a cell. It asks for none by default, and is as wide as its MinWidth there.
// It gives way where there is less room, down to its MinWidth.
func (t *TextInputElement) ContentWidth(v float32) *TextInputElement {
	t.ed.setContentWidth(v)
	return t
}

// ContentWidth is TextInputElement.ContentWidth, for a text area.
func (t *TextAreaElement) ContentWidth(v float32) *TextAreaElement {
	t.ed.setContentWidth(v)
	return t
}

func (ed *textEdit) setContentWidth(v float32) {
	if v = max(v, 0); ed.contentW != v {
		ed.contentW = v
		ed.e.mark(ed.id, dirtyLayout)
	}
}
