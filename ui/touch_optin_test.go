package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// TestTouchWithoutEnableTouch checks that a finger's Touch: true events
// leave a window of an app that did not call EnableTouch without the touch
// engine, which such an app does not link.
func TestTouchWithoutEnableTouch(t *testing.T) {
	val := NewSignal(20.0)
	tt := NewTester(func() {
		StepSlider(val, 0, 100, 10).Label("Level").Style(style.Width(240))
	}, 300, 200)
	info, _ := tt.AccessByRole(RoleSlider, "Level")
	r := info.Bounds
	x, y := float64(r.X+20), float64(r.Y+r.H/2)
	for _, kind := range []platform.SurfaceEventKind{platform.PointerMove, platform.PointerDown, platform.PointerUp, platform.PointerLeave} {
		tt.send(platform.SurfaceEvent{Kind: kind, X: x, Y: y, Clicks: 1, Touch: true, Pointer: platform.PointerTouch})
	}
	if tt.e.touch != nil {
		t.Fatal("a finger made the window follow fingers in an app that did not call EnableTouch")
	}
}
