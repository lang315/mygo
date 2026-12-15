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
		{"ListViewDetails", func() widget.Control {
			return widget.ListView(func(r *lookRow) string { return r.ID },
				widget.Column[lookRow]{Title: "Name", Text: func(r *lookRow) string { return r.Name }}).
				SetView(widget.ViewDetails).SetRows([]lookRow{{"1", "Ada"}}).SetSize(0, 200)
		}, rose600, roleBox(ui.RoleColumnHeader)},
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

// The control's own methods win over its Apply'd styles, which win over its
// look; StripStyle wins over the TabStrip look, and the ToolStrip look over
// the skin's own Chrome.
func TestLooksPrecedenceUnported(t *testing.T) {
	s := Calm.WithLooks(Looks{Button: "bg-red-600", TabStrip: "bg-cyan-600", ToolStrip: "bg-indigo-600"})
	for _, dark := range []bool{false, true} {
		t.Run(appearance(dark), func(t *testing.T) {
			accent := Calm.Tokens(dark).Accent.Base
			applied := widget.Button("Applied").Apply(widget.NewStyle().Background(widget.RoleAccent))
			own := widget.Button("Own").Apply(widget.NewStyle().Background(widget.RoleAccent)).Background(style.Hex("#123456"))
			strip := widget.TabControl().AddPage("One", widget.Label("one")).
				StripStyle(widget.NewStyle().Background(widget.Hex("#345678")))
			tools := widget.ToolStrip(widget.ToolButton("Tool"))
			tt := showSkin(t, widget.VBox(8).Add(applied, own, strip, tools), 600, 400, s, dark, 1)
			at := func(r ui.Rect) style.Color { return colorAt(tt.Image(), int(r.X)+3, int(r.Y+r.H/2)) }
			if got := at(tt.Find(widget.ByLabel("Applied")).Bounds()); got != accent {
				t.Errorf("an Apply'd accent under a red look paints %v, want the accent %v", got, accent)
			}
			if got := at(tt.Find(widget.ByLabel("Own")).Bounds()); got != style.Hex("#123456") {
				t.Errorf("the button's own Background paints %v, want #123456", got)
			}
			tab := nodeOf(t, tt, ui.RoleTab, "One")
			if got := colorAt(tt.Image(), 500, int(tab.Y+tab.H/2)); got != style.Hex("#345678") {
				t.Errorf("the strip past its tab paints %v, want StripStyle's #345678", got)
			}
			bar := nodeOf(t, tt, ui.RoleToolbar, "")
			if got := colorAt(tt.Image(), int(bar.X+bar.W)-4, int(bar.Y+bar.H/2)); got != indigo600 {
				t.Errorf("the tool strip paints %v, want the look's %v over the skin's Chrome %v", got, indigo600, Calm.Tokens(dark).Chrome)
			}
		})
	}
}
