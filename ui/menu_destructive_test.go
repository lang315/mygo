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

// A Tester tells which item of the menu shown is dangerous.
func TestTesterMenuItemDestructive(t *testing.T) {
	tt := NewTester(func() {
		Text("here").ContextMenu(func(m *Menu) {
			m.Item("Reset")
			m.Item("Delete all").Danger()
		})
	}, 300, 200)
	if tt.MenuItemDestructive("Delete all") {
		t.Fatal("Delete all is destructive before the menu shows")
	}
	if err := tt.RightClick("here"); err != nil {
		t.Fatal(err)
	}
	if !tt.MenuItemDestructive("Delete all") || tt.MenuItemDestructive("Reset") || tt.MenuItemDestructive("Missing") {
		t.Error("want Delete all destructive, and Reset and Missing not")
	}
}
