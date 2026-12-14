package ui

// Input returns the field's text input, after the chips: to take its pastes
// (OnPaste), or to know of its focus.
func (t *TokenFieldElement) Input() *TextInputElement { return t.input }

// ListAll has Down in the empty input list every suggestion not already a
// token, as a combo box lists its options, none highlighted until the next
// Down; without it, they show only for what is typed.
func (t *TokenFieldElement) ListAll() *TokenFieldElement {
	t.all, t.cb.listsFirst = true, true
	return t
}
