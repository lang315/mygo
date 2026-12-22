package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A Dynamic whose style changes shows as it does alone when a second one, that
// gives nothing, is set after it: the two are layers, and the first changes in
// place, which the style the element shows must not share.
func TestDynamicUnderAnEmptyOne(t *testing.T) {
	for name, made := range map[string]func() Element{
		"over a base":  ButtonBase,
		"over nothing": Box,
	} {
		t.Run(name, func(t *testing.T) {
			wide := NewSignal(false)
			var el Element
			tt := NewTester(func() {
				el = made().Style(style.Dynamic(func() style.Attr {
					if wide.Get() {
						return style.Of(style.Width(80), style.Height(30), style.Background(style.RGB(0, 0, 255)))
					}
					return style.Of(style.Width(40), style.Height(30), style.Background(style.RGB(255, 0, 0)))
				})).Style(style.Dynamic(func() style.Attr { return style.Attr{} }))
			}, 200, 100)
			for _, on := range []bool{true, false, true} {
				wide.Set(on)
				tt.Frame()
				want, blue := float32(40), uint8(0)
				if on {
					want, blue = 80, 255
				}
				if w, c := el.Bounds().W, tt.Image().RGBAAt(int(el.Bounds().X)+20, 15); w != want || c.B != blue {
					t.Errorf("wide %v: %v wide and %v, want %v and blue %d", on, w, c, want, blue)
				}
			}
		})
	}
}
