package ui

import "testing"

// The system's menus get the mark of a dangerous item, which those that mygo
// draws itself (Windows 11, the web) show.
func TestDangerReachesTheSystemMenu(t *testing.T) {
	tt := NewTester(func() {
		Text("here").ContextMenu(func(m *Menu) {
			m.Item("Open")
			m.Item("Delete").Danger()
		})
	}, 300, 200)
	if err := tt.RightClick("here"); err != nil {
		t.Fatal(err)
	}
	items := tt.h.menu.Items
	if items[0].Destructive || !items[1].Destructive {
		t.Errorf("Open %v, Delete %v: want false and true", items[0].Destructive, items[1].Destructive)
	}
}
