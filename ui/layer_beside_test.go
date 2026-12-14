package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A panel beside its element with room on neither side, as a submenu in a
// narrow window, goes over the element and stays in the window, 4 DIPs from its
// edge, where it was cut.
func TestAttachToBesideWithNoRoom(t *testing.T) {
	for _, c := range []struct {
		name string
		side Side
		w, x float32
	}{
		{"right", SideRight, 150, 400 - 4 - 150},
		{"left", SideLeft, 150, 4},
		{"right, with room", SideRight, 90, 300},
		{"wider than the window", SideRight, 500, 4},
	} {
		tt := NewTester(func() {
			b := ButtonBase().Label("anchor").Style(style.Position(style.Absolute), style.Left(100), style.Top(100), style.Width(200), style.Height(20))
			AttachTo(b, Placement{Side: c.side}, func(p Element) {
				p.Label("panel").Style(style.Width(c.w), style.Height(30))
			})
		}, 400, 300)
		tt.Frame()
		if r := box(t, tt, "panel"); r.X != c.x {
			t.Errorf("%s: the panel is at %v, want x %v", c.name, r, c.x)
		}
	}
}
