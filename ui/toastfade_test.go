package ui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A toast whose Root has its Fade fades in over its first 200 ms and out over
// its last, shows whole while the pointer stops its time, and asks for no frame
// in between.
func TestToastFade(t *testing.T) {
	var c *Context
	tt := NewTester(func() {
		c = Current()
		ToastViewportBase(func(v Element) { v.Style(style.Width(100), style.Height(40)) }, func(p ToastParts) {
			p.Root.Style(style.Width(100), style.Height(40), style.Background(style.RGB(0, 0, 0)), style.Opacity(p.Fade()))
		})
	}, 200, 100)
	tt.Frame()
	blank := float64(tt.Image().RGBAAt(50, 20).G)
	want := func(at string, opaque float64) {
		t.Helper()
		if got := 1 - float64(tt.Image().RGBAAt(50, 20).G)/blank; math.Abs(got-opaque) > 0.02 {
			t.Errorf("%s: %.3f opaque, want %v", at, got, opaque)
		}
	}
	tt.MoveTo(Point{X: 190, Y: 90})
	handle(func() { c.AddToast(Toast{Title: "Saved"}) })
	tt.Frame()
	want("16 ms", 0.08)                                     // the frame after it was added
	on := func(d time.Duration) { tt.Advance(d - refresh) } // Advance ends with a frame
	on(84 * time.Millisecond)
	want("100 ms", 0.5)
	on(200 * time.Millisecond)
	want("300 ms", 1)
	if tt.FrameRequested() {
		t.Error("a toast at rest asks for frames")
	}
	on(3600 * time.Millisecond)
	want("3.9 s", 0.5)
	tt.MoveTo(Point{X: 50, Y: 20}) // a frame later
	want("3.9 s, under the pointer", 1)
	tt.Advance(10 * time.Second)
	want("10 s under the pointer", 1)
	tt.MoveTo(Point{X: 190, Y: 90}) // 84 ms left, a frame later
	on(34 * time.Millisecond)
	want("50 ms before its end", 0.25)
	on(50 * time.Millisecond)
	if tt.HasText("Saved") || len(c.e.toasts.(*toaster).list.Peek()) != 0 {
		t.Error("the toast shows past its time")
	}
	handle(func() { c.AddToast(Toast{Title: "Until closed", Timeout: -1}) })
	tt.Frame()
	tt.Advance(time.Minute)
	want("a toast until closed", 1)
}
