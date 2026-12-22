package widget

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/uihook"
	"github.com/egoist/mygo/ui"
)

// TB is what the testers need of a test: *testing.T and *testing.B.
type TB interface {
	Helper()
	Fatalf(format string, args ...any)
	Cleanup(func())
}

// Tester drives widgets without a window, for tests: a ui.Tester that
// finds them as assistive technology does, by label or role, and acts on
// them as the user would.
//
//	tt := widget.NewTester(t, form, 0, 0)
//	tt.Find(widget.ByLabel("Name")).Type("Ada")
//	tt.Find(widget.ByLabel("OK")).Click()
//
// A Tester embeds the *ui.Tester under it, so its Frame, Key, Texts and
// the rest work on the same window. Its methods fail the test (Fatalf)
// where a user could not do what they ask, and say why. Drive each from one
// goroutine and do not run them in parallel: see ui.Tester.
type Tester struct {
	*ui.Tester
	tb   TB
	w, h int
	form *Form // TestForm's
	c    *ui.Context
}

// NewTester returns a Tester of c in a window of w by h DIPs (0 for 600
// by 800), closed as the test ends (t.Cleanup).
func NewTester(t TB, c Control, w, h int) *Tester { return newTester(t, View(c), w, h) }

func newTester(t TB, view func(), w, h int) *Tester {
	if w <= 0 {
		w = 600
	}
	if h <= 0 {
		h = 800
	}
	tt := &Tester{tb: t, w: w, h: h}
	tt.Tester = ui.NewTester(func() { tt.c = ui.Current(); view() }, float32(w), float32(h))
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt
}

func (t *Tester) fatalf(format string, args ...any) {
	t.tb.Helper()
	t.tb.Fatalf(format, args...)
}

// SetSize resizes the window, in DIPs, as ui.Tester.Resize does.
func (t *Tester) SetSize(w, h int) {
	t.Tester.Resize(float32(w), float32(h))
	t.w, t.h = w, h
}

// Settle runs what was posted to the event goroutine and draws a frame,
// again and again until a round posts no work of its own: what a handler
// posts, or the frame, runs before it returns. It waits for a quiet event
// queue, counting every Post of the process: a program that posts nonstop
// (a goroutine posting every few microseconds) fails the test after 100
// rounds with "still posting", and the test should Frame instead. Every
// action of a Node settles. Do not call it from a handler, which runs on
// that goroutine.
func (t *Tester) Settle() {
	t.tb.Helper()
	for round := 0; round < 100; round++ {
		before := postCount()
		done := make(chan struct{})
		Post(func() { close(done) })
		<-done
		if w := windowOf(t.c); w != nil {
			w.catchUp() // what it put off for its frames to come (window.come)
		}
		t.Frame()
		if postCount() == before+1 { // the marker alone
			return
		}
	}
	t.fatalf("Settle: the app is still posting work after 100 rounds")
}

// Query says which element to find: ByLabel and ByRole make one, and
// Label, Role and Nth narrow it.
type Query struct {
	role     ui.AccessRole
	hasRole  bool
	label    string
	hasLabel bool
	nth      int
	hasNth   bool
}

// ByLabel matches the elements named s: a button's text, a field's label,
// a text shown. The match is exact and case-sensitive.
func ByLabel(s string) Query { return Query{label: s, hasLabel: true} }

// ByRole matches the elements of a role (ui.RoleButton, ui.RoleTextField).
func ByRole(r ui.AccessRole) Query { return Query{role: r, hasRole: true} }

// Label narrows q to the elements named s.
func (q Query) Label(s string) Query { q.label, q.hasLabel = s, true; return q }

// Role narrows q to the elements of a role.
func (q Query) Role(r ui.AccessRole) Query { q.role, q.hasRole = r, true; return q }

// Nth picks the i-th element (from 0) of those q matches, in tree order.
func (q Query) Nth(i int) Query { q.nth, q.hasNth = i, true; return q }

func (q Query) matches(n TestNode) bool {
	return (!q.hasRole || n.Role == q.role) && (!q.hasLabel || n.Label == q.label)
}

func (q Query) String() string {
	s := "element"
	if q.hasRole {
		s = roleName(q.role)
	}
	if q.hasLabel {
		s += fmt.Sprintf(" labeled %q", q.label)
	}
	return s
}

// TestNode is an element of the last frame as assistive technology sees it
// (Tester.Nodes).
type TestNode struct {
	// ID identifies the element from frame to frame.
	ID   uint64
	Role ui.AccessRole
	// Label names the element, Value is the text of a field or the value
	// of a control that has one.
	Label, Value string
	// Bounds is the visible box, in DIPs.
	Bounds ui.Rect
	// Min, Max and Now are the range and value of a slider or progress.
	Min, Max, Now float64
	// The states of the element. The tab chosen is Checked, and Selected.
	Disabled, Checked, Mixed, Selected, Expanded, ReadOnly, Focused bool
	// Scrolls is set on an element inside a scroll area, which
	// Tester.ScrollIntoView brings into view; Bounds is empty while it is out.
	Scrolls bool
	// focusable says that it takes the keyboard focus: ui gives assistive
	// technology's focus to any element.
	focusable bool
}

// Nodes returns the elements of the last frame as assistive technology
// sees them, in tree order: a copy, which a test may change.
func (t *Tester) Nodes() []TestNode {
	tree, shown := uihook.AccessTree(t.Tester), t.AccessAll()
	out := make([]TestNode, len(tree.Nodes))
	for i, n := range tree.Nodes {
		a := shown[i]
		out[i] = TestNode{
			ID: n.ID, Role: n.Role, Label: n.Label, Value: n.Value, Bounds: a.Bounds,
			Min: n.Min, Max: n.Max, Now: n.Now,
			Disabled: a.Disabled, Checked: a.Checked || n.Role == ui.RoleTab && a.Selected, Mixed: a.Mixed, Selected: a.Selected,
			Expanded: a.Expanded, ReadOnly: a.ReadOnly, Focused: a.Focused,
			Scrolls: n.Actions&platform.ActionScrollIntoView != 0, focusable: n.States&platform.AccessFocusable != 0,
		}
		// The window's edges clip nothing: what only they cut keeps its box. A
		// scroll area cuts what it holds, though its edge is the window's.
		box := ui.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)}
		in := t.inWindow(box)
		gone := in == ui.Rect{} && (a.Bounds.W <= 0 || a.Bounds.H <= 0) && !out[i].Scrolls
		if gone || !out[i].Scrolls && in != (ui.Rect{}) && a.Bounds == in {
			out[i].Bounds = box
		}
	}
	return out
}

// inWindow returns the part of r in the window, the zero Rect for none.
func (t *Tester) inWindow(r ui.Rect) ui.Rect {
	x, y := max(r.X, 0), max(r.Y, 0)
	w, h := min(r.X+r.W, float32(t.w))-x, min(r.Y+r.H, float32(t.h))-y
	if w <= 0 || h <= 0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x, Y: y, W: w, H: h}
}

// ScrollIntoView scrolls the areas around the element with this ID (of
// Nodes) to show it, as assistive technology does, and draws a frame.
func (t *Tester) ScrollIntoView(id uint64) { t.AccessAction(id, platform.AccessScrollIntoView) }

// FocusNode gives the keyboard focus to the element with this ID (of
// Nodes) as assistive technology does, without pressing it, and draws a
// frame. A row of a list that chooses rows is chosen by it.
func (t *Tester) FocusNode(id uint64) { t.AccessAction(id, platform.AccessFocus) }

// matching returns the nodes q matches before Nth picks one.
func (t *Tester) matching(q Query) []TestNode {
	t.Frame()
	var out []TestNode
	for _, n := range t.Nodes() {
		if q.matches(n) {
			out = append(out, n)
		}
	}
	return out
}

// FindAll returns every element q matches, in tree order (all of them
// where q has Nth).
func (t *Tester) FindAll(q Query) []*Node {
	var out []*Node
	for _, n := range t.matching(q) {
		out = append(out, &Node{t: t, id: n.ID, role: n.Role, label: n.Label})
	}
	return out
}

// Has reports whether an element matches q.
func (t *Tester) Has(q Query) bool {
	n := len(t.matching(Query{role: q.role, hasRole: q.hasRole, label: q.label, hasLabel: q.hasLabel}))
	return n > 0 && (!q.hasNth || q.nth >= 0 && q.nth < n)
}

// Find returns the one element q matches, and fails the test when none
// does or several do, listing what it found.
func (t *Tester) Find(q Query) *Node {
	t.tb.Helper()
	all := t.matching(Query{role: q.role, hasRole: q.hasRole, label: q.label, hasLabel: q.hasLabel})
	switch {
	case q.hasNth && q.nth >= 0 && q.nth < len(all):
		all = all[q.nth : q.nth+1]
	case q.hasNth:
		t.fatalf("Nth(%d) of the %d %s (found: %s)", q.nth, len(all), q, t.found(q))
	case len(all) == 0:
		t.fatalf("no %s (found: %s)", q, t.found(q))
	case len(all) > 1:
		t.fatalf("%d elements match %s (found: %s)", len(all), q, t.found(q))
	}
	n := all[0]
	return &Node{t: t, id: n.ID, role: n.Role, label: n.Label}
}

// found lists the elements near a query that failed: those of its role,
// or the named ones when it has none.
func (t *Tester) found(q Query) string {
	var have []string
	for _, n := range t.Nodes() {
		if q.hasRole && n.Role != q.role || !q.hasRole && n.Label == "" {
			continue
		}
		have = append(have, fmt.Sprintf("%s %q", roleName(n.Role), n.Label))
		if len(have) == 12 {
			have = append(have, "...")
			break
		}
	}
	if len(have) == 0 {
		return "none"
	}
	return strings.Join(have, ", ")
}

// Node is an element a Tester found. Its reads and actions look it up
// again by its identity in the last frame, so they follow what the app
// did to it; the test fails if it is gone, or if its role or label are no
// longer the ones it was found with (Label still reads what it shows).
type Node struct {
	t     *Tester
	id    uint64
	role  ui.AccessRole
	label string
}

func (n *Node) String() string { return fmt.Sprintf("%s %q", roleName(n.role), n.label) }

// find returns the element with this node's identity in the last frame.
func (n *Node) find() (TestNode, bool) {
	n.t.Frame()
	for _, x := range n.t.Nodes() {
		if x.ID == n.id {
			return x, true
		}
	}
	return TestNode{}, false
}

// live returns the node as the last frame shows it. Identities of the
// parts of a widget are those of their places, so an element that is gone
// can leave its identity to another: the node must still be what it was
// found as, a role and a label, or the test fails.
func (n *Node) live() TestNode {
	n.t.tb.Helper()
	x, ok := n.find()
	switch {
	case !ok:
		n.t.fatalf("%s is no longer shown", n)
	case x.Role != n.role || x.Label != n.label:
		n.t.fatalf("%s is no longer shown (now %s %q)", n, roleName(x.Role), x.Label)
	}
	return x
}

// Role returns the element's role; Label its name; Value the text of a
// field or the value of a control that has one.
func (n *Node) Role() ui.AccessRole { return n.role }
func (n *Node) Label() string {
	n.t.tb.Helper()
	x, ok := n.find()
	if !ok || x.Role != n.role {
		n.t.fatalf("%s is no longer shown", n)
	}
	return x.Label
}
func (n *Node) Value() string   { n.t.tb.Helper(); return n.live().Value }
func (n *Node) Bounds() ui.Rect { n.t.tb.Helper(); return n.live().Bounds }
func (n *Node) Checked() bool   { n.t.tb.Helper(); return n.live().Checked }
func (n *Node) Selected() bool  { n.t.tb.Helper(); return n.live().Selected }
func (n *Node) Disabled() bool  { n.t.tb.Helper(); return n.live().Disabled }
func (n *Node) Focused() bool   { n.t.tb.Helper(); return n.live().Focused }
func (n *Node) Min() float64    { n.t.tb.Helper(); return n.live().Min }
func (n *Node) Max() float64    { n.t.tb.Helper(); return n.live().Max }
func (n *Node) Now() float64    { n.t.tb.Helper(); return n.live().Now }

// target returns the center of the visible part of the element, failing
// the test where a user could not click it: it is disabled, hidden, or
// outside the window. An element scrolled out of view is scrolled to first.
func (n *Node) target(what string) (x, y float32) {
	n.t.tb.Helper()
	l := n.live()
	if l.Disabled {
		n.t.fatalf("cannot %s %s: it is disabled", what, n)
	}
	if (l.Bounds.W <= 0 || l.Bounds.H <= 0) && l.Scrolls {
		n.t.ScrollIntoView(l.ID)
		l = n.live()
	}
	if l.Bounds.W <= 0 || l.Bounds.H <= 0 {
		n.t.fatalf("cannot %s %s: nothing of it is visible", what, n)
	}
	x, y = l.Bounds.X+l.Bounds.W/2, l.Bounds.Y+l.Bounds.H/2
	if x < 0 || y < 0 || x >= float32(n.t.w) || y >= float32(n.t.h) {
		n.t.fatalf("cannot %s %s: it is at (%v, %v), outside the window", what, n, x, y)
	}
	return x, y
}

// Click clicks the middle of the element, then settles. The same goes for
// the other actions, which return the node to read from.
func (n *Node) Click() *Node {
	n.t.tb.Helper()
	x, y := n.target("click")
	n.t.ClickAt(ui.Point{X: x, Y: y})
	n.t.Settle()
	return n
}

// DoubleClick clicks it twice, within the double-click interval.
func (n *Node) DoubleClick() *Node {
	n.t.tb.Helper()
	x, y := n.target("double-click")
	n.t.ClickAt(ui.Point{X: x, Y: y})
	n.t.ClickCount(ui.Point{X: x, Y: y}, 2)
	n.t.Settle()
	return n
}

// RightClick opens its context menu, as the user would.
func (n *Node) RightClick() *Node {
	n.t.tb.Helper()
	x, y := n.target("right-click")
	n.t.RightClickAt(ui.Point{X: x, Y: y})
	n.t.Settle()
	return n
}

// Focus gives the element the keyboard focus, as assistive technology
// does, without pressing it: a button or a check box is not activated.
func (n *Node) Focus() *Node {
	n.t.tb.Helper()
	l := n.live()
	if l.Disabled {
		n.t.fatalf("cannot focus %s: it is disabled", n)
	}
	if !l.Focused && !l.focusable {
		n.t.fatalf("%s cannot take the keyboard focus", n)
	}
	if !l.Focused {
		n.t.FocusNode(n.id)
		n.t.Settle()
		if !n.live().Focused {
			n.t.fatalf("%s cannot take the keyboard focus", n)
		}
	}
	return n
}

// Type focuses the element and types s. In a text field, the text goes
// where the caret is when the field takes the focus (see the docs).
func (n *Node) Type(s string) *Node {
	n.t.tb.Helper()
	n.Focus()
	n.t.Tester.Type(s)
	n.t.Settle()
	return n
}

// Key focuses the element and presses a key.
func (n *Node) Key(mods ui.Modifiers, key ui.Key) *Node {
	n.t.tb.Helper()
	n.Focus()
	n.t.Tester.Key(mods, key)
	n.t.Settle()
	return n
}

var roleNames = map[ui.AccessRole]string{
	ui.RoleGroup: "group", ui.RoleText: "text", ui.RoleButton: "button", ui.RoleLink: "link", ui.RoleCheckBox: "check box",
	ui.RoleRadio: "radio button", ui.RoleSwitch: "switch", ui.RoleSlider: "slider", ui.RoleProgress: "progress bar",
	ui.RoleTextField: "text field", ui.RoleImage: "image", ui.RoleList: "list", ui.RoleScroll: "scroll area", ui.RoleDialog: "dialog",
	ui.RolePopup: "popup", ui.RoleTooltip: "tooltip", ui.RolePopUpButton: "pop-up button", ui.RoleTabList: "tab list", ui.RoleTab: "tab",
	ui.RoleSplitter: "splitter", ui.RoleStatus: "status", ui.RoleTable: "table", ui.RoleRow: "row", ui.RoleCell: "cell",
	ui.RoleColumnHeader: "column header", ui.RoleTree: "tree", ui.RoleTreeItem: "tree item", ui.RoleListItem: "list item",
	ui.RoleMenuButton: "menu button", ui.RoleToolbar: "toolbar", ui.RoleRadioGroup: "radio group", ui.RoleToggleButton: "toggle button",
	ui.RoleComboBox: "combo box", ui.RoleDisclosure: "disclosure", ui.RoleMeter: "meter", ui.RoleStepper: "stepper",
	ui.RoleColorWell: "color well", ui.RoleAlertDialog: "alert dialog", ui.RoleMenu: "menu", ui.RoleMenuBar: "menu bar",
	ui.RoleMenuItem: "menu item", ui.RoleMenuItemCheckBox: "menu item", ui.RoleMenuItemRadio: "menu item", ui.RoleHeading: "heading",
}

func roleName(r ui.AccessRole) string {
	if s, ok := roleNames[r]; ok {
		return s
	}
	return fmt.Sprintf("role %d", r)
}
