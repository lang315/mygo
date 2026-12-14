//go:build widget_unported

package widget

import "testing"

// TestSubmenuComboMenuClosesOutOfSight's TabControl row, which waits for
// TabControl.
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
}
