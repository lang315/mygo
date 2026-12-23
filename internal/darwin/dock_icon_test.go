//go:build darwin && !ios

package darwin

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

// The Dock's image is at most 256 points a side: AppKit keeps a bitmap of
// its size in points, at the screen's scale.
func TestDockIconImageSize(t *testing.T) {
	load()
	for _, c := range []struct {
		w, h int
		want NSSize
	}{
		{1024, 1024, NSSize{256, 256}},
		{1024, 512, NSSize{256, 128}},
		{512, 1024, NSSize{128, 256}},
		{256, 256, NSSize{256, 256}},
		{128, 64, NSSize{128, 64}},
	} {
		var data bytes.Buffer
		if err := png.Encode(&data, image.NewNRGBA(image.Rect(0, 0, c.w, c.h))); err != nil {
			t.Fatal(err)
		}
		withPool(func() {
			img := dockIconImage(data.Bytes())
			if img == 0 {
				t.Fatal("no image")
			}
			defer release(img)
			if got := msgSize(img, sel("size")); got != c.want {
				t.Errorf("%d×%d: size %v, want %v", c.w, c.h, got, c.want)
			}
		})
	}
}
