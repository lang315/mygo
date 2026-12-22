package widget

import "testing"

// A menu set, replaced and removed while the window shows it: removed, the
// right click is that of what holds the control.
func TestContextMenuChangesInAnOpenWindow(t *testing.T) {
	l := Label("row")
	box := VBox(0).Add(l)
	tt := tester(t, box)
	menu := func() []string {
		t.Helper()
		if err := tt.RightClick("row"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		return tt.Menu()
	}
	if m := menu(); len(m) != 0 {
		t.Fatalf("no menu set: %q", m)
	}
	l.ContextMenu(MenuItem{Text: "One"})
	tt.Frame()
	if m := menu(); len(m) != 1 || m[0] != "One" {
		t.Fatalf("set: %q", m)
	}
	l.ContextMenu(MenuItem{Text: "Two"})
	tt.Frame()
	if m := menu(); len(m) != 1 || m[0] != "Two" {
		t.Fatalf("replaced: %q", m)
	}
	box.ContextMenu(MenuItem{Text: "Box"})
	l.ContextMenu()
	tt.Frame()
	if m := menu(); len(m) != 1 || m[0] != "Box" {
		t.Fatalf("removed: %q, want the box's", m)
	}
}
