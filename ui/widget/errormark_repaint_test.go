package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The mark shows and goes on a control that nothing else draws anew as its
// error comes and goes: a plain box.
func TestTheErrorMarkDrawsOnAPlainControl(t *testing.T) {
	ep := ErrorProvider()
	in := Custom(func(*ui.Context) ui.Element {
		return ui.Box().Style(style.Width(200), style.Height(30))
	})
	tt := NewTester(t, VBox(8).Add(in), 400, 200)
	all := ui.Rect{W: 400, H: 200}
	for round := range 2 {
		ep.SetError(in, "bad")
		tt.Settle()
		if redPixels(tt, all) == 0 {
			t.Errorf("round %d: no mark with the error", round)
		}
		ep.SetError(in, "")
		tt.Settle()
		if n := redPixels(tt, all); n != 0 {
			t.Errorf("round %d: %d red pixels without the error", round, n)
		}
	}
}
