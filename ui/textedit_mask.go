package ui

// A TextEdit is an edit of the user in a text input, as OnEdit's fn sees
// it: the runes from Start to End of Text, which may be none (an insertion)
// or all of a selection, are replaced by Insert, which is empty for a
// deletion. Typing, a paste, an input method's commit, Backspace, Delete and
// cut are all edits; offsets count runes.
type TextEdit struct {
	Text       string
	Start, End int
	Insert     string
	// Caret is where the caret was before the edit, which tells Backspace
	// (the range ends at it) from Delete (the range starts at it).
	Caret int
}

// textMask is what OnEdit and CaretLimit gave an input.
type textMask struct {
	edit  func(e TextEdit) (text string, caret int, ok bool)
	limit func(text string) int
}

func (ed *textEdit) masked() *textMask {
	if ed.mask == nil {
		ed.mask = &textMask{}
	}
	return ed.mask
}

// OnEdit has fn rewrite each edit of the user in a text input before it is
// made, as a mask or a format does: fn returns the text the input holds after
// the edit and where the caret goes (in runes), and ok true; with ok false
// the edit is made as it would be without fn. A text that equals the old one
// refuses the edit (OnChange does not run). The result is one step of undo,
// whatever it changed. A text set by the app is not seen. fn runs on the
// main thread as the edit comes: it must be quick and touch no element.
//
//	ui.TextInput(phone).OnEdit(func(e ui.TextEdit) (string, int, bool) {
//		return mask.Apply(e.Text, e.Start, e.End, e.Insert)
//	})
func (t *TextInputElement) OnEdit(fn func(e TextEdit) (text string, caret int, ok bool)) *TextInputElement {
	t.ed.masked().edit = fn
	return t
}

// CaretLimit has fn tell, from the text, the furthest the caret may go while
// nothing is selected, as a mask does so that what is typed finds room: a
// click, the End key or an arrow that would take the caret past it leaves it
// there instead, in runes. A selection is not limited, nor is the caret of
// an edit (see OnEdit). fn runs on the main thread: it must be quick and
// touch no element.
func (t *TextInputElement) CaretLimit(fn func(text string) int) *TextInputElement {
	t.ed.masked().limit = fn
	return t
}

// rewrite makes the edit of kind k of the runes from a to b into s as OnEdit's
// fn has it, and reports whether fn took it.
func (ed *textEdit) rewrite(a, b int, s string, k editKind) bool {
	fn := ed.mask.edit
	if fn == nil {
		return false
	}
	was := ed.whole()
	text, caret, ok := fn(TextEdit{Text: was, Start: a, End: b, Insert: s, Caret: ed.caret})
	if !ok {
		return false
	}
	if text == was {
		ed.changed() // what was composed shows no more
		return true
	}
	ed.historyStep(k)
	ed.replace(0, ed.n(), text)
	ed.edited(max(0, min(caret, ed.n())), k)
	return true
}

// rewrites reports whether OnEdit rewrites the edits: a composition then
// leaves the selection, which its commit replaces as OnEdit has it (a mask
// may refuse it), or which stays as it is cancelled.
func (ed *textEdit) rewrites() bool { return ed.mask != nil && ed.mask.edit != nil }

// commitRange is what a composition's commit replaces: the selection a
// rewriting input kept while it composed (rewrites), else the caret.
func (ed *textEdit) commitRange() (int, int) {
	if ed.rewrites() {
		return ed.sel()
	}
	return ed.caret, ed.caret
}

// limitCaret keeps a caret with nothing selected at CaretLimit's furthest.
func (ed *textEdit) limitCaret() {
	if ed.mask == nil || ed.mask.limit == nil || ed.caret != ed.anchor {
		return
	}
	if to := ed.mask.limit(ed.whole()); ed.caret > to {
		ed.caret, ed.anchor = to, to
	}
}
