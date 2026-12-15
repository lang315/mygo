package skin

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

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
