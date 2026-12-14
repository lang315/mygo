package widget

import (
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// skinTestTokens are tokens with Calm's sizes and colors far from the plain
// themes' and from each other, which near tells apart: Calm's own chrome
// and hover are 1 apart, and its card shadow 4 % black.
func skinTestTokens() *skinhook.Tokens {
	return &skinhook.Tokens{
		Chrome:         style.Hex("#ffd54f"),
		Background:     style.Hex("#ffffff"),
		Surface:        style.Hex("#ffffff"),
		Border:         style.Hex("#e91e63"),
		BorderStrong:   style.Hex("#3f51b5"),
		Text:           style.Hex("#202020"),
		SurfaceHover:   style.Hex("#4dd0e1"),
		SurfacePressed: style.Hex("#ff8a65"),
		CardShadow:     skinhook.Shadow{Y: 6, Blur: 2, Color: style.RGBA(0, 0, 0, 0.6)},

		ControlHeight: 36, RowHeight: 30, HeaderHeight: 30, TabHeight: 40,
		MenuBarStripHeight: 34, MenuBarItemHeight: 28, RadiusControl: 6, RadiusCard: 10,
		ToolbarPadTop: 10, ToolbarPadBottom: 12, ToolbarGap: 10, ToolbarGroupGap: 12,
		Icon: 16, ToolbarIcon: 17, CheckSize: 15, SwitchWidth: 40, SwitchHeight: 22,
		Caption: skinhook.Type{Size: 11, Weight: 400}, Label: skinhook.Type{Size: 12, Weight: 600},
		Heading: skinhook.Type{Size: 15, Weight: 600}, Title: skinhook.Type{Size: 20, Weight: 600},
	}
}

// useSkin turns on the test tokens, in the hook and in the default themes as
// skin.Use does, until the test ends.
func useSkin(t *testing.T) *skinhook.Tokens {
	t.Helper()
	tk := skinTestTokens()
	th := ui.LightTheme()
	th.Background, th.Surface, th.Border, th.Text = tk.Background, tk.Surface, tk.Border, tk.Text
	skinhook.Set(tk, tk)
	skinhook.SetThemes(th, th)
	skinhook.Changed()
	t.Cleanup(offSkin)
	return tk
}

// offSkin turns the test tokens off.
func offSkin() {
	skinhook.Set(nil, nil)
	skinhook.SetThemes(nil, nil)
	skinhook.Changed()
}

// space is the plain theme's Space(n).
func space(n float32) float32 { return ui.LightTheme().Space(n) }

func sameSize(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }

func skinPx(tt *ui.Tester, x, y float32) color.RGBA { return tt.Image().RGBAAt(int(x), int(y)) }

// lineOf is the height of a line of text at the text size scale, on this
// platform: a label's.
func lineOf(t *testing.T, scale float32) float32 {
	t.Helper()
	tt := tester(t, Label("Xy"))
	tt.SetPreferences(ui.Preferences{TextScale: scale})
	tt.Frame()
	return find(t, tt, "Xy").H
}

// darkRows returns the first and the last pixel row of box holding a dark
// pixel: the ink of its text.
func darkRows(tt *ui.Tester, box ui.Rect) (first, last int) {
	first, last = -1, -1
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X); x < int(box.X+box.W); x++ {
			if c := tt.Image().RGBAAt(x, y); int(c.R)+int(c.G)+int(c.B) < 300 {
				if first < 0 {
					first = y
				}
				last = y
				break
			}
		}
	}
	return first, last
}

// labeled returns the node labeled label, whatever its role.
func labeled(t *testing.T, tt *ui.Tester, label string) TestNode {
	t.Helper()
	for _, n := range nodesOf(tt) {
		if n.Label == label {
			return n
		}
	}
	t.Fatalf("no node labeled %q", label)
	return TestNode{}
}

// skinIcon is a square icon whose ink fills its box.
var skinIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`))

// iconHeights returns how high the SVG and the PNG icons of skinToolForm
// are, by their ink: the text's color, and red.
func iconHeights(t *testing.T, tt *ui.Tester, text style.Color) (svg, png int) {
	t.Helper()
	return inkHeight(tt, nodeOf(t, tt, ui.RoleButton, "Icon").Bounds, text), inkHeight(tt, nodeOf(t, tt, ui.RoleButton, "Picture").Bounds, style.RGB(255, 0, 0))
}

// iconButtonWidths returns the widths of skinToolForm's icon-only buttons:
// their padding, which Spacing sets and no skin or text size changes, and
// their square icon's laid-out box, as wide as it is high.
func iconButtonWidths(t *testing.T, tt *ui.Tester) (svg, png float32) {
	t.Helper()
	return nodeOf(t, tt, ui.RoleButton, "Icon").Bounds.W, nodeOf(t, tt, ui.RoleButton, "Picture").Bounds.W
}

// inkFits reports whether n rows of ink are what a box side high draws: a
// row counts only when the box covers it all (near is within 8), so at a
// sub-pixel offset the box fully covers floor(side)-1 to ceil(side) rows.
func inkFits(n int, side float32) bool {
	return float64(n) >= math.Floor(float64(side))-1 && float64(n) <= math.Ceil(float64(side))
}

// inkHeight is how many pixel rows of box hold ink of color c.
func inkHeight(tt *ui.Tester, box ui.Rect, c style.Color) int {
	n := 0
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X); x < int(box.X+box.W); x++ {
			if near(tt.Image().RGBAAt(x, y), c) {
				n++
				break
			}
		}
	}
	return n
}

// statusLine returns the color of the status strip's top line, the last row
// above its text that is not the strip's fill, scanning up from the text.
func statusLine(t *testing.T, tt *ui.Tester, fill style.Color) (color.RGBA, bool) {
	t.Helper()
	r := find(t, tt, "Ready")
	for y := int(r.Y) - 1; y > int(r.Y)-16; y-- {
		if c := tt.Image().RGBAAt(700, y); !near(c, fill) {
			return c, true
		}
	}
	return color.RGBA{}, false
}

// hasColor reports whether a pixel of color c is in the column x between y0
// and y1.
func hasColor(tt *ui.Tester, x float32, y0, y1 float32, c style.Color) bool {
	for y := int(y0); y <= int(y1); y++ {
		if near(tt.Image().RGBAAt(int(x), y), c) {
			return true
		}
	}
	return false
}

type skinRow struct{ ID, Name string }

var skinRows = []skinRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}

func skinRowKey(r *skinRow) string  { return r.ID }
func skinRowName(r *skinRow) string { return r.Name }
