package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A box in a box, and a row of radio buttons in one, take the gap of the box
// once, as any control.
func TestNestedBoxTakesOneGap(t *testing.T) {
	for name, in := range map[string]Control{
		"VBox": VBox(0).Add(Label("in")),
		"HBox": HBox(0).Add(Label("in")),
		"room": HBox(0).Add(Label("in")),
	} {
		box := VBox(8).Add(Label("first"))
		if name == "room" {
			box.Pack(in, true, false)
		} else {
			box.Add(in)
		}
		tt := tester(t, VBox(0).Add(box.Add(Label("last"))))
		first, at, last := find(t, tt, "first"), find(t, tt, "in"), find(t, tt, "last")
		if got := at.Y - first.Y - first.H; got != 8 {
			t.Errorf("%s: %v under the label above it, want 8", name, got)
		}
		if got := last.Y - at.Y - at.H; got != 8 {
			t.Errorf("%s: %v above the label under it, want 8", name, got)
		}
	}
}

// The strip of a TabControl is one control: Focus goes to the tab chosen, the
// focus stays with the tab chosen as a setter chooses another or the page is
// removed, and OnFocusOut tells of the strip.
func TestTabControlStripIsOneControl(t *testing.T) {
	n := TabControl().AddPage("A", Label("a")).AddPage("B", Label("b")).AddPage("C", Label("c"))
	other := TextBox()
	var seen []string
	n.OnFocusOut(func() { seen = append(seen, "out") })
	tt := tester(t, VBox(0).Add(n, other))
	want := func(step, tab string, events ...string) {
		t.Helper()
		tt.Frame()
		Update(func() {})
		got := ""
		for _, n := range nodesOf(tt) {
			if n.Focused {
				got = n.Label
			}
		}
		if got != tab || !slices.Equal(seen, events) {
			t.Errorf("%s: the focus is on %q, want %q; events %q, want %q", step, got, tab, seen, events)
		}
	}
	n.SetPage(1).Focus()
	want("Focus", "B")
	tt.Key(0, ui.KeyRight)
	want("Right", "C")
	n.SetPage(0)
	want("SetPage", "A")
	n.RemovePage(0)
	want("RemovePage", "B")
	other.Focus()
	want("another control", "", "out")
	n.SetPage(1)
	want("SetPage without the focus", "", "out")
}

// A page is a viewport while something it holds that shows scrolls itself.
func TestPageScrollsItselfAsWhatItHoldsDoes(t *testing.T) {
	text := MultilineTextBox()
	card := Card().SetBody(VBox(0).Add(GroupBox("g").Add(text)))
	page := VBox(0).Add(card)
	check := func(step string, want bool) {
		t.Helper()
		if got := isViewport(page); got != want {
			t.Errorf("%s: the page scrolls itself: %v, want %v", step, got, want)
		}
	}
	check("at first", true)
	text.SetVisible(false)
	check("the text hidden", false)
	text.SetVisible(true)
	check("the text shown", true)
	card.ShowBody(false)
	check("the body hidden", false)
	text.SetVisible(false)
	text.SetVisible(true)
	check("the text shown again in a hidden body", false)
	card.ShowBody(true)
	check("the body shown", true)
	card.SetBody(nil)
	check("no body", false)
	page.Add(Custom(func(c *ui.Context) ui.Element { return ui.Box() }))
	check("a Custom control", true)
	page.Clear()
	check("cleared", false)
}
