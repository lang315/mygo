//go:build widget_unported

package widget

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
)

// The WebBrowser row of TestFitMeasuringHiddenSidebarPagesIsInert: measuring
// a page not shown makes no web view.
func TestFitMeasuringHiddenSidebarPagesIsInertWebBrowserUnported(t *testing.T) {
	var calls atomic.Int32
	hook := func() { calls.Add(1) }
	webViewCreateHook.Store(&hook)
	t.Cleanup(func() { webViewCreateHook.Store(nil) })
	sb := Sidebar().Add("a", "A", Label("a")).Add("b", "B", VBox(4).Add(WebBrowser()))
	d := NewDialog(nil, "Fit inert pages", "", 500, 0, sb)
	qmu.Lock()
	before := posts
	qmu.Unlock()
	opts := mygo.WindowOptions{Width: 500}
	d.fitWindow(&opts)
	qmu.Lock()
	after := posts
	qmu.Unlock()
	if after != before || calls.Load() != 0 {
		t.Errorf("measuring made %d Posts and %d calls", after-before, calls.Load())
	}
}

// A page that asks for the room (Expand) with a control pinned to its bottom
// (PackEnd) or a web view that grows: the bottom button stays at the bottom.
func TestSidebarAndTabControlPagesThatAskForRoomKeepItUnported(t *testing.T) {
	pages := map[string]func() Control{
		"WebBrowser": func() Control {
			return VBox(4).Pack(WebBrowser(), true, true).Add(Button("Apply")).Expand()
		},
	}
	for name, page := range pages {
		for host, mk := range map[string]func() Control{
			"Sidebar":    func() Control { return Sidebar().Add("a", "One", page()) },
			"TabControl": func() Control { return TabControl().AddPage("One", page()).Expand() },
		} {
			t.Run(name+"/"+host, func(t *testing.T) {
				tt := NewTester(t, mk(), 500, 300)
				tt.Frame()
				if y := buttonY(tt, "Apply"); y < 200 {
					t.Fatalf("Apply at y=%v in a 300 high window: the page lost the room", y)
				}
			})
		}
	}
}
