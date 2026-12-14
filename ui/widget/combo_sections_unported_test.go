//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/internal/wait"
)

// TestSubmenuComboMenuClosesOutOfSight's TabControl row, which waits for
// TabControl, and its DialogTester row: ui 1.0 keeps the menu of a headless
// dialog's view open across a Run after a Run, as the view is not made anew
// (a Form shown again is: TestSubmenuComboMenuClosesWhenItsFormShowsAgain).
func TestSubmenuComboMenuClosesOutOfSightUnported(t *testing.T) {
	combo := func() *ComboBoxWidget {
		return ComboBox(Option{"a", "Apple"}).AddSubmenu("More", nil, Option{"b", "Banana"}).SetValue("a")
	}
	t.Run("page left", func(t *testing.T) {
		nb := TabControl().AddPage("One", combo()).AddPage("Two", Label("page two"))
		tt := tester(t, nb)
		click(t, tt, "Apple")
		nb.SetPage(1)
		tt.Frame()
		nb.SetPage(0)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("Apple") || tt.HasText("More") {
			t.Fatalf("the menu showed again with the page: %q", tt.Texts())
		}
	})
	t.Run("dialog shown again", func(t *testing.T) {
		d := NewDialog(nil, "Pick", "", 400, 300, combo())
		dt := TestDialog(t, d)
		ran := make(chan struct{}, 2)
		run := func() { go func() { d.Run(); ran <- struct{}{} }() }
		run()
		dt.Find(ByLabel("Apple")).Click()
		if !dt.Has(ByLabel("More")) {
			t.Fatalf("menu not open: %q", dt.Texts())
		}
		d.Close()
		wait.For(t, "the first Run", ran)
		run()
		wait.Until(t, "the second Run", func() bool { return !dt.Closed() })
		dt.Settle()
		if dt.Has(ByLabel("More")) {
			t.Fatalf("the menu showed again with the dialog: %q", dt.Texts())
		}
		d.Close()
		wait.For(t, "the second Run", ran)
	})
}
