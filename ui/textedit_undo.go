package ui

// restoreByUser is restore for an undo or a redo, which the user made: the
// input's OnChange runs as the text changes, as it does as the user types.
// restore's commit does not see the change, which setText made already.
func (ed *textEdit) restoreByUser(s textSnapshot) {
	was := ed.text
	ed.restore(s)
	if ed.buf == nil && ed.text != was && !ed.ownText {
		ed.e.userChanged(ed.id)
	}
}
