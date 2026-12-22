package widget

import (
	"fmt"
	"image/color"
	"strconv"
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/uihook"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// numberedTree has roots Root 0 to Root roots-1, each with kids children
// Node r<i>.<j>.
func numberedTree(roots, kids int) *TreeViewWidget[tnode, string] {
	tv := newTree()
	rs := make([]tnode, roots)
	for i := range rs {
		rs[i] = tnode{"r" + strconv.Itoa(i), "Root " + strconv.Itoa(i)}
	}
	tv.SetRoots(rs)
	for i := range rs {
		ks := make([]tnode, kids)
		for j := range ks {
			id := "r" + strconv.Itoa(i) + "." + strconv.Itoa(j)
			ks[j] = tnode{id, "Node " + id}
		}
		tv.SetChildren(rs[i].id, ks)
	}
	return tv
}

// focusedAccess returns the node assistive technology has the focus on.
func focusedAccess(t *testing.T, tt *Tester) platform.AccessNode {
	t.Helper()
	tree := uihook.AccessTree(tt.Tester)
	for _, n := range tree.Nodes {
		if n.ID == tree.Focus {
			return n
		}
	}
	t.Fatalf("no node has assistive technology's focus (%d)", tree.Focus)
	return platform.AccessNode{}
}

// The node chosen is the one assistive technology sees focused, with how deep
// it is, its place among its siblings and whether it is expanded.
func TestTreeViewFocusIsOnTheNode(t *testing.T) {
	for _, tip := range []string{"", "Files"} {
		tv := fileTree().Expand("A")
		if tip != "" {
			tv.SetTooltip(tip)
		}
		tt := NewTester(t, tv, 300, 200)
		tt.Find(ByRole(ui.RoleTreeItem).Label("Alpha two")).Click()
		n := focusedAccess(t, tt)
		if n.Label != "Alpha two" || n.Level != 2 || n.PosInSet != 2 || n.SetSize != 2 {
			t.Errorf("tooltip %q: focus on %q, level %d, %d of %d: want Alpha two, level 2, 2 of 2", tip, n.Label, n.Level, n.PosInSet, n.SetSize)
		}
		tt.Key(0, ui.KeyUp)
		tt.Key(0, ui.KeyLeft) // to the parent
		n = focusedAccess(t, tt)
		if n.Label != "Alpha" || n.Level != 1 || n.PosInSet != 1 || n.SetSize != 2 || n.States&platform.AccessExpanded == 0 {
			t.Errorf("tooltip %q: after Up and Left, focus on %q, level %d, %d of %d, states %b: want Alpha, level 1, 1 of 2, expanded", tip, n.Label, n.Level, n.PosInSet, n.SetSize, n.States)
		}
		tt.Key(0, ui.KeyLeft) // collapses it
		if n = focusedAccess(t, tt); n.Label != "Alpha" || n.States&platform.AccessExpanded != 0 || n.States&platform.AccessExpandable == 0 {
			t.Errorf("tooltip %q: after Left on Alpha, focus on %q, states %b: want Alpha, expandable, not expanded", tip, n.Label, n.States)
		}
		if tv.IsExpanded("A") {
			t.Errorf("tooltip %q: Left on Alpha left it expanded", tip)
		}
	}
}

// Under a skin the node chosen takes the skin's color while the tree has the
// focus, light or dark as the theme turns, and ui's gray without it, as a
// ListBox's (report-3efix finding 1).
func TestTreeViewChosenRowFollowsTheSkinAndTheFocus(t *testing.T) {
	useCalm(t, true)
	t.Run("plain", func(t *testing.T) { chosenRowFollowsTheSkin(t, numberedTree(10, 0)) })
	t.Run("in columns", func(t *testing.T) {
		chosenRowFollowsTheSkin(t, numberedTree(10, 0).SetColumns("Name", Column[tnode]{Title: "Key", Text: func(n *tnode) string { return n.id }}))
	})
}

func chosenRowFollowsTheSkin(t *testing.T, tv *TreeViewWidget[tnode, string]) {
	tv.SetSelected("r2")
	other := TextBox().SetAccessibleName("other")
	tt := NewTester(t, VBox(4).Add(other, tv.SetSize(300, 200)), 400, 300)
	row := func(label string) color.RGBA {
		t.Helper()
		tt.Settle()
		b := tt.Find(ByRole(ui.RoleTreeItem).Label(label)).Bounds()
		return tt.Image().RGBAAt(int(b.X+b.W-20), int(b.Y+b.H/2))
	}
	same := func(got color.RGBA, want style.Color) bool {
		ground, a := row("Root 0"), float64(want.A)/255
		near := func(g, w, b uint8) bool {
			v := float64(w)*a + float64(b)*(1-a)
			return float64(g) > v-2 && float64(g) < v+2
		}
		return near(got.R, want.R, ground.R) && near(got.G, want.G, ground.G) && near(got.B, want.B, ground.B)
	}
	unfocusedLight := row("Root 2")
	tt.Find(ByRole(ui.RoleTreeItem).Label("Root 2")).Click()
	if got, want := row("Root 2"), skinhook.Get(false).RowSelected; !same(got, want) {
		t.Errorf("light, focused: the chosen row is %v, want the skin's %v", got, want)
	}
	if same(unfocusedLight, skinhook.Get(false).RowSelected) {
		t.Errorf("light, without the focus: the chosen row is the skin's %v, want the theme's gray", unfocusedLight)
	}
	tt.SetDark(true)
	if got, want := row("Root 2"), skinhook.Get(true).RowSelected; !same(got, want) {
		t.Errorf("dark after the tree showed, focused: the chosen row is %v, want the skin's %v", got, want)
	}
	tt.Find(ByLabel("other")).Click()
	if got := row("Root 2"); same(got, skinhook.Get(true).RowSelected) || int(got.R)+int(got.G)+int(got.B) > 3*128 {
		t.Errorf("dark, without the focus: the chosen row is %v, want the dark theme's gray", got)
	}
}

// A tree moved to another box keeps where it was scrolled, the nodes open and
// the node chosen, and the keys go on from it.
func TestTreeViewKeepsItsPlaceAcrossMoves(t *testing.T) {
	tv := numberedTree(5, 40).Expand("r0", "r1")
	a, b := VBox(0), VBox(0)
	a.Add(tv.SetSize(300, 200))
	tt := NewTester(t, HBox(0).Add(a, b), 700, 300)
	tt.Find(ByRole(ui.RoleTreeItem).Label("Root 0")).Click()
	box := tt.Find(ByRole(ui.RoleTreeItem).Label("Root 0")).Bounds()
	tt.Tester.Scroll(ui.Point{X: box.X + 20, Y: box.Y + 20}, 0, 400)
	tt.Settle()
	first := func() (string, float32) {
		for _, n := range tt.Nodes() {
			if n.Role == ui.RoleTreeItem && n.Bounds.H > 0 {
				return n.Label, n.Bounds.Y - tt.Find(ByRole(ui.RoleTree)).Bounds().Y
			}
		}
		return "", 0
	}
	top, dy := first()
	if top == "Root 0" {
		t.Fatalf("the scroll moved nothing: %q at the top", top)
	}
	a.Remove(tv)
	b.Add(tv)
	tt.Settle()
	if got, gotDy := first(); got != top || gotDy != dy {
		t.Errorf("after the move %q at %v shows first, want %q at %v", got, gotDy, top, dy)
	}
	if !tv.IsExpanded("r0") || !tv.IsExpanded("r1") {
		t.Errorf("after the move expanded %v, want r0 and r1", tv.Expanded())
	}
	tt.Find(ByRole(ui.RoleTreeItem).Label(top)).Click()
	tt.Key(0, ui.KeyDown)
	tt.Settle()
	if k, _ := tv.Selected(); k == "" || "Node "+k == top {
		t.Errorf("Down from %q after the move chose %q, want the node after it", top, k)
	}
}

// Setters from other goroutines while the user clicks, opens and checks: run
// under -race. Once all is done the tree shows what the last setters set.
func TestTreeViewWhileSettersRun(t *testing.T) {
	tv := numberedTree(20, 5).CheckBoxes()
	tt := NewTester(t, tv, 300, 800)
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 500 { // ends by itself: a Tester's frame runs what is posted until nothing is
			r := "r" + strconv.Itoa(i%20)
			tv.Expand(r)
			tv.UpdateNode(r, func(n *tnode) { n.name = fmt.Sprint("Root ", i%20, " v", i) })
			tv.SetChecked([]string{r}, i%2 == 0)
			tv.SetSelected(r + ".0")
			tv.Collapse(r)
		}
	})
	for i := range 20 {
		if err := tt.Tester.Click(fmt.Sprint("Root ", i%5)); err != nil {
			// The setters rename the roots as they go: a miss is no failure.
			_ = err
		}
		tt.Key(0, ui.KeyRight)
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeySpace)
	}
	wg.Wait()
	tv.CollapseAll().SetSelected("r19")
	tt.Settle()
	if n, _ := tv.Node("r19"); n.name != "Root 19 v499" || !tt.Find(ByRole(ui.RoleTreeItem).Label("Root 19 v499")).Selected() {
		t.Errorf("Root 19 is %q, want its last name shown chosen", n.name)
	}
}

// A leaf given children after it showed gets its arrow, and a node whose
// children all go loses it.
func TestTreeViewLeafGivenChildrenShowsItsArrow(t *testing.T) {
	tv := fileTree().Expand("A")
	tt := NewTester(t, tv, 300, 200)
	expandable := func(label string) bool {
		t.Helper()
		tt.Settle()
		for _, n := range uihook.AccessTree(tt.Tester).Nodes {
			if n.Label == label {
				return n.States&platform.AccessExpandable != 0
			}
		}
		t.Fatalf("no node %q", label)
		return false
	}
	if expandable("Alpha one") {
		t.Fatal("the leaf Alpha one has an arrow")
	}
	tv.SetChildren("A1", []tnode{{"A11", "Alpha one one"}})
	if !expandable("Alpha one") {
		t.Error("Alpha one given a child has no arrow")
	}
	x, y := arrow(t, tt.Tester, "Alpha one")
	tt.Tester.ClickAt(ui.Point{X: x + 16, Y: y}) // one level in
	tt.Settle()
	if !tv.IsExpanded("A1") || !tt.Has(ByRole(ui.RoleTreeItem).Label("Alpha one one")) {
		t.Errorf("a click on the arrow of Alpha one: expanded %v", tv.Expanded())
	}
	tv.SetChildren("B", nil)
	if expandable("Beta") {
		t.Error("Beta without children has an arrow")
	}
}

// F2 right after SetSelected edits the node the setter chose, before the
// window drew it.
func TestTreeViewF2RightAfterASetter(t *testing.T) {
	edits := make(chan string, 8)
	keep := true
	tv := editTree(edits, &keep)
	tt := tester(t, tv)
	click(t, tt, "Beta")
	tv.SetSelected("A")
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	tt.Type("Zed")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := soon(t, edits); got != "A Zed" {
		t.Fatalf("F2 after SetSelected(A): OnAfterLabelEdit got %q, want A Zed", got)
	}
}

// An UpdateNode of the node being edited leaves what the user typed: Enter
// keeps it.
func TestTreeViewLabelEditSurvivesAnUpdate(t *testing.T) {
	edits := make(chan string, 8)
	keep := true
	tv := editTree(edits, &keep)
	tt := tester(t, tv)
	click(t, tt, "Beta")
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	tt.Type("Zed")
	tt.Frame()
	tv.UpdateNode("B", func(n *tnode) { n.name = "Beta two" })
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := soon(t, edits); got != "B Zed" {
		t.Fatalf("Enter after an UpdateNode: OnAfterLabelEdit got %q, want B Zed", got)
	}
}
