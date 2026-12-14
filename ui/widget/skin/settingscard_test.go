package skin

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget"
)

// edges returns the y and thickness of each line of color c in the column
// x 200: the top and bottom of each card.
func edges(tt *widget.Tester, c style.Color) (ys, ws []int) {
	img := tt.Image()
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		if dist(colorAt(img, 200, y), c) > 8 {
			continue
		}
		if n := len(ys); n > 0 && ys[n-1]+ws[n-1] == y {
			ws[n-1]++
			continue
		}
		ys, ws = append(ys, y), append(ws, 1)
	}
	return ys, ws
}

// pageOf is the color at the window's bottom left, below the form.
func pageOf(tt *widget.Tester) style.Color {
	img := tt.Image()
	return colorAt(img, 2, img.Bounds().Max.Y-3)
}
