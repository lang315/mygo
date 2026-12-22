package ui

import "testing"

// A control ToolbarDanger marks is a Danger item of its toolbar's overflow
// menu, and an unmarked one, or one marked off again, a plain one.
func TestToolbarDangerMarksTheOverflowItem(t *testing.T) {
	danger := NewSignal(true)
	tt := NewTester(func() {
		Toolbar(func() {
			Button("Alpha")
			Button("Beta")
			b := Button("Delete all")
			Watch(danger.Get, func(on, _ bool) { b.ToolbarDanger(on) })
			Button("Keep")
		})
	}, 110, 200)
	tt.Frame()
	if err := tt.Click("More"); err != nil {
		t.Fatalf("no overflow button (texts %q): %v", tt.Texts(), err)
	}
	tt.Frame()
	if !tt.MenuItemDestructive("Delete all") || tt.MenuItemDestructive("Keep") {
		t.Fatalf("menu %q: want Delete all destructive, Keep not", tt.Menu())
	}
	tt.CloseMenu()
	danger.Set(false)
	tt.Frame()
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.MenuItemDestructive("Delete all") {
		t.Fatal("Delete all is still destructive once marked off")
	}
}
