package ui

import "image"

// Image returns a copy of the bitmap's pixels, or nil when it holds none, as
// after ReleasePixels.
func (b *Bitmap) Image() image.Image {
	if len(b.img.Pix) == 0 {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, b.w, b.h))
	copy(img.Pix, b.img.Pix)
	return img
}
