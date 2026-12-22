//go:build !mygo_noinspector

package automation

import (
	"fmt"
	"os"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/surface"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fb *fake.Backend

// TestMain runs the app on the fake backend, as package mygo's tests do, so
// that windows of native UI attach to the plugin.
// discoveryHelperMain is set where the discovery tests build
// (discovery_test.go).
var discoveryHelperMain func(m *testing.M)

func TestMain(m *testing.M) {
	if discoveryHelperMain != nil {
		discoveryHelperMain(m)
	}
	if os.Getenv("MYGO_AUTOMATION_HELPER") == "1" {
		os.Exit(m.Run()) // the process that must not run the app (TestAutomationDoesNotListenBeforeRun)
	}
	fb = fake.New()
	platform.TestBackend = fb
	mygo.App.SetName("AutomationTest")
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.WhenReady(func() {
		go func() { os.Exit(m.Run()) }()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// TestAttachedDrawsMenus: a window of native UI that attaches to the plugin
// draws its context menu in the window, so that a right click through the
// plugin's input shows the menu's items in its tree, and a click on one
// runs its action (#444).
func TestAttachedDrawsMenus(t *testing.T) {
	a := &app{targets: map[*mygo.Window]target{}}
	surface.Automate = a.attached
	t.Cleanup(func() { surface.Automate = nil })

	chosen := false
	w := mygo.NewWindow(mygo.WindowOptions{Width: 300, Height: 200, Content: ui.View(func() {
		ui.Column().Style(style.Size(style.Fill), style.Padding(20)).Children(func() {
			row := ui.Row().Style(style.Padding(8)).Children(func() { ui.Text("Report.pdf") })
			row.ContextMenu(func(m *ui.Menu) {
				m.Item("Open").OnClick(func() { chosen = true })
				m.Item("Delete")
			})
		})
	})})
	t.Cleanup(w.Destroy)
	wins := fb.Windows()
	fw := wins[len(wins)-1]
	s := fw.FakeSurface()
	frame := func() { mygo.RunOnMain(func() { s.Frame() }) }
	frame()

	// center finds the element in the tree and returns its center.
	center := func(role platform.AccessRole, label string) (x, y float64) {
		t.Helper()
		_, tree, _, err := a.tree(w.ID())
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range tree.Nodes {
			if n.Role == role && n.Label == label {
				return n.Bounds.X + n.Bounds.W/2, n.Bounds.Y + n.Bounds.H/2
			}
		}
		t.Fatalf("the tree has no %v %q: %+v", role, label, tree.Nodes)
		return
	}
	click := func(x, y float64, button string) {
		t.Helper()
		m := do(t, a, fmt.Sprintf(`{"id": 1, "method": "input", "params": {"window": %d, "events": [{"type": "click", "x": %v, "y": %v, "button": %q}]}}`, w.ID(), x, y, button))
		if m["error"] != nil {
			t.Fatal(m["error"])
		}
		frame()
	}

	x, y := center(platform.RoleText, "Report.pdf")
	// Until a client sends a request, the window keeps the system's menus:
	// on desktops the plugin attaches to every app that imports it, to be
	// discovered, and one nothing drives is not changed (the app's own
	// tests of its menus, as internal/e2e's).
	mygo.RunOnMain(func() {
		for _, kind := range []platform.SurfaceEventKind{platform.PointerMove, platform.PointerDown, platform.PointerUp} {
			s.Send(platform.SurfaceEvent{Kind: kind, X: x, Y: y, Button: 1, Clicks: 1})
		}
	})
	frame()
	mygo.RunOnMain(func() {})
	if n := len(fb.WindowPopups(fw)); n != 1 {
		t.Fatalf("a right click with no client shows %d menus of the system's, want 1", n)
	}
	click(x, y, "right")
	for _, label := range []string{"Open", "Delete"} {
		center(platform.RoleMenuItem, label)
	}
	x, y = center(platform.RoleMenuItem, "Open")
	click(x, y, "left")
	if !chosen {
		t.Error("clicking Open in the snapshot's menu did not run its action")
	}
}
