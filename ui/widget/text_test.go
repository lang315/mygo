package widget

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// received returns what the handler sent.
func received[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	return wait.For(t, "the handler to run", ch)
}

// focus moves the focus to the nth input (from 1) with Tab, as inputs
// show no label the tester finds them by.
func focus(tt *ui.Tester, nth int) {
	for range nth {
		tt.Key(0, ui.KeyTab)
	}
	tt.Frame()
}

// typeInto types s at the end of the nth input.
func typeInto(t *testing.T, tt *ui.Tester, nth int, s string) {
	t.Helper()
	focus(tt, nth)
	tt.Key(0, ui.KeyEnd)
	tt.Type(s)
	tt.Frame()
}

// lastInk returns the last column before the box's right edge whose
// pixels in the band differ from the box's fill: the text's right edge.
func lastInk(tt *ui.Tester, y0, y1 int) int {
	img := tt.Image()
	bg := img.RGBAAt(300, (y0+y1)/2)
	for x := 290; x > 0; x-- {
		for y := y0; y < y1; y++ {
			c := img.RGBAAt(x, y)
			if absInt(int(c.R)-int(bg.R))+absInt(int(c.G)-int(bg.G))+absInt(int(c.B)-int(bg.B)) > 120 {
				return x
			}
		}
	}
	return -1
}

func solidBitmap(c color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	draw.Draw(img, img.Bounds(), &image.Uniform{c}, image.Point{}, draw.Src)
	return ui.NewBitmap(img)
}

// firstInk returns the first column from x0 whose pixels in the band
// y0..y1 differ from the box's fill, which is the text's left edge.
func firstInk(tt *ui.Tester, x0, y0, y1 int) int {
	img := tt.Image()
	bg := img.RGBAAt(300, (y0+y1)/2)
	for x := x0; x < 300; x++ {
		for y := y0; y < y1; y++ {
			c := img.RGBAAt(x, y)
			if absInt(int(c.R)-int(bg.R))+absInt(int(c.G)-int(bg.G))+absInt(int(c.B)-int(bg.B)) > 120 {
				return x
			}
		}
	}
	return -1
}
