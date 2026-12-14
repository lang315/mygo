//go:build widget_unported

package widget

import (
	"testing"
)

func TestGlobalChangeRedrawsEveryShownWindow(t *testing.T) {
	_, wa := showFrame(t, Label("a"))
	_, wb := showFrame(t, Label("b"))
	redrawn := recordInvalidations(t)
	Change(func() {})
	wantRedrawn(t, redrawn(), wa, wb)
}

// A widget hidden in a Grid's cell when its window first draws still tells
// the window when it shows, as one in a box does.
func TestShowingAGridWidgetHiddenFromTheStartRedrawsItsWindow(t *testing.T) {
	l := Label("error").SetVisible(false)
	_, w := showFrame(t, Grid(0, 0).Attach(Label("shown"), 0, 0, 1, 1).Attach(l, 1, 0, 1, 1))
	redrawn := recordInvalidations(t)
	l.SetVisible(true)
	wantRedrawn(t, redrawn(), w)
}
