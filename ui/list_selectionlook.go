package ui

import "github.com/egoist/mygo/style"

// SelectionLook styles the rows chosen while the list has the focus with
// look, over the accent, as a skin's color that a style.Dynamic follows
// as the theme changes; those of a list without the focus keep the
// theme's gray. Set it before the list shows.
func (l *ListElement[T, K]) SelectionLook(look ...style.Attr) *ListElement[T, K] {
	l.selLook = look
	l.setRowStyle(l.rowStyle)
	return l
}

// KeepLookInactive keeps the rows chosen in their look with the focus while
// the window, without the keyboard, took the focus from the list, until it
// goes elsewhere: as the fork's lists, an inactive window's list that had
// the focus does not turn gray. Set it before the list shows.
func (l *ListElement[T, K]) KeepLookInactive() *ListElement[T, K] {
	l.away = true
	return l
}
