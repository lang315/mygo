package ui

import "github.com/egoist/mygo/style"

// Input returns the field's text input, after the chips: to take its pastes
// (OnPaste), or to know of its focus.
func (t *TokenFieldElement) Input() *TextInputElement { return t.input }

// ListAll has the field list its suggestions as a combo box lists its options:
// Down in the empty input shows every one not already a token, none highlighted
// until the next Down, until the list closes or the user types; Up goes to the
// first when none is highlighted; and the list is as wide as the field. Without
// it, they show only for what is typed.
func (t *TokenFieldElement) ListAll() *TokenFieldElement {
	t.cb.lists = true
	return t
}

// AddTogether has the tokens that one text adds, typed or pasted with commas
// between them, run OnChange once, with all of them in. Without it, it runs for
// each.
func (t *TokenFieldElement) AddTogether() *TokenFieldElement {
	t.together = true
	return t
}

// listsAll has the options show for a Down in the empty input (ListAll), and
// not for another key, or with a text.
func (cb *ComboboxParts) listsAll(dir int) {
	cb.listing, cb.start = dir > 0 && cb.text.Peek() == "", 0
}

// fitPanel makes panel as wide as what it is anchored to, at least as wide as a
// menu (ListAll, AutocompleteOptions.MatchWidth).
func (cb *ComboboxParts) fitPanel(panel Element) {
	if cb.lists || cb.wide {
		panel.baseStyle(style.MinWidth(max(cb.e.n(cb.l.anchor).w, 160)))
	}
}
