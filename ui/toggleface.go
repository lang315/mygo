package ui

import "github.com/egoist/mygo/style"

// ToggleFace is Toggle without its Checked style: it looks as the button it is,
// pressed or not, until the app's style says how it shows that it is on. In a
// Toggle that style shows over what the app sets for every state, a background
// as a hover's.
func ToggleFace(on *Signal[bool], label string) Element {
	el := toggleBase(cur(), on).baseStyle(*looks(&toggleFaceMade, func() *style.Attr {
		a := style.Of(buttonStyle.get(), style.NoShrink(true), style.NoWrap(true))
		return &a
	}))
	if label != "" {
		el.Label(label).Children(func() { Text(label) })
	}
	return el
}

var toggleFaceMade *style.Attr
