//go:build widget_unported

package skin

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// Each kind's control paints its look's color, light and dark: the seven
// inputs typed into the Field's, the open tab the TabHeader's selected:
// color and the others its own, the column header the GridHeader's.
func TestLooksReachEveryKindUnported(t *testing.T) {
	whole := ui.Rect{W: 600, H: 400}
	cases := []struct {
		name  string
		make  func() widget.Control
		color style.Color
		// boxes, when set, are where the look must cover half the area.
		boxes func(*testing.T, *widget.Tester) []ui.Rect
	}{
		{"ToolButton", func() widget.Control { return widget.ToolStrip(widget.ToolButton("Tool")) }, orange600, roleBox(ui.RoleButton)},
		{"MaskedTextBox", func() widget.Control { return widget.MaskedTextBox("000-0000") }, amber600, roleBox(ui.RoleTextField)},
		{"DomainUpDown", func() widget.Control { return widget.DomainUpDown("One", "Two") }, amber600, domainBox},
		{"DateTimePicker", func() widget.Control { return widget.DateTimePicker() }, amber600, dateTimeBoxes},
		{"ToolStrip", func() widget.Control { return widget.ToolStrip(widget.ToolButton("Tool")) }, indigo600, nil},
		{"StatusStrip", func() widget.Control { return widget.StatusStrip(widget.StatusLabel("Ready")) }, violet600, nil},
	}
	for _, c := range cases {
		for _, dark := range []bool{false, true} {
			t.Run(c.name+"-"+appearance(dark), func(t *testing.T) {
				tt := showSkin(t, widget.VBox(8).Add(c.make()), 600, 400, looksSentinel(), dark, 1)
				if n := countColor(tt, whole, c.color); n < leastLook {
					t.Errorf("%d pixels of the look's %v, want at least %d", n, c.color, leastLook)
				}
				if c.boxes != nil {
					for _, r := range c.boxes(t, tt) {
						if n, want := countColor(tt, r, c.color), int(r.W*r.H)/2; n < want {
							t.Errorf("the box %v has %d pixels of the look's %v, want at least half, %d", r, n, c.color, want)
						}
					}
				}
				Use(Calm)
				tt.Frame()
				if n := countColor(tt, whole, c.color); n != 0 {
					t.Errorf("under Calm, %d pixels of the look's %v: the test sees no change", n, c.color)
				}
			})
		}
	}
}
