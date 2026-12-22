package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A click on a toggle that a setter changed since the last frame turns the
// setter's value, and runs OnChange.
func TestAClickTurnsTheValueASetterJustSet(t *testing.T) {
	tg, cb, sw, g := Toggle("T"), CheckBox("C"), Switch(), CheckBoxGroup(false, Option{"g", "G"})
	for _, c := range []struct {
		name  string
		w     Control
		role  ui.AccessRole
		set   func()
		on    func() bool
		watch func(func())
	}{
		{"Toggle", tg, ui.RoleToggleButton, func() { tg.SetActive(true) }, tg.Active, func(f func()) { tg.OnChange(f) }},
		{"CheckBox", cb, ui.RoleCheckBox, func() { cb.SetChecked(true) }, cb.Checked, func(f func()) { cb.OnChange(f) }},
		{"Switch", sw, ui.RoleSwitch, func() { sw.SetOn(true) }, sw.On, func(f func()) { sw.OnChange(f) }},
		{"CheckBoxGroup", g, ui.RoleCheckBox, func() { g.SetValues("g") }, func() bool { return len(g.Values()) > 0 }, func(f func()) { g.OnChange(f) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			var seen []bool
			c.watch(func() { seen = append(seen, c.on()) })
			tt := tester(t, HBox(0).Add(c.w))
			at := ui.Point{}
			for _, n := range tt.AccessAll() {
				if n.Role == c.role {
					at = ui.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2}
				}
			}
			click := func() { tt.ClickAt(at); tt.Frame(); Update(func() {}) }
			c.set() // no frame between
			click()
			if c.on() || !slices.Equal(seen, []bool{false}) {
				t.Fatalf("on %v, OnChange saw %v; want off, told once", c.on(), seen)
			}
			click() // and what shows is in step again
			if !c.on() || !slices.Equal(seen, []bool{false, true}) {
				t.Fatalf("the next click: on %v, OnChange saw %v; want on", c.on(), seen)
			}
		})
	}
}
