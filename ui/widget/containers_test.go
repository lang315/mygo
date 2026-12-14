//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFrameShowsTitleAndChild(t *testing.T) {
	tt := tester(t, GroupBox("Settings").Add(Label("inside")))
	s, i := find(t, tt, "Settings"), find(t, tt, "inside")
	if i.Y <= s.Y {
		t.Fatalf("child %v not under title %v", i, s)
	}
}

func TestGridPlacesCells(t *testing.T) {
	g := Grid(4, 4)
	g.Attach(Label("A"), 0, 0, 1, 1).Attach(Label("B"), 1, 0, 1, 1).Attach(Label("C"), 0, 1, 2, 1)
	tt := tester(t, g)
	a, b, c := find(t, tt, "A"), find(t, tt, "B"), find(t, tt, "C")
	if b.X <= a.X || c.Y <= a.Y || c.X > a.X+1 {
		t.Fatalf("A %v B %v C %v", a, b, c)
	}
}

func TestGridLeavesHolesEmpty(t *testing.T) {
	tt := tester(t, Grid(0, 0).Attach(Label("far"), 2, 1, 1, 1).Attach(Label("near"), 0, 0, 1, 1))
	n, f := find(t, tt, "near"), find(t, tt, "far")
	if f.X <= n.X || f.Y <= n.Y {
		t.Fatalf("near %v far %v", n, f)
	}
}

func TestNotebookSwitchesPages(t *testing.T) {
	switched := make(chan int, 4)
	var nb *TabControlWidget
	TabControl().AssignTo(&nb).AddPage("One", Label("page one")).AddPage("Two", Label("page two")).
		OnSwitch(func() { switched <- nb.Page() })
	tt := tester(t, nb)
	if !tt.HasText("page one") || tt.HasText("page two") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "Two")
	if p := received(t, switched); p != 1 || !tt.HasText("page two") {
		t.Fatalf("page %d, texts %q", p, tt.Texts())
	}
	nb.SetPage(0)
	tt.Frame()
	if !tt.HasText("page one") {
		t.Fatalf("SetPage(0): %q", tt.Texts())
	}
}

// U12: Tabs clamps its choice without OnChange; the widget notices.
func TestNotebookClampedPageIsReported(t *testing.T) {
	switched := make(chan int, 4)
	var nb *TabControlWidget
	TabControl().AssignTo(&nb).AddPage("A", Label("a")).AddPage("B", Label("b")).
		OnSwitch(func() { switched <- nb.Page() })
	tt := tester(t, nb)
	nb.SetPage(5)
	tt.Frame()
	tt.Frame()
	if p := received(t, switched); p != 1 {
		t.Fatalf("clamped page %d, want 1", p)
	}
}

func TestSidebarSwitchesContent(t *testing.T) {
	sb := Sidebar().Add("mail", "Mail", Label("inbox")).Add("cal", "Calendar", Label("today"))
	tt := tester(t, sb)
	if !tt.HasText("inbox") {
		t.Fatalf("first page not shown: %q", tt.Texts())
	}
	click(t, tt, "Calendar")
	if !tt.HasText("today") || sb.Selected() != "cal" {
		t.Fatalf("texts %q, selected %q", tt.Texts(), sb.Selected())
	}
	sb.Remove("cal")
	tt.Frame()
	if tt.HasText("Calendar") {
		t.Fatalf("removed item shown: %q", tt.Texts())
	}
}

func TestCardHidesItsBody(t *testing.T) {
	c := Card().SetTitle(Label("Title")).SetBody(Label("Body"))
	tt := tester(t, c)
	c.ShowBody(false)
	tt.Frame()
	if !tt.HasText("Title") || tt.HasText("Body") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

func TestScrolledSeparatorFlow(t *testing.T) {
	f := FlowPanel(4)
	for _, s := range []string{"one", "two", "three", "four", "five", "six"} {
		f.Add(Label(s))
	}
	tt := tester(t, VBox(0).Add(ScrollPanel(Label("scrolled")).SetSize(300, 100), Separator(), f.SetSize(120, 0)))
	if !tt.HasText("scrolled") {
		t.Fatalf("texts %q", tt.Texts())
	}
	if one, six := find(t, tt, "one"), find(t, tt, "six"); six.Y <= one.Y {
		t.Fatalf("flow did not wrap: one %v six %v", one, six)
	}
}

// A hidden cell leaves a hole; the cells after it stay put.
func TestGridHiddenCellKeepsTheOthersInPlace(t *testing.T) {
	a := Label("A")
	g := Grid(0, 0).Attach(a, 0, 0, 1, 1).Attach(Label("B"), 1, 0, 1, 1).Attach(Label("C"), 0, 1, 1, 1)
	tt := tester(t, g)
	b0, c0 := find(t, tt, "B"), find(t, tt, "C")
	a.SetVisible(false)
	tt.Frame()
	if b, c := find(t, tt, "B"), find(t, tt, "C"); b.X != b0.X || c.Y != c0.Y || c.X != c0.X {
		t.Fatalf("B %v→%v, C %v→%v: cells moved", b0, b, c0, c)
	}
}
func TestFrameIgnoresItsTitleAsItsChild(t *testing.T) {
	l := Label("both")
	tt := tester(t, GroupBox("").SetTitleWidget(l).Add(l)) // a duplicate key panics
	if n := count(tt, "both"); n != 1 {
		t.Fatalf("shown %d times", n)
	}
}

func TestCardIgnoresItsTitleAsItsBody(t *testing.T) {
	l := Label("both")
	tt := tester(t, Card().SetTitle(l).SetBody(l))
	if n := count(tt, "both"); n != 1 {
		t.Fatalf("shown %d times", n)
	}
}

func TestGridAttachOnATakenCellReplacesIt(t *testing.T) {
	g := Grid(0, 0).Attach(Label("old"), 0, 0, 1, 1).Attach(Label("new"), 0, 0, 1, 1)
	tt := tester(t, g)
	mu.Lock()
	n := len(g.cells)
	mu.Unlock()
	if n != 1 || tt.HasText("old") || !tt.HasText("new") {
		t.Fatalf("%d cells, texts %q", n, tt.Texts())
	}
}

// V3: the focus on a notebook's tabs and on a menu button follows each
// widget when its box reorders and gains a sibling before it.
func TestTabsAndMenuButtonFocusFollowTheWidget(t *testing.T) {
	nb := TabControl().AddPage("One", Label("page one")).AddPage("Two", Label("page two"))
	mb := MenuButton("Actions").SetMenu(MenuItem{Text: "Rename"})
	box := VBox(0).Add(nb, mb)
	tt := tester(t, box)
	// Each moves both widgets to a place they have not been.
	reorder := func(ws ...Control) {
		box.Clear().Add(ws...)
		tt.Frame()
	}

	focus(tt, 1) // the tabs
	if !tt.Focused("One") {
		t.Fatal("Tab did not focus the tabs")
	}
	reorder(Label("new"), nb, mb)
	if !tt.Focused("One") {
		t.Fatal("the tabs lost the focus")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if nb.Page() != 1 {
		t.Fatalf("Right on the tabs after the reorder: page %d", nb.Page())
	}

	focus(tt, 1) // the menu button
	if !tt.Focused("Actions") {
		t.Fatal("Tab did not focus the menu button")
	}
	reorder(mb, Label("new"), Label("newer"), nb)
	if !tt.Focused("Actions") {
		t.Fatal("the menu button lost the focus")
	}
	tt.Key(0, ui.KeySpace)
	tt.Frame()
	if got := tt.Menu(); len(got) != 1 || got[0] != "Rename" {
		t.Fatalf("Space on the menu button after the reorder: menu %q", got)
	}
	tt.CloseMenu()
}

// flowLines lays out toggles in a FlowPanel 400 wide and returns their
// boxes, in order, and the panel's.
func flowLines(t *testing.T, justify bool) (items []ui.Rect, panel ui.Rect) {
	t.Helper()
	f := FlowPanel(6).SetSize(400, 0)
	if justify {
		f.Justify()
	}
	names := []string{"go", "native ui", "webview", "typed ipc", "a", "windows", "linux", "macos", "plugins", "tags", "wasm", "cli", "bun", "docs", "x", "the lone last one"}
	for _, s := range names {
		f.Add(Toggle(s))
	}
	tt := tester(t, f)
	for _, s := range names {
		for _, n := range tt.Nodes() {
			if n.Label == s {
				items = append(items, n.Bounds)
			}
		}
	}
	if len(items) != len(names) {
		t.Fatalf("found %d of %d toggles", len(items), len(names))
	}
	// The panel starts where its first item does and is 400 wide.
	return items, ui.Rect{X: items[0].X, Y: items[0].Y, W: 400}
}

// rowsOf groups boxes by their top edge.
func rowsOf(rs []ui.Rect) [][]ui.Rect {
	var out [][]ui.Rect
	for _, r := range rs {
		if n := len(out); n > 0 && out[n-1][0].Y == r.Y {
			out[n-1] = append(out[n-1], r)
		} else {
			out = append(out, []ui.Rect{r})
		}
	}
	return out
}

func TestFlowPanelJustifyFillsEveryLine(t *testing.T) {
	plain, _ := flowLines(t, false)
	just, panel := flowLines(t, true)
	pl, jl := rowsOf(plain), rowsOf(just)
	if len(pl) < 3 {
		t.Fatalf("only %d lines: the test needs wrapping", len(pl))
	}
	if last := pl[len(pl)-1]; len(last) != 1 {
		t.Fatalf("last line has %d items: the test needs a lone one", len(last))
	}
	if len(jl) != len(pl) {
		t.Fatalf("%d lines justified, %d plain: breaks moved", len(jl), len(pl))
	}
	for i, l := range jl {
		if len(l) != len(pl[i]) {
			t.Fatalf("line %d has %d items, plain %d", i, len(l), len(pl[i]))
		}
		if last := l[len(l)-1]; last.X+last.W < panel.X+panel.W-1 || last.X+last.W > panel.X+panel.W+1 {
			t.Errorf("line %d ends at %v, panel's right edge %v", i, last.X+last.W, panel.X+panel.W)
		}
		if first := l[0]; first.X != panel.X {
			t.Errorf("line %d starts at %v, panel at %v", i, first.X, panel.X)
		}
		for j, r := range l {
			// Every item of a line grows by the same amount.
			if d, d0 := r.W-pl[i][j].W, l[0].W-pl[i][0].W; d < d0-0.5 || d > d0+0.5 {
				t.Errorf("item %d of line %d grew by %v, the first by %v", j, i, d, d0)
			}
			if r.W < pl[i][j].W-0.01 {
				t.Errorf("item %d of line %d shrank: %v < %v", j, i, r.W, pl[i][j].W)
			}
			if j > 0 {
				if gap, was := r.X-(l[j-1].X+l[j-1].W), pl[i][j].X-(pl[i][j-1].X+pl[i][j-1].W); gap < was-0.01 || gap > was+0.01 {
					t.Errorf("gap %d of line %d is %v, plain %v", j, i, gap, was)
				}
			}
		}
	}
}

func TestFlowPanelJustifyKeepsToggleTextCentred(t *testing.T) {
	f := FlowPanel(6).SetSize(400, 0).Justify().Add(Toggle("go"), Toggle("native ui"))
	tt := tester(t, f)
	for _, n := range tt.Nodes() {
		if n.Label != "go" && n.Label != "native ui" {
			continue
		}
		txt := find(t, tt, n.Label)
		if d := (txt.X + txt.W/2) - (n.Bounds.X + n.Bounds.W/2); d < -1 || d > 1 {
			t.Errorf("%q text centre is %v off its toggle's", n.Label, d)
		}
	}
}
