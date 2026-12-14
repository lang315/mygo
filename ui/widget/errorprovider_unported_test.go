//go:build widget_unported

package widget

import (
	"slices"
	"testing"
)

// Every control the form holds is validated, including the pages of a tab
// control that are not showing, but not a hidden control; a disabled one is.
func TestValidateChildrenReachesInactiveTabsAndSkipsHiddenOnly(t *testing.T) {
	var ran []string
	mk := func(name string, ok bool) *TextBoxWidget {
		tb := TextBox()
		tb.OnValidating(func() bool { ran = append(ran, name); return ok })
		return tb
	}
	hidden, disabled := mk("hidden", false), mk("disabled", true)
	hidden.SetVisible(false)
	disabled.SetDisabled(true)
	tabs := TabControl().AddPage("one", VBox(4).Add(mk("page0", true))).AddPage("two", GroupBox("g").Add(mk("page1", false)))
	f := NewForm("v", 400, 300)
	f.SetContent(VBox(4).Add(tabs, hidden, disabled, Grid(4, 4).Attach(mk("grid", true), 0, 0, 1, 1), Fields().Row("Name", mk("field", true))))
	tt := TestForm(t, f)
	tt.Settle()
	if f.ValidateChildren() {
		t.Error("a failing control on a tab that is not showing was not noticed")
	}
	want := []string{"page0", "page1", "disabled", "grid", "field"}
	if !slices.Equal(ran, want) {
		t.Errorf("ran %v, want %v (layout order, hidden skipped, disabled validated)", ran, want)
	}
}
