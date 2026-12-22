//go:build darwin && !ios

package ui

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/gpu/metal"
	"github.com/egoist/mygo/style"
)

// TestMetalDrawsUpdateYUV draws a bitmap's frame of video on the GPU, as a
// window does: a renderer its drawing is not linked into leaves it out.
func TestMetalDrawsUpdateYUV(t *testing.T) {
	f, err := metal.NewFrames()
	if err != nil {
		t.Skip("no Metal device: ", err)
	}
	defer f.Release()
	const w, h = 16, 8
	frame := &YUVImage{Format: NV12, Width: w, Height: h, Matrix: BT709,
		Planes: [3][]byte{make([]byte, w*h), make([]byte, w*h/2)}, Strides: [3]int{w, w}}
	for i := range frame.Planes[0] {
		frame.Planes[0][i] = 63 // red, with the chroma below
	}
	for i := 0; i < len(frame.Planes[1]); i += 2 {
		frame.Planes[1][i], frame.Planes[1][i+1] = 102, 240
	}
	bm := NewBitmap(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	bm.UpdateYUV(frame)
	r := NewRecorder(func() {
		Image(bm).Style(style.Width(w), style.Height(h))
	}, RecorderOptions{Width: w, Height: h})
	defer r.Close()
	if err := f.Draw(r.Frame(time.Duration(0), nil)); err != nil {
		t.Fatal(err)
	}
	if err := f.Wait(); err != nil {
		t.Fatal(err)
	}
	pix := make([]byte, w*h*4)
	if err := f.Read(pix); err != nil {
		t.Fatal(err)
	}
	if c := pix[(h/2*w+w/2)*4:][:3]; min(c[0], c[2]) > 10 || c[1] > 10 || max(c[0], c[2]) < 245 {
		t.Errorf("a red frame of video drew as %v", c)
	}
}
