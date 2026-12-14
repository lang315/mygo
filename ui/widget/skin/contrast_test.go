package skin

import (
	"fmt"
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// look is one way a contrast case is drawn: a built-in skin or none (nil),
// light or dark, at a text scale.
type look struct {
	skin  *Skin
	dark  bool
	scale float32
}

func (l look) String() string {
	s := "none"
	if l.skin != nil {
		s = l.skin.Name()
	}
	if l.dark {
		return fmt.Sprintf("%s-dark-%g", s, l.scale)
	}
	return fmt.Sprintf("%s-light-%g", s, l.scale)
}

// looks are every look a case runs in: no skin and each built-in skin, light
// and dark, text at 1 and 1.1 (Windows' fonts are taller).
func looks() []look {
	var out []look
	for _, s := range append([]*Skin{nil}, builtins...) {
		for _, dark := range []bool{false, true} {
			for _, scale := range []float32{1, 1.1} {
				out = append(out, look{s, dark, scale})
			}
		}
	}
	if len(out) != 16 {
		panic(fmt.Sprintf("%d looks, want 16: no skin and 3 built-in, light and dark, at 2 scales", len(out)))
	}
	return out
}

// showIn draws w in the look l and returns the tester, with the theme the
// last frame was built with, checked to be the look's.
func showIn(t *testing.T, w widget.Control, width, height int, l look) (*widget.Tester, *ui.Theme) {
	t.Helper()
	t.Cleanup(func() { Use(nil) })
	th := new(ui.Theme)
	probe := widget.Custom(func(c *ui.Context) ui.Element {
		*th = *c.Theme()
		return ui.Text("probe")
	})
	tt := widget.NewTester(t, widget.VBox(8).Add(w, probe), width, height)
	Use(l.skin)
	tt.SetDark(l.dark)
	tt.SetPreferences(ui.Preferences{TextScale: l.scale})
	tt.Frame()
	accent := ui.LightTheme().Accent
	if l.dark {
		accent = ui.DarkTheme().Accent
	}
	if l.skin != nil {
		accent = l.skin.Tokens(l.dark).Accent.Base
	}
	if th.Dark != l.dark || th.Accent != accent {
		t.Fatalf("%v: the theme is dark %v with accent %v, want %v", l, th.Dark, th.Accent, accent)
	}
	return tt, th
}

// px is the pixel at x, y, opaque.
func px(tt *widget.Tester, x, y float32) style.Color {
	c := tt.Image().RGBAAt(int(x), int(y))
	return style.RGB(c.R, c.G, c.B)
}

// mid is the middle of r.
func mid(r ui.Rect) (x, y float32) { return r.X + r.W/2, r.Y + r.H/2 }

// strongest is the pixel of r farthest in contrast from ground: the ink of
// its text.
func strongest(tt *widget.Tester, r ui.Rect, ground style.Color) (style.Color, float64) {
	img := tt.Image()
	var best style.Color
	most := 0.0
	for y := int(r.Y) + 1; y < int(r.Y+r.H)-1; y++ {
		for x := int(r.X) + 1; x < int(r.X+r.W)-1; x++ {
			c := img.RGBAAt(x, y)
			p := style.RGB(c.R, c.G, c.B)
			if k := contrastOf(p, ground); k > most {
				best, most = p, k
			}
		}
	}
	return best, most
}

type contrastRow struct{ ID, Name string }

func rgba(c style.Color) color.RGBA { return color.RGBA{c.R, c.G, c.B, 255} }
