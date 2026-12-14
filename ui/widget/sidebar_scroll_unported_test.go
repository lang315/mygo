//go:build widget_unported

package widget

import (
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
)

// The inert test's content on a page not shown: measuring it starts
// nothing, posts nothing, calls no handler, and leaves the page shown.
func TestFitMeasuringHiddenSidebarPagesIsInert(t *testing.T) {
	var calls atomic.Int32
	hook := func() { calls.Add(1) }
	webViewCreateHook.Store(&hook)
	t.Cleanup(func() { webViewCreateHook.Store(nil) })
	items := make([]litem, 50)
	for i := range items {
		items[i] = litem{fmt.Sprint("k", i), fmt.Sprint("Item ", i)}
	}
	handler := func() { calls.Add(1) }
	page := VBox(4).Add(
		WebBrowser(),
		ComboBox(Option{"a", "A"}, Option{"b", "B"}).SetValue("b").OnChange(handler),
		TextBox().SetText("x").OnChange(handler).OnFocusOut(handler).Focus(),
		NumericUpDown(0, 10, 1).SetValue(3).OnChange(handler),
		newListBox().SetItems(items).OnSelect(func([]string) { calls.Add(1) }),
		TabControl().AddPage("one", Label("p1")).AddPage("two", Label("p2")).OnSwitch(handler),
		Sidebar().Add("x", "X", Label("x")).Add("y", "Y", Label("y")),
	)
	sb := Sidebar().Add("a", "A", Label("a")).Add("b", "B", page)
	d := NewDialog(nil, "Fit inert pages", "", 500, 0, sb)
	qmu.Lock()
	before := posts
	qmu.Unlock()
	opts := mygo.WindowOptions{Width: 500}
	d.fitWindow(&opts)
	qmu.Lock()
	after := posts
	qmu.Unlock()
	if after != before || calls.Load() != 0 {
		t.Errorf("measuring made %d Posts and %d calls", after-before, calls.Load())
	}
	mu.Lock()
	shown, m := sb.selected.value, sb.measureAs
	mu.Unlock()
	if shown != "a" || m != "" {
		t.Errorf("after the fit the sidebar shows %q (measureAs %q)", shown, m)
	}
}

// A page holding a list is not wrapped (isViewport), so the list keeps its
// rows as on main. The rows kept inside a FillViewport scroller are checked in
// ui (TestFillViewportKeepsListRows).
func TestSidebarPageKeepsTheRowsOfAListItHolds(t *testing.T) {
	var calls atomic.Int64
	items := make([]litem, 40)
	for i := range items {
		items[i] = litem{fmt.Sprint("k", i), fmt.Sprint("Item ", i)}
	}
	lb := ListBox(func(i *litem) string { return i.id }, func(i *litem) string { calls.Add(1); return i.name }).SetItems(items)
	page := VBox(4).Add(Label("title"), Card().SetBody(Label("note")), lb).Expand()
	tt := NewTester(t, Sidebar().Add("a", "One", page), 600, 400)
	for range 4 {
		tt.Frame()
	}
	calls.Store(0)
	tt.Frame()
	if calls.Load() != 0 {
		t.Fatalf("%d item texts asked in an idle frame: the rows are not kept", calls.Load())
	}
}

// Long pages of every shape: what is below the fold can be reached.
func TestLongPagesOfEveryShapeScroll(t *testing.T) {
	pages := map[string]func() Control{
		// The usual form: rows of a label and a field that stretches across.
		"rows with a field packed to expand across": func() Control {
			b := VBox(4)
			for i := range 30 {
				b.Add(HBox(4).Add(Label("name")).Pack(Button(fmt.Sprintf("line %d", i)), true, true))
			}
			return b
		},
		"rows with a field that Expand()s": func() Control {
			b := VBox(4)
			for i := range 30 {
				b.Add(HBox(4).Add(Label("name"), Button(fmt.Sprintf("line %d", i)).Expand()))
			}
			return b
		},
		// A long form with its Save button packed at the end.
		"long form with PackEnd": func() Control {
			b := VBox(4)
			for i := range 30 {
				b.Add(Button(fmt.Sprintf("line %d", i)))
			}
			return b.PackEnd(Button("Save"), false, false)
		},
		// A list shown later, hidden for now.
		"hidden list": func() Control {
			b := VBox(4)
			for i := range 30 {
				b.Add(Button(fmt.Sprintf("line %d", i)))
			}
			return b.Pack(newListBox().SetVisible(false), true, true)
		},
		"card": func() Control {
			return Card().SetTitle(Label("Card")).SetBody(linesPage(30))
		},
	}
	for name, page := range pages {
		for host, mk := range map[string]func() Control{
			"Sidebar":    func() Control { return Sidebar().Add("a", "One", page()) },
			"TabControl": func() Control { return TabControl().AddPage("One", page()).Expand() },
		} {
			t.Run(name+"/"+host, func(t *testing.T) {
				tt := NewTester(t, mk(), 500, 300)
				tabToButton(t, tt, "line 29", 300)
			})
		}
	}
}

// A page whose hidden list shows (a long form that reveals a result list) gets
// unwrapped: the text box the user is typing in must keep its focus and text.
func TestSidebarPageShowingAListKeepsFocus(t *testing.T) {
	list := newListBox().SetVisible(false)
	tb := TextBox()
	page := VBox(4).Add(tb, list)
	tt := NewTester(t, Sidebar().Add("a", "One", page), 500, 300)
	tt.Frame()
	tb.Focus()
	tt.Frame()
	tt.Tester.Type("abc")
	tt.Frame()
	focused := func() string {
		for _, n := range tt.Nodes() {
			if n.Focused {
				return fmt.Sprintf("%v %q %q", n.Role, n.Label, n.Value)
			}
		}
		return "none"
	}
	before := focused()
	list.SetVisible(true)
	tt.Frame()
	tt.Frame()
	after := focused()
	if before != after {
		t.Fatalf("focus was %s, now %s after a list on the page showed", before, after)
	}
	tt.Tester.Type("d")
	tt.Frame()
	if got := tb.Text(); got != "abcd" {
		t.Fatalf("text box has %q after typing abc, showing the list, typing d", got)
	}
}

// A page that asks for the room (Expand) with a control pinned to its bottom
// (PackEnd) or a web view that grows: the bottom button stays at the bottom.
func TestSidebarAndTabControlPagesThatAskForRoomKeepItUnported(t *testing.T) {
	pages := map[string]func() Control{
		"WebBrowser": func() Control {
			return VBox(4).Pack(WebBrowser(), true, true).Add(Button("Apply")).Expand()
		},
	}
	for name, page := range pages {
		for host, mk := range map[string]func() Control{
			"Sidebar":    func() Control { return Sidebar().Add("a", "One", page()) },
			"TabControl": func() Control { return TabControl().AddPage("One", page()).Expand() },
		} {
			t.Run(name+"/"+host, func(t *testing.T) {
				tt := NewTester(t, mk(), 500, 300)
				tt.Frame()
				if y := buttonY(tt, "Apply"); y < 200 {
					t.Fatalf("Apply at y=%v in a 300 high window: the page lost the room", y)
				}
			})
		}
	}
}
