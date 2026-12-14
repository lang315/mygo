package widget

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/egoist/mygo/ui"
)

func pbBounds(tt *Tester) []string {
	var s []string
	for _, n := range tt.Nodes() {
		s = append(s, fmt.Sprintf("%d %q %q %v", n.Role, n.Label, n.Value, n.Bounds))
	}
	return s
}

func pbIsRed(c color.RGBA) bool { return c.R > 180 && c.G < 90 && c.B < 90 }

func pbIn(r ui.Rect, x, y int) bool {
	fx, fy := float32(x)+0.5, float32(y)+0.5
	return fx >= r.X && fx < r.X+r.W && fy >= r.Y && fy < r.Y+r.H
}

// red pixels outside every rect in rs, and inside any.
func pbRed(tt *Tester, rs []ui.Rect) (out, in int) {
	img := tt.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !pbIsRed(color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)) {
				continue
			}
			hit := false
			for _, r := range rs {
				if pbIn(r, x, y) {
					hit = true
				}
			}
			if hit {
				in++
			} else {
				out++
			}
		}
	}
	return
}

func pbFieldBounds(tt *Tester, prefix string) []ui.Rect {
	var rs []ui.Rect
	for _, n := range tt.Nodes() {
		if strings.HasPrefix(n.Value, prefix) && n.Bounds.W > 0 {
			rs = append(rs, n.Bounds)
		}
	}
	return rs
}
