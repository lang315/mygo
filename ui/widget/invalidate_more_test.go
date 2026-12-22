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
