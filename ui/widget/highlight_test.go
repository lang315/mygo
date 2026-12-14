package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Without a skin, the option under the pointer of a drop-down and of an
// editable combo fills with the accent, as before the row colors.
func TestComboHighlightKeepsThePlainAccent(t *testing.T) {
	accent := ui.LightTheme().Accent
	for _, editable := range []bool{false, true} {
		c := ComboBox(Option{"a", "Apple"}, Option{"k", "Kale"})
		if editable {
			c.Editable()
		}
		tt := NewTester(t, c, 300, 200)
		if editable {
			focus(tt.Tester, 1)
			tt.Tester.Key(0, ui.KeyDown)
		} else {
			tt.Find(ByRole(ui.RolePopUpButton)).Click()
		}
		tt.Frame()
		r := tt.Find(ByLabel("Kale").Nth(0)).Bounds() // the option, before its text
		tt.MoveTo(r.Center())
		tt.Frame()
		p := tt.Image().RGBAAt(int(r.X+r.W-6), int(r.Y+r.H/2))
		if got := style.RGB(p.R, p.G, p.B); got != accent {
			t.Errorf("editable %v: the option under the pointer fills %v, want the accent %v", editable, got, accent)
		}
	}
}
