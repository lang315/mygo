package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// MeasureHeight is the height a view takes laid out at a width, as a window
// sized to its content would have it.
func TestContentMeasureHeightIsTheHeightOfTheContent(t *testing.T) {
	v := View(func() {
		Column().Style(style.Size(style.Fill), style.Padding(10)).Children(func() {
			Box().Style(style.Height(s(100)))
			Box().Style(style.Height(s(50)), style.Grow(1))
		})
	})
	if h := v.MeasureHeight(300, 1); h != 170 {
		t.Errorf("height %v, want 100 + 50 + 2*10", h)
	}
}

func TestContentMeasureHeightFollowsTheWidthOfWrappedText(t *testing.T) {
	long := "A long line of text that wraps in a narrow window and takes more lines there than in a wide one."
	v := View(func() { Column().Style(style.Size(style.Fill)).Children(func() { Text(long) }) })
	narrow, wide := v.MeasureHeight(120, 1), v.MeasureHeight(1200, 1)
	if narrow <= wide || wide <= 0 {
		t.Errorf("narrow %v, wide %v: the narrow one should be taller", narrow, wide)
	}
}

// At a display scale the last line is not clipped: the height measured is at
// least the bottom of the content laid out at that scale.
func TestContentMeasureHeightCoversTheContentAtAScale(t *testing.T) {
	view := func() {
		Column().Style(style.Size(style.Fill), style.Padding(7)).Children(func() {
			for i := range 9 {
				Textf("Line %d of the dialog with a longer text to wrap at a width", i)
			}
		})
	}
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		tt := NewTester(view, 300, 2000)
		tt.SetScale(scale)
		tt.Frame()
		bottom := float32(0)
		for _, n := range tt.accessTree().Nodes {
			if n.Label != "" {
				bottom = max(bottom, float32(n.Bounds.Y+n.Bounds.H))
			}
		}
		tt.Close()
		if got := View(view).MeasureHeight(300, scale); got < bottom || bottom == 0 {
			t.Errorf("scale %v: measured %v, the content reaches %v", scale, got, bottom)
		}
	}
}
