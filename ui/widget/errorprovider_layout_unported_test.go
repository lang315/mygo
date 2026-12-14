//go:build widget_unported

package widget

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Showing the mark moves nothing, in a row, a scroll panel and right to left,
// and stays inside the control (also when it is clipped).
func TestErrorMarkShiftsNothingAndStaysInsideTheControl(t *testing.T) {
	type cs struct {
		name string
		w, h int
		rtl  bool
		root func() (Control, []Control)
	}
	cases := []cs{
		{"fields", 400, 200, false, func() (Control, []Control) {
			a, e, c := TextBox().SetText("aa"), TextBox().SetText("ERR"), TextBox().SetText("cc")
			return Fields().Row("Name", a).Row("Email", e).Row("Age", c), []Control{e}
		}},
		{"hbox", 400, 100, false, func() (Control, []Control) {
			e := TextBox().SetText("ERR")
			return HBox(8).Add(TextBox().SetText("aa"), e, Button("Go")), []Control{e}
		}},
		{"grid", 400, 200, false, func() (Control, []Control) {
			e := TextBox().SetText("ERR")
			return Grid(4, 4).Attach(TextBox().SetText("a"), 0, 0, 1, 1).Attach(e, 1, 0, 1, 1).Attach(Button("b"), 0, 1, 2, 1), []Control{e}
		}},
		{"scroll-clip", 400, 200, false, func() (Control, []Control) {
			v := VBox(8)
			var es []Control
			for i := 0; i < 12; i++ {
				e := TextBox().SetText(fmt.Sprintf("ERR%02d", i))
				es = append(es, e)
				v.Add(e)
			}
			return VBox(0).Add(ScrollPanel(v).SetSize(400, 100), Button("Below")), es
		}},
		{"right-edge", 300, 80, false, func() (Control, []Control) {
			e := TextBox().SetText("ERR").HExpand()
			return HBox(0).Add(e), []Control{e}
		}},
		{"rtl", 400, 100, true, func() (Control, []Control) {
			e := TextBox().SetText("ERR")
			return HBox(8).Add(TextBox().SetText("aa"), e), []Control{e}
		}},
	}
	for _, k := range cases {
		root, es := k.root()
		tt := NewTester(t, root, k.w, k.h)
		if k.rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		tt.Settle()
		before := pbBounds(tt)
		ep := ErrorProvider()
		for _, e := range es {
			ep.SetError(e, "bad")
		}
		tt.Settle()
		after := pbBounds(tt)
		rs := pbFieldBounds(tt, "ERR")
		out, in := pbRed(tt, rs)
		side := ""
		if k.rtl && len(rs) == 1 {
			r := rs[0]
			_, l := pbRed(tt, []ui.Rect{{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}})
			side = fmt.Sprintf(" leftHalfRed=%d", l)
		}
		_ = side
		if !slices.Equal(before, after) || out != 0 || in == 0 {
			t.Errorf("%s: shift or mark outside", k.name)
		}
	}
}
