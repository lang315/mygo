package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A button with no text is named by its tooltip even when its PNG icon is
// no image, so it still has a name.
func TestButtonWithBadPNGNamedByTooltipUnported(t *testing.T) {
	junk := []byte("no image")
	tt := NewTester(t, VBox(0).Add(
		ToolStrip(ToolButton("").SetIconPNG(junk).SetTooltip("Erase")),
	), 0, 0)
	tt.Find(ByRole(ui.RoleButton).Label("Erase"))
}

// A PNG icon draws in its own colors, not the text's, at 1× and 2×.
func TestToolButtonPNGIconDrawsItsColors(t *testing.T) {
	data := twoColorPNG(t, 32)
	for _, w := range []Control{
		ToolStrip(ToolButton("").SetIconPNG(data).SetTooltip("Paint")),
	} {
		for _, scale := range []float32{1, 2} {
			tt := NewTester(t, VBox(0).Add(w), 0, 0)
			tt.SetScale(scale)
			b := tt.Find(ByRole(ui.RoleButton).Label("Paint")).Bounds()
			cx, cy := b.X+b.W/2, b.Y+b.H/2
			img := tt.Image()
			left := img.RGBAAt(int((cx-3)*scale), int(cy*scale))
			right := img.RGBAAt(int((cx+3)*scale), int(cy*scale))
			if !near(left, style.RGB(255, 0, 0)) || !near(right, style.RGB(0, 0, 255)) {
				t.Errorf("scale %v: left of the icon %v, right %v: want red and blue", scale, left, right)
			}
		}
	}
}
