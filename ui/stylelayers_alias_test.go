package ui

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
)

// A Dynamic giving a state's attributes goes on changing the element when
// another on it gives nothing.
func TestDynamicBesideAnEmptyOne(t *testing.T) {
	blue := NewSignal(false)
	fills := []style.Color{style.RGB(255, 0, 0), style.RGB(0, 0, 255)}
	tt := NewTester(func() {
		Button("a button").Style(style.Dynamic(func() style.Attr {
			fill := fills[0]
			if blue.Get() {
				fill = fills[1]
			}
			return style.Of(style.Background(fill), style.Hover(style.Background(fill)))
		})).Style(style.Dynamic(func() style.Attr { return style.Of() }))
	}, 100, 100)
	tt.MoveTo(Point{X: 90, Y: 90})
	for i, on := range []bool{false, true, false, true} {
		blue.Set(on)
		tt.Frame()
		want := color.RGBA{255, 0, 0, 255}
		if on {
			want = color.RGBA{0, 0, 255, 255}
		}
		if got := tt.Image().RGBAAt(5, 15); got != want {
			t.Errorf("change %d: the box is %v, want %v", i, got, want)
		}
	}
}
