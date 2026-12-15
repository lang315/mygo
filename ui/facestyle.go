package ui

import "github.com/egoist/mygo/style"

// FaceStyle styles what a Checkbox or a Radio draws its mark in, or the track
// of a Switch, which el is, apart from its label: their size, for a design of
// your own. It styles nothing in an element that holds nothing.
func (el Element) FaceStyle(attrs ...style.Attr) Element {
	if id := el.node(); id != 0 {
		if face := el.c.e.n(id).first; face != 0 {
			(Element{c: el.c, id: face, gen: el.c.e.n(face).gen}).Style(attrs...)
		}
	}
	return el
}
