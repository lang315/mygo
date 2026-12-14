//go:build widget_unported

package widget

import "testing"

func TestFocusFirstSkipsAControlInADisabledContainer(t *testing.T) {
	f, tt, boxes, ep := focusForm(t, func(b ...*TextBoxWidget) Control {
		return VBox(4).Add(GroupBox("g").Add(b[0]).SetDisabled(true), b[1], b[2])
	})
	ep.SetError(boxes[0], "a")
	ep.SetError(boxes[2], "c")
	tt.Settle()
	if !ep.FocusFirst(f) {
		t.Fatal("FocusFirst said no")
	}
	tt.Settle()
	if got := typed(tt, boxes); got != 2 {
		t.Fatalf("the focus went to box %d, want 2", got)
	}
}

// A control on a page that does not show: the page shows, then the control has
// the focus (ValidateChildren, which walks every page, does not switch pages).
func TestFocusFirstShowsThePageOfTheControl(t *testing.T) {
	var tabs *TabControlWidget
	var side *SidebarWidget
	f, tt, boxes, ep := focusForm(t, func(b ...*TextBoxWidget) Control {
		side = Sidebar().Add("one", "One", b[0]).Add("two", "Two", b[1])
		tabs = TabControl().AddPage("A", Label("a")).AddPage("B", VBox(4).Add(side)).Expand()
		return VBox(4).Add(tabs, b[2])
	})
	ep.SetError(boxes[1], "second page of the sidebar, second tab")
	tt.Settle()
	if tabs.Page() != 0 {
		t.Fatalf("page %d to start", tabs.Page())
	}
	if !ep.FocusFirst(f) {
		t.Fatal("FocusFirst said no")
	}
	tt.Settle()
	tt.Settle()
	if tabs.Page() != 1 || side.Selected() != "two" {
		t.Fatalf("page %d, sidebar %q: the pages of the control did not show", tabs.Page(), side.Selected())
	}
	if got := typed(tt, boxes); got != 1 {
		t.Fatalf("the focus went to box %d, want 1", got)
	}
}
