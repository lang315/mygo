package widget

// The review of TreeView's port: each test asserts the fork's (cdfe43403)
// behaviour, in plain and in columns where both have it.

import (
	"fmt"
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

// treeEvents records a tree's events, as "exp:k", "col:k", "sel:k:ok",
// "chk:k:on" and "act:k".
type treeEvents struct {
	mu sync.Mutex
	ev []string
}

func (r *treeEvents) add(f string, a ...any) {
	r.mu.Lock()
	r.ev = append(r.ev, fmt.Sprintf(f, a...))
	r.mu.Unlock()
}

// take returns the events posted so far, and forgets them.
func (r *treeEvents) take() []string {
	<-posted()
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.ev
	r.ev = nil
	return e
}

func recordTree(tv *TreeViewWidget[tnode, string]) *treeEvents {
	r := &treeEvents{}
	tv.OnExpand(func(k string) { r.add("exp:%s", k) }).
		OnCollapse(func(k string) { r.add("col:%s", k) }).
		OnSelect(func(k string, ok bool) { r.add("sel:%s:%v", k, ok) }).
		OnCheck(func(k string, on bool) { r.add("chk:%s:%v", k, on) }).
		OnActivate(func(k string) { r.add("act:%s", k) })
	return r
}

// fiveRoots has roots R0 to R4 (Root 0 to Root 4), each with children Rn.0 to
// Rn.2 (Kid n.0 to Kid n.2); R1.1 has R1.1.a and R1.1.b (Leaf a, Leaf b).
// In columns, a second column shows the key.
func fiveRoots(columns bool) *TreeViewWidget[tnode, string] {
	tv := newTree()
	var roots []tnode
	for i := range 5 {
		roots = append(roots, tnode{fmt.Sprintf("R%d", i), fmt.Sprintf("Root %d", i)})
	}
	tv.SetRoots(roots)
	for i := range 5 {
		var kids []tnode
		for j := range 3 {
			kids = append(kids, tnode{fmt.Sprintf("R%d.%d", i, j), fmt.Sprintf("Kid %d.%d", i, j)})
		}
		tv.SetChildren(fmt.Sprintf("R%d", i), kids)
	}
	tv.SetChildren("R1.1", []tnode{{"R1.1.a", "Leaf a"}, {"R1.1.b", "Leaf b"}})
	if columns {
		tv.SetColumns("Name", Column[tnode]{Title: "Key", Text: func(n *tnode) string { return n.id }})
	}
	return tv
}

// runAway runs fn on another goroutine, and waits for it.
func runAway(fn func()) {
	done := make(chan struct{})
	go func() { fn(); close(done) }()
	<-done
}

// clickPoint clicks at x, y as a user does, with no frame between the setters
// before it and the click.
func clickPoint(tt *ui.Tester, x, y float32) {
	tt.ClickAt(ui.Point{X: x, Y: y})
	tt.Frame()
}

func pressAt(tt *ui.Tester, mods ui.Modifiers, x, y float32) {
	tt.Press(ui.Point{X: x, Y: y}, mods)
	tt.Release(ui.Point{X: x, Y: y})
	tt.Frame()
}

// arrowOf returns where the arrow of the node shown as label is, in plain or
// in columns.
func arrowOf(t *testing.T, tt *ui.Tester, label string, columns bool) (x, y float32) {
	t.Helper()
	if !columns {
		return arrow(t, tt, label)
	}
	a, ok := tt.AccessByRole(ui.RoleTreeItem, label)
	if !ok {
		t.Fatalf("no tree item %q", label)
	}
	return a.Bounds.X + 16, a.Bounds.Y + a.Bounds.H/2
}

// A click on a node's arrow right after a setter opened or closed it from
// another goroutine starts from what the setter set.
func TestTreeViewArrowClickRightAfterASetter(t *testing.T) {
	for _, cols := range []bool{false, true} {
		tv := fiveRoots(cols)
		r := recordTree(tv)
		tt := tester(t, tv)
		x, y := arrowOf(t, tt, "Root 4", cols)
		runAway(func() { tv.Expand("R4") })
		clickPoint(tt, x, y)
		if ev := r.take(); tv.IsExpanded("R4") || !slices.Contains(ev, "col:R4") {
			t.Errorf("columns=%v: Expand from a goroutine, then a click on the arrow: expanded %v, events %v; want R4 closed and OnCollapse(R4)",
				cols, tv.Expanded(), ev)
		}
		runAway(func() { tv.Collapse("R4") })
		clickPoint(tt, x, y)
		if ev := r.take(); !tv.IsExpanded("R4") || !slices.Contains(ev, "exp:R4") {
			t.Errorf("columns=%v: Collapse from a goroutine, then a click on the arrow: expanded %v, events %v; want R4 open and OnExpand(R4)",
				cols, tv.Expanded(), ev)
		}
	}
}

// Shift with the arrows, Home and End moves the one node chosen, and Cmd+A
// chooses the last node, as on the fork, whose tree chose with a list
// choosing several and kept the newest.
func TestTreeViewShiftKeysAndSelectAllMoveTheOneChoice(t *testing.T) {
	for _, cols := range []bool{false, true} {
		for _, c := range []struct {
			name string
			mods ui.Modifiers
			k    ui.Key
			want string
		}{
			{"Shift+Down", ui.Shift, ui.KeyDown, "R2"}, {"Shift+Up", ui.Shift, ui.KeyUp, "R0"},
			{"Shift+End", ui.Shift, ui.KeyEnd, "R4"}, {"Shift+Home", ui.Shift, ui.KeyHome, "R0"},
			{"Cmd+A", ui.Cmd, ui.KeyA, "R4"},
		} {
			tv := fiveRoots(cols)
			r := recordTree(tv)
			tt := tester(t, tv)
			click(t, tt, "Root 1")
			r.take()
			tt.Key(c.mods, c.k)
			tt.Frame()
			k, _ := tv.Selected()
			if ev := r.take(); k != c.want || !slices.Equal(ev, []string{"sel:" + c.want + ":true"}) {
				t.Errorf("columns=%v: %s from R1: Selected %q, events %v; want %q and its OnSelect", cols, c.name, k, ev, c.want)
			}
		}
	}
}

// Cmd-click on the node chosen chooses none, and OnSelect says so; a Cmd-click
// on another node chooses it.
func TestTreeViewCmdClickOnTheChosenNodeChoosesNone(t *testing.T) {
	for _, cols := range []bool{false, true} {
		tv := fiveRoots(cols)
		r := recordTree(tv)
		tt := tester(t, tv)
		click(t, tt, "Root 1")
		r.take()
		tt.Advance(2 * time.Second)
		b := find(t, tt, "Root 1")
		pressAt(tt, ui.Cmd, b.X+b.W/2, b.Y+b.H/2)
		if _, ok := tv.Selected(); ok {
			t.Errorf("columns=%v: Cmd-click on the chosen node left it chosen", cols)
		}
		if ev := r.take(); !slices.Equal(ev, []string{"sel::false"}) {
			t.Errorf("columns=%v: Cmd-click on the chosen node: events %v, want [sel::false]", cols, ev)
		}
		tt.Advance(2 * time.Second)
		b = find(t, tt, "Root 3")
		pressAt(tt, ui.Cmd, b.X+b.W/2, b.Y+b.H/2)
		if k, _ := tv.Selected(); k != "R3" {
			t.Errorf("columns=%v: Cmd-click on Root 3 chose %q, want R3", cols, k)
		}
		if ev := r.take(); !slices.Equal(ev, []string{"sel:R3:true"}) {
			t.Errorf("columns=%v: Cmd-click on Root 3: events %v, want [sel:R3:true]", cols, ev)
		}
	}
}

// The arrow closing the parent of the node chosen fires OnCollapse, then
// OnSelect of the parent.
func TestTreeViewArrowClosingTheChoicesParentCollapsesFirst(t *testing.T) {
	for _, cols := range []bool{false, true} {
		tv := fiveRoots(cols)
		r := recordTree(tv)
		tt := tester(t, tv)
		tv.Expand("R1")
		tt.Frame()
		click(t, tt, "Kid 1.1")
		r.take()
		x, y := arrowOf(t, tt, "Root 1", cols)
		clickPoint(tt, x, y)
		if ev := r.take(); !slices.Equal(ev, []string{"col:R1", "sel:R1:true"}) {
			t.Errorf("columns=%v: the arrow closes the chosen node's parent: events %v, want [col:R1 sel:R1:true]", cols, ev)
		}
	}
}

// Under a skin, a row in columns is the skin's RowHeight high, as without.
func TestTreeViewColumnsRowsTakeTheSkinsHeight(t *testing.T) {
	useCalm(t, true)
	t.Cleanup(func() { useCalm(t, false) })
	plain := tester(t, fiveRoots(false))
	cols := tester(t, fiveRoots(true))
	a, _ := plain.AccessByRole(ui.RoleTreeItem, "Root 1")
	b, _ := cols.AccessByRole(ui.RoleTreeItem, "Root 1")
	if a.Bounds.H != 30 || b.Bounds.H != 30 {
		t.Errorf("under the calm skin: a row is %v high without columns, %v in columns; want the skin's 30", a.Bounds.H, b.Bounds.H)
	}
}

// chosenColor returns the color of the right end of the chosen row label.
func chosenColor(tt *ui.Tester, role ui.AccessRole, label string) string {
	tt.Frame()
	tt.Frame()
	a, ok := tt.AccessByRole(role, label)
	if !ok {
		return "no row " + label
	}
	p := tt.Image().RGBAAt(int(a.Bounds.X+a.Bounds.W-20), int(a.Bounds.Y+a.Bounds.H/2))
	return fmt.Sprintf("%02x%02x%02x", p.R, p.G, p.B)
}

// In an inactive window the chosen row shows as a ListBox's does: as the
// fork's, both keep the color they had with the focus (review 3g's decision
// for every list, which reverses review 3f's gray).
func TestTreeViewInactiveWindowShowsTheChoiceAsAListBox(t *testing.T) {
	for _, calm := range []bool{false, true} {
		useCalm(t, calm)
		lb := newListBox().SetItems([]litem{{"a", "Item A"}, {"b", "Item B"}})
		tl := tester(t, lb)
		click(t, tl, "Item B")
		tl.SetFocused(false)
		list := chosenColor(tl, ui.RoleListItem, "Item B")
		for _, cols := range []bool{false, true} {
			tv := fiveRoots(cols)
			tt := tester(t, tv)
			click(t, tt, "Root 2")
			active := chosenColor(tt, ui.RoleTreeItem, "Root 2")
			tt.SetFocused(false)
			if got := chosenColor(tt, ui.RoleTreeItem, "Root 2"); got != list || got != active {
				t.Errorf("calm=%v columns=%v: the window inactive, the chosen row is %s (%s active); want the ListBox's %s",
					calm, cols, got, active, list)
			}
		}
	}
	useCalm(t, false)
}

// Each level is indented as on the fork: the arrow of a node, or the text of
// a leaf, starts where it did (from the row's left).
func TestTreeViewLevelsIndentAsTheForks(t *testing.T) {
	for _, c := range []struct {
		name string
		tv   *TreeViewWidget[tnode, string]
		want string
	}{
		{"plain", fiveRoots(false), "11 31 65"},
		{"label edit", fiveRoots(false).SetLabelEdit(true), "11 31 65"},
		{"check boxes", fiveRoots(false).CheckBoxes(), "11 31 64"},
	} {
		c.tv.Expand("R1", "R1.1")
		tt := tester(t, c.tv)
		var got []string
		for _, n := range []string{"Root 1", "Kid 1.1", "Leaf a"} {
			a, _ := tt.AccessByRole(ui.RoleTreeItem, n)
			got = append(got, fmt.Sprint(inkStart(tt, a.Bounds, int(a.Bounds.X)+2)-int(a.Bounds.X)))
		}
		if s := fmt.Sprint(got); s != "["+c.want+"]" {
			t.Errorf("%s: ink starts at %s on levels 1 to 3, want [%s]", c.name, s, c.want)
		}
	}
}

// With label edit on, a slow second click on the chosen node edits it only on
// its text, not on the empty rest of the row.
func TestTreeViewSlowClickEditsOnlyOnTheText(t *testing.T) {
	slow := func(at func(tt *ui.Tester) (float32, float32)) []string {
		edits := make(chan string, 8)
		keep := true
		tv := editTree(edits, &keep)
		tt := tester(t, tv)
		for range 2 {
			x, y := at(tt)
			clickPoint(tt, x, y)
			tt.Advance(time.Second)
			tt.Frame()
		}
		tt.Type("Gamma")
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
		<-posted()
		var got []string
		for len(edits) > 0 {
			got = append(got, <-edits)
		}
		return got
	}
	if got := slow(func(tt *ui.Tester) (float32, float32) { return nodeTextAt(t, tt, "Beta") }); !slices.Equal(got, []string{"B Gamma"}) {
		t.Errorf("two slow clicks on the text of Beta, then Gamma and Enter: edits %v, want [B Gamma]", got)
	}
	if got := slow(func(tt *ui.Tester) (float32, float32) {
		r := find(t, tt, "Beta")
		a, _ := tt.AccessByRole(ui.RoleTreeItem, "Beta")
		return a.Bounds.X + a.Bounds.W - 30, r.Y + r.H/2
	}); len(got) != 0 {
		t.Errorf("two slow clicks on the empty right of Beta's row, then Gamma and Enter: edits %v, want none", got)
	}
}

// Shift-click on an arrow opens that node alone, on every system: Alt-click
// opens all inside (the keys keep ui's Shift off the Mac).
func TestTreeViewShiftClickOnAnArrowOpensTheNodeAlone(t *testing.T) {
	tv := fiveRoots(false)
	r := recordTree(tv)
	tt := tester(t, tv)
	x, y := arrow(t, tt, "Root 1")
	pressAt(tt, ui.Shift, x, y)
	if ev := r.take(); !slices.Equal(tv.Expanded(), []string{"R1"}) || !slices.Equal(ev, []string{"exp:R1"}) {
		t.Errorf("Shift-click on Root 1's arrow: expanded %v, events %v; want R1 alone", tv.Expanded(), ev)
	}
}

// Page Down and Page Up move the choice by the rows a page shows, as on the
// fork: off the Mac (on the Mac they only scroll). Down goes to the last row
// that shows whole, then a page of the box's height further; up to the first
// that shows whole. The rows' pitch is the system font's: 24 on macOS, which
// gives the fork's r0.22, r0.47, r0.24; 25 on Linux.
func TestTreeViewPageKeysMoveAsTheForks(t *testing.T) {
	tv := numberedTree(3, 60).ExpandAll()
	tt := tester(t, tv)
	click(t, tt, "Root 0")
	box, ok1 := tt.AccessByRole(ui.RoleTree, "")
	root, ok2 := tt.AccessByRole(ui.RoleTreeItem, "Root 0")
	a, ok3 := tt.AccessByRole(ui.RoleTreeItem, "Node r0.0")
	b, ok4 := tt.AccessByRole(ui.RoleTreeItem, "Node r0.1")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatal("no tree, Root 0, Node r0.0 or Node r0.1 to measure")
	}
	// In DIPs, as the list counts whole rows: the pitch is fractional off
	// macOS and Linux (Windows' system font).
	pitch, frame := b.Bounds.Y-a.Bounds.Y, root.Bounds.Y-box.Bounds.Y
	whole := func(y float32) int { return int(math.Floor(float64(y / pitch))) }
	fit := whole(box.Bounds.H - 2*frame) // rows that show whole
	down := fit - 1                      // the last of them, Root 0 being row 0
	further := whole(float32(down)*pitch + box.Bounds.H)
	node := func(row int) string { return fmt.Sprint("r0.", row-1) }
	want := []string{node(down), node(further), node(further - down)}
	if platform.MacKeys {
		want = []string{"r0", "r0", "r0"}
	}
	var got []string
	for _, k := range []ui.Key{ui.KeyPageDown, ui.KeyPageDown, ui.KeyPageUp} {
		tt.Key(0, k)
		tt.Frame()
		s, _ := tv.Selected()
		got = append(got, s)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Page Down, Page Down, Page Up from Root 0 chose %v, want %v", got, want)
	}
}

// A label edit open as the tree moves to another place, or as its page hides
// and shows again, stays open with what the user typed: Enter then keeps it,
// and nothing was committed meanwhile.
func TestTreeViewKeepsAnOpenLabelEditAcrossMovesAndPages(t *testing.T) {
	type host struct {
		name string
		make func(tv Control) (Control, func())
	}
	move := func(tv Control) (Control, func()) {
		a, b := VBox(0), VBox(0)
		a.Add(tv)
		return HBox(0).Add(a, b), func() { a.Remove(tv); b.Add(tv) }
	}
	hosts := []host{{"move", move}, {"move in columns", move}}
	var tt *Tester
	for _, h := range pageHosts {
		hosts = append(hosts, host{h.name, func(tv Control) (Control, func()) {
			w, show := h.make(tv, Label("other"))
			return w, func() {
				show(1)
				tt.Settle()
				if !tt.Tester.HasText("other") {
					t.Fatalf("%s: the other page does not show", h.name)
				}
				show(0)
			}
		}})
	}
	for _, h := range hosts {
		t.Run(h.name, func(t *testing.T) {
			edits := make(chan string, 8)
			keep := true
			tv := editTree(edits, &keep)
			if h.name == "move in columns" {
				tv.SetColumns("Name", Column[tnode]{Title: "Key", Text: func(n *tnode) string { return n.id }})
			}
			w, away := h.make(tv.SetSize(300, 200))
			tt = NewTester(t, w, 700, 300)
			tt.Find(ByRole(ui.RoleTreeItem).Label("Beta")).Click()
			tt.Key(0, ui.KeyF2)
			tt.Settle()
			tt.Type("Zed")
			tt.Settle()
			away()
			tt.Settle()
			quietEdits(t, edits, "the move")
			tt.Type("ra")
			tt.Key(0, ui.KeyEnter)
			tt.Settle()
			if got := soon(t, edits); got != "B Zedra" {
				t.Fatalf("Enter after the move: OnAfterLabelEdit got %q, want B Zedra", got)
			}
		})
	}
}
