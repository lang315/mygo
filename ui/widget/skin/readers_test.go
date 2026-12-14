package skin

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// readerSentinel is Calm with a placeholder, a settings row, an icon and a
// drop-down shadow no plain theme or Calm has, in both appearances.
func readerSentinel() *Skin {
	l, d := Calm.Tokens(false), Calm.Tokens(true)
	for _, tk := range []*Tokens{&l, &d} {
		tk.TextPlaceholder = style.Hex("#ff00aa")
		tk.SettingsRowHeight = 61
		tk.Icon = 23
		tk.PopupShadow.Color = style.Hex("#00ff0080")
	}
	return New("Sentinel", l, d)
}

// showSkin shows w in a window of width by height, dark or light, with text
// at scale and the skin s on (nil for none).
func showSkin(t *testing.T, w widget.Control, width, height int, s *Skin, dark bool, scale float32) *widget.Tester {
	t.Helper()
	t.Cleanup(func() { Use(nil) })
	tt := widget.NewTester(t, w, width, height)
	Use(s)
	tt.SetDark(dark)
	tt.SetPreferences(ui.Preferences{TextScale: scale})
	tt.Frame()
	return tt
}

// nodeOf returns the bounds of the first node of role r (and label, unless
// ""), failing the test without one.
func nodeOf(t *testing.T, tt *widget.Tester, r ui.AccessRole, label string) ui.Rect {
	t.Helper()
	for _, n := range tt.Nodes() {
		if n.Role == r && (label == "" || n.Label == label) {
			return n.Bounds
		}
	}
	t.Fatalf("no %v node %q", r, label)
	return ui.Rect{}
}

// big is the text size the color tests draw at: an H's stems are several
// pixels wide, so their inner pixels are the ink itself under any
// anti-aliasing, grayscale or subpixel (ClearType), which only blends the
// edge pixels of a stroke toward the ground.
var big = widget.NewStyle().FontSize(40)

// inkOf is the color of the text drawn in the field r: for each channel,
// the value farthest from the field's fill (taken inside r's end, past the
// text). Every pixel of text is a blend of the fill and the ink, a channel at
// a time under subpixel anti-aliasing, so no channel goes past the ink's;
// a pixel the text covers whole gives each channel the ink's.
//
// It fails the test unless at least 30 pixels are that ink in every channel
// (within 2): the stems' inner pixels, which show the text was drawn big
// and the estimate is a covered pixel, not a fringe.
func inkOf(t *testing.T, tt *widget.Tester, r ui.Rect) style.Color {
	t.Helper()
	img := tt.Image()
	fill := colorAt(img, int(r.X+r.W)-6, int(r.Y+r.H/2))
	ink := fill
	far := func(c, cur, ground uint8) uint8 {
		if absInt(int(c)-int(ground)) > absInt(int(cur)-int(ground)) {
			return c
		}
		return cur
	}
	// Inside the border and its focus ring, over the text's half.
	x0, x1, y0, y1 := int(r.X)+4, int(r.X+r.W/2), int(r.Y)+4, int(r.Y+r.H)-4
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := colorAt(img, x, y)
			ink.R, ink.G, ink.B = far(p.R, ink.R, fill.R), far(p.G, ink.G, fill.G), far(p.B, ink.B, fill.B)
		}
	}
	whole := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			p := colorAt(img, x, y)
			if absInt(int(p.R)-int(ink.R)) <= 2 && absInt(int(p.G)-int(ink.G)) <= 2 && absInt(int(p.B)-int(ink.B)) <= 2 {
				whole++
			}
		}
	}
	if whole < 30 {
		t.Errorf("only %d pixels of %v are the text's ink %v in every channel, want 30: the text is not drawn big, or every pixel is a fringe", whole, r, ink)
	}
	return ink
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// inkIs fails the test unless ink is want, within a few levels: the inner
// pixels of a big stem are the ink exactly, and the tolerance only covers a
// renderer's rounding.
func inkIs(t *testing.T, what string, ink, want style.Color) {
	t.Helper()
	if d := dist(ink, want); d > 12 {
		t.Errorf("%s is %v, want %v (%.0f away)", what, ink, want, d)
	}
}

// The ink estimate holds under subpixel anti-aliasing: a stem whose edge
// pixels carry red and blue fringes, as ClearType draws, still gives the ink.
func TestInkOfSubpixelFringes(t *testing.T) {
	fill, ink := style.Hex("#ffffff"), style.Hex("#ff00aa")
	tt := widget.NewTester(t, widget.Custom(func(c *ui.Context) ui.Element {
		return ui.Box().Style(style.Width(100), style.Height(40), style.Background(fill)).DrawOver(func(p *ui.Painter, r ui.Rect) {
			// Per channel coverage across a stem 5 pixels wide, shifted by a
			// third of a pixel per channel, as ClearType's subpixels.
			cov := [][3]float32{{0.3, 0.6, 0.9}, {1, 1, 1}, {1, 1, 1}, {1, 1, 1}, {0.9, 0.6, 0.3}}
			for i, k := range cov {
				mix := func(a, b uint8, f float32) uint8 { return uint8(float32(a) + (float32(b)-float32(a))*f + 0.5) }
				c := style.RGB(mix(fill.R, ink.R, k[0]), mix(fill.G, ink.G, k[1]), mix(fill.B, ink.B, k[2]))
				p.Fill(ui.Rect{X: r.X + 10 + float32(i), Y: r.Y + 8, W: 1, H: 24}, c, 0)
			}
		})
	}), 100, 40)
	tt.Frame()
	inkIs(t, "the fringed stem's ink", inkOf(t, tt, ui.Rect{W: 100, H: 40}), ink)
}

func appearance(dark bool) string {
	if dark {
		return "dark"
	}
	return "light"
}

// rowHeight is the height of a form of one row between the labels "above"
// and "below", with no gap: the row's.
func rowHeight(t *testing.T, tt *widget.Tester) float32 {
	t.Helper()
	a, ok := tt.Tester.Find("above")
	b, ok2 := tt.Tester.Find("below")
	if !ok || !ok2 {
		t.Fatalf("no label above or below the form: %q", tt.Texts())
	}
	return b.Y - (a.Y + a.H)
}

// solid is a bitmap of one color, for an icon whose side the pixels show.
func solid(c color.RGBA) *ui.Bitmap { return ui.NewBitmap(solidImage(c)) }

func solidImage(c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	draw.Draw(img, img.Bounds(), &image.Uniform{c}, image.Point{}, draw.Src)
	return img
}

// greenPNG is the icon's green as the bytes of a PNG.
func greenPNG(t *testing.T) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, solidImage(iconGreen)); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// iconRuns are the widths of every run of the icon's green across a row of
// pixels of r: one per row of each icon drawn.
func iconRuns(tt *widget.Tester, r ui.Rect) []int {
	img := tt.Image()
	var runs []int
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		run := 0
		for x := int(r.X); x <= int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if x < int(r.X+r.W) && int(p.G)-int(p.R) > 100 && int(p.G)-int(p.B) > 100 {
				run++
			} else if run > 0 {
				runs = append(runs, run)
				run = 0
			}
		}
	}
	return runs
}

var iconGreen = color.RGBA{0, 200, 0, 255}

// iconRun is the longest run of the icon's green, across a row of pixels of
// r, counting a pixel at least half covered: the icon's drawn width.
func iconRun(tt *widget.Tester, r ui.Rect) float32 {
	img := tt.Image()
	most := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		run := 0
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			if int(p.G)-int(p.R) > 100 && int(p.G)-int(p.B) > 100 {
				run++
				most = max(most, run)
			} else {
				run = 0
			}
		}
	}
	return float32(most)
}

// sideOf says whether a run of got whole pixels draws a side of want DIPs:
// within a pixel, so 16 is 16 and 34.5 is 34 or 35.
func sideOf(got, want float32) bool { return got > want-1 && got < want+1 }

type iconRow struct{ ID, Name string }

// Calm's drop-downs keep the shadow they had before skins, in both
// appearances.
func TestCalmDropDownShadowUnchanged(t *testing.T) {
	want := Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}
	if l, d := Calm.Tokens(false).PopupShadow, Calm.Tokens(true).PopupShadow; l != want || d != want {
		t.Errorf("Calm's PopupShadow is %+v and %+v, want %+v", l, d, want)
	}
}

// greenest is how much more green than red and blue the greenest pixel of r is.
func greenest(tt *widget.Tester, r ui.Rect) int {
	img := tt.Image()
	most := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			most = max(most, int(p.G)-max(int(p.R), int(p.B)))
		}
	}
	return most
}
