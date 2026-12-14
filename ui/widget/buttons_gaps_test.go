package widget

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The last look a button is given wins, hover and pressed included: a
// Destructive after a Suggested looks as Destructive alone, and the other
// way round, as Apply replaces the styles given before.
func TestButtonLastLookWins(t *testing.T) {
	for _, dark := range []bool{false, true} {
		got := buttonLook(t, Button("Delete").Suggested().Destructive(), "Delete", dark)
		want := buttonLook(t, Button("Delete").Destructive(), "Delete", dark)
		if got != want {
			t.Errorf("dark %v: Suggested().Destructive() %v, Destructive() %v", dark, got, want)
		}
		got = buttonLook(t, Button("Save").Destructive().Suggested(), "Save", dark)
		want = buttonLook(t, Button("Save").Suggested(), "Save", dark)
		if got != want {
			t.Errorf("dark %v: Destructive().Suggested() %v, Suggested() %v", dark, got, want)
		}
	}
}

// An icon-only button is named by its tooltip, so assistive technology and
// a Tester find it by name and not only by its place.
func TestIconButtonNamedByTooltip(t *testing.T) {
	tt := NewTester(t, VBox(0).Add(Button("").SetIcon(chevronDown).SetTooltip("Next")), 0, 0)
	n := tt.Find(ByRole(ui.RoleButton).Label("Next"))
	if n.Label() != "Next" {
		t.Fatalf("label %q, want Next", n.Label())
	}
}

// namedRow is a row of the lists and trees named in
// TestSetAccessibleNameOnEveryControl.
type namedRow struct{ id int }

// twoColorPNG is a side×side PNG, red on its left half and blue on its right.
func twoColorPNG(t *testing.T, side int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := range side {
		for x := range side {
			c := color.RGBA{R: 255, A: 255}
			if x >= side/2 {
				c = color.RGBA{B: 255, A: 255}
			}
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// A PNG icon and an SVG one replace each other.
func TestButtonIconKinds(t *testing.T) {
	data := twoColorPNG(t, 32)
	b := Button("").SetIconPNG(data).SetIcon(chevronDown)
	if b.png != nil {
		t.Fatal("SetIcon kept the PNG")
	}
	b.SetIconPNG(data)
	if b.icon != nil {
		t.Fatal("SetIconPNG kept the SVG")
	}
}

// A PNG icon is as high as an SVG icon at every text size, as both follow
// the button's text.
func TestButtonPNGIconFollowsTextSize(t *testing.T) {
	data := twoColorPNG(t, 32)
	for _, size := range []Size{XS, Base, XXL} {
		tt := NewTester(t, VBox(0).Add(
			Button("").SetIcon(chevronDown).SetTooltip("SVG").TextSize(size),
			Button("").SetIconPNG(data).SetTooltip("PNG").TextSize(size),
		), 0, 0)
		svg := tt.Find(ByLabel("SVG")).Bounds()
		png := tt.Find(ByLabel("PNG")).Bounds()
		if svg.H != png.H || svg.W != png.W {
			t.Errorf("size %v: the SVG button is %vx%v, the PNG one %vx%v", size, svg.W, svg.H, png.W, png.H)
		}
	}
}
