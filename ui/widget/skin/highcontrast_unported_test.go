//go:build widget_unported

package skin

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// A Button, a TextBox and a GroupBox each draw a 2 px border in the border
// color, light and dark: the bottom edge's two rows are it, the row above
// is not.
func TestHighContrastBorders(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(appearance(dark), func(t *testing.T) {
			tk := HighContrast.Tokens(dark)
			w := widget.VBox(12).Add(widget.Button("OK"), widget.TextBox().SetAccessibleName("box"),
				widget.GroupBox("Group").Add(widget.Label("inside")).SetSize(0, 80))
			tt := showSkin(t, w, 300, 300, HighContrast, dark, 1)
			img := tt.Image()
			// The group box's frame is no node: it is the 80 DIPs under the
			// TextBox and the gap of 12.
			box := tt.Find(widget.ByLabel("box")).Bounds()
			group := ui.Rect{X: box.X, Y: box.Y + box.H + 12, W: box.W, H: 80}
			for _, c := range []struct {
				name   string
				r      ui.Rect
				border style.Color
			}{
				{"Button", tt.Find(widget.ByLabel("OK")).Bounds(), tk.ButtonBorder},
				{"TextBox", tt.Find(widget.ByLabel("box")).Bounds(), tk.ControlBorder},
				{"GroupBox", group, tk.BorderStrong},
			} {
				x, bottom := int(c.r.X+c.r.W/2), int(c.r.Y+c.r.H)-1
				for i, want := range []bool{true, true, false} {
					got := colorAt(img, x, bottom-i)
					if (dist(got, c.border) <= 3) != want {
						t.Errorf("%s: row %d above its bottom edge is %v; the border %v there: %v", c.name, i, got, c.border, want)
					}
				}
			}
		})
	}
}
