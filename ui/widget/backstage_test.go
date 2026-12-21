package widget

import (
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// stageKit is the ribbon of the cases (ribbonKit) with a Backstage titled
// "File": the page Info, the command Save, a separator, the page Print and
// the command Exit. saved, exited and closed count Save's, Exit's and
// OnClosed's runs.
type stageKit struct {
	*ribbonKit
	s                     *BackstageWidget
	tt                    *ui.Tester
	saved, exited, closed int
}

func newStageKit(t *testing.T) *stageKit {
	t.Helper()
	withMac(t, false)
	k := &stageKit{ribbonKit: newRibbonKit(t)}
	k.s = k.r.SetBackstage("File")
	k.s.AddPage("Info", Label("Info page")).
		AddCommand("Save", func() { k.saved++ }).
		AddSeparator().
		AddPage("Print", Label("Print page")).
		AddCommand("Exit", func() { k.exited++ }).
		OnClosed(func() { k.closed++ })
	k.tt = k.tester(800)
	return k
}

// ran runs what was posted so far and a frame.
func (k *stageKit) ran() {
	Update(func() {})
	k.tt.Frame()
}

// click clicks the node of role r named label, and runs what it posted.
func (k *stageKit) click(t *testing.T, r ui.AccessRole, label string) {
	t.Helper()
	k.tt.ClickAt(centrePt(nodeOf(t, k.tt, r, label).Bounds))
	k.tt.Frame()
	k.ran()
}

// stage returns the Backstage's box, and whether it shows.
func (k *stageKit) stage() (ui.Rect, bool) {
	for _, n := range nodesOf(k.tt) {
		if n.Role == ui.RoleDialog && n.Label == "File" {
			return n.Bounds, true
		}
	}
	return ui.Rect{}, false
}

// shows reports whether a node labelled label shows.
func (k *stageKit) shows(label string) bool {
	for _, n := range nodesOf(k.tt) {
		if n.Label == label && n.Bounds.W > 0 {
			return true
		}
	}
	return false
}

// column returns the names of the column's buttons, top to bottom.
func (k *stageKit) column() []string {
	var ns []TestNode
	for _, n := range nodesOf(k.tt) {
		if n.Role == ui.RoleButton && slices.Contains([]string{"Close", "Info", "Save", "Print", "Exit"}, n.Label) {
			ns = append(ns, n)
		}
	}
	sort.Slice(ns, func(i, j int) bool { return ns[i].Bounds.Y < ns[j].Bounds.Y })
	var names []string
	for _, n := range ns {
		names = append(names, n.Label)
	}
	return names
}

// selected returns the name of the column's page shown selected, "" for none.
func (k *stageKit) selected() string {
	for _, n := range nodesOf(k.tt) {
		if n.Role == ui.RoleButton && n.Checked && (n.Label == "Info" || n.Label == "Print") {
			return n.Label
		}
	}
	return ""
}

// 1. SetBackstage("File") adds a first tab in the theme's accent, and a click
// on it opens the Backstage over the whole 800 × 400 form.
func TestBackstageFileTab(t *testing.T) {
	k := newStageKit(t)
	file := nodeOf(t, k.tt, ui.RoleButton, "File").Bounds
	home := nodeOf(t, k.tt, ui.RoleTab, "Home").Bounds
	if file.X+file.W > home.X+0.5 || file.W <= 0 {
		t.Fatalf("File at %v is not before Home at %v", file, home)
	}
	if file.Y > home.Y+home.H || home.Y > file.Y+file.H {
		t.Fatalf("File at %v is not in the row of Home at %v", file, home)
	}
	// Its left edge, inside its padding, away from the text.
	if px := k.tt.Image().RGBAAt(int(file.X+2), int(file.Y+file.H/2)); !near(px, ui.LightTheme().Accent) {
		t.Fatalf("File's fill is %v, want the theme's Accent %v", px, ui.LightTheme().Accent)
	}
	if _, ok := k.stage(); ok || k.s.IsOpen() {
		t.Fatal("the Backstage shows before a click")
	}
	k.click(t, ui.RoleButton, "File")
	box, ok := k.stage()
	if !ok || !k.s.IsOpen() {
		t.Fatalf("a click on File: open %v, shows %v", k.s.IsOpen(), ok)
	}
	if box != (ui.Rect{X: 0, Y: 0, W: 800, H: 400}) {
		t.Fatalf("the Backstage covers %v, want the whole form 0 0 800 400", box)
	}
	// The column is in the accent too.
	col := nodeOf(t, k.tt, ui.RoleButton, "Info").Bounds
	if px := k.tt.Image().RGBAAt(int(col.X+col.W-2), int(col.Y+col.H+20)); !near(px, ui.LightTheme().Accent) {
		t.Fatalf("the column under its entries is %v, want the theme's Accent %v", px, ui.LightTheme().Accent)
	}
}

// Own case: under a skin, the File tab takes the skin's accent.
func TestBackstageFileTabTakesTheSkinsAccent(t *testing.T) {
	useSkinNamed(t, "Calm", false)
	want := skinhook.Get(false).Accent.Base
	if want == ui.LightTheme().Accent {
		t.Fatal("Calm's accent is the plain theme's: the case sees nothing")
	}
	k := newStageKit(t)
	file := nodeOf(t, k.tt, ui.RoleButton, "File").Bounds
	if px := k.tt.Image().RGBAAt(int(file.X+2), int(file.Y+file.H/2)); !near(px, want) {
		t.Fatalf("under Calm, File's fill is %v, want its accent %v", px, want)
	}
}

// 2. Pages and commands show in order in the column, under the back arrow;
// the first page shows first; a click on a page shows its content; a
// command runs its fn once and closes the Backstage.
func TestBackstagePagesAndCommands(t *testing.T) {
	k := newStageKit(t)
	k.s.Show()
	k.tt.Frame()
	if got, want := k.column(), []string{"Close", "Info", "Save", "Print", "Exit"}; !slices.Equal(got, want) {
		t.Fatalf("the column is %q, want %q", got, want)
	}
	if !k.shows("Info page") || k.shows("Print page") || k.selected() != "Info" {
		t.Fatalf("opened: Info page %v, Print page %v, selected %q; want the first page alone", k.shows("Info page"), k.shows("Print page"), k.selected())
	}
	// The separator is a gap between Save and Print larger than Info's to Save's.
	info, save, print := nodeOf(t, k.tt, ui.RoleButton, "Info").Bounds, nodeOf(t, k.tt, ui.RoleButton, "Save").Bounds, nodeOf(t, k.tt, ui.RoleButton, "Print").Bounds
	if g1, g2 := save.Y-(info.Y+info.H), print.Y-(save.Y+save.H); g2 <= g1 {
		t.Fatalf("the gap Save to Print is %v, Info to Save %v: no separator", g2, g1)
	}
	// The content fills the rest, beside the column.
	if c := nodeOf(t, k.tt, ui.RoleText, "Info page").Bounds; c.X < info.X+info.W {
		t.Fatalf("the page's content at %v is not after the column's %v", c, info)
	}
	k.click(t, ui.RoleButton, "Print")
	if !k.shows("Print page") || k.shows("Info page") || k.selected() != "Print" || !k.s.IsOpen() {
		t.Fatalf("a click on Print: Print page %v, Info page %v, selected %q, open %v", k.shows("Print page"), k.shows("Info page"), k.selected(), k.s.IsOpen())
	}
	if k.closed != 0 {
		t.Fatalf("a page's click ran OnClosed %d times", k.closed)
	}
	k.click(t, ui.RoleButton, "Save")
	if k.saved != 1 || k.s.IsOpen() {
		t.Fatalf("a click on Save: ran %d times, open %v; want 1 and closed", k.saved, k.s.IsOpen())
	}
	if _, ok := k.stage(); ok {
		t.Fatal("the Backstage shows after a command")
	}
	if k.closed != 1 {
		t.Fatalf("a command closing it ran OnClosed %d times, want 1", k.closed)
	}
	// Opened again, it shows the page it showed.
	k.s.Show()
	k.tt.Frame()
	if k.selected() != "Print" {
		t.Fatalf("opened again, %q is selected, want Print", k.selected())
	}
}

// 3. The back arrow and Escape close it; OnClosed fires once each, and the
// focus goes back to the control that had it. Show and Close run no
// OnClosed.
func TestBackstageClose(t *testing.T) {
	k := newStageKit(t)
	body := nodeOf(t, k.tt, ui.RoleTextField, "Body").Bounds
	for _, cl := range []struct {
		name string
		do   func()
	}{
		{"the back arrow", func() { k.click(t, ui.RoleButton, "Close") }},
		{"Escape", func() { typeTip(k.tt, ui.KeyEscape); k.ran() }},
	} {
		before := k.closed
		k.tt.ClickAt(centrePt(body))
		k.tt.Frame()
		if !k.tt.Focused("Body") {
			t.Fatal("the text box did not take the focus")
		}
		k.click(t, ui.RoleButton, "File")
		if k.tt.Focused("Body") {
			t.Fatalf("%s: the focus stayed in the text box under the Backstage", cl.name)
		}
		cl.do()
		k.ran()
		if k.s.IsOpen() || k.closed != before+1 {
			t.Fatalf("%s: open %v, OnClosed ran %d times; want closed and once", cl.name, k.s.IsOpen(), k.closed-before)
		}
		if !k.tt.Focused("Body") {
			t.Fatalf("%s closed it, and the focus did not go back to the text box", cl.name)
		}
	}
	before := k.closed
	k.s.Show()
	k.tt.Frame()
	k.s.Show()
	k.tt.Frame()
	if !k.s.IsOpen() {
		t.Fatal("Show did not open it")
	}
	k.s.Close()
	k.ran()
	k.s.Close()
	k.ran()
	if k.s.IsOpen() || k.closed != before {
		t.Fatalf("Show and Close: open %v, OnClosed ran %d times; want closed and none", k.s.IsOpen(), k.closed-before)
	}
	if _, ok := k.stage(); ok {
		t.Fatal("the Backstage shows after Close")
	}
}

// 4. Up and Down move in the column, past the separator, stopping at its
// ends; Enter opens a page or runs a command. The File tab's KeyTip, and
// Alt with its letter, open it.
func TestBackstageKeys(t *testing.T) {
	k := newStageKit(t)
	k.s.Show()
	k.tt.Frame()
	typeTip(k.tt, ui.KeyDown) // Save
	typeTip(k.tt, ui.KeyDown) // Print, past the separator
	typeTip(k.tt, ui.KeyEnter)
	k.ran()
	if !k.shows("Print page") || k.selected() != "Print" || k.saved != 0 {
		t.Fatalf("Down, Down, Enter: Print page %v, selected %q, Save ran %d", k.shows("Print page"), k.selected(), k.saved)
	}
	typeTip(k.tt, ui.KeyUp) // Save
	typeTip(k.tt, ui.KeyUp) // Info
	typeTip(k.tt, ui.KeyUp) // Info: the top
	typeTip(k.tt, ui.KeyEnter)
	k.ran()
	if k.selected() != "Info" || k.saved != 0 || !k.s.IsOpen() {
		t.Fatalf("Up three times, Enter: selected %q, Save ran %d, open %v; want Info", k.selected(), k.saved, k.s.IsOpen())
	}
	for range 5 { // Save, Print, Exit, then the bottom
		typeTip(k.tt, ui.KeyDown)
	}
	typeTip(k.tt, ui.KeyEnter)
	k.ran()
	if k.exited != 1 || k.s.IsOpen() {
		t.Fatalf("Down five times, Enter: Exit ran %d, open %v; want 1 and closed", k.exited, k.s.IsOpen())
	}

	// The tabs' tips show File's, F; F opens it, and its closing gives the
	// focus back to the text box F10 took it from.
	k.tt.ClickAt(centrePt(nodeOf(t, k.tt, ui.RoleTextField, "Body").Bounds))
	k.tt.Frame()
	typeTip(k.tt, ui.KeyF10)
	wantTips(t, k.tt, map[string]string{"File": "F", "Home": "H", "Insert": "I"})
	holdEvents(t)
	typeTip(k.tt, ui.KeyF)
	settleTips(t, k.tt)
	if !k.s.IsOpen() || k.tt.Focused("Body") {
		t.Fatalf("the KeyTip F: open %v, the text box focused %v", k.s.IsOpen(), k.tt.Focused("Body"))
	}
	wantTips(t, k.tt, map[string]string{})
	k.s.Show() // open already: it changes nothing, the focus to give back too
	k.tt.Frame()
	holdEvents(t)
	typeTip(k.tt, ui.KeyEscape)
	settleTips(t, k.tt)
	if k.s.IsOpen() || !k.tt.Focused("Body") {
		t.Fatalf("Escape after the KeyTip: open %v, the text box focused %v; want closed and focused", k.s.IsOpen(), k.tt.Focused("Body"))
	}

	// Alt+F opens it, with no text box focused: one takes Alt and a letter
	// in a Tester, the ribbon's tabs' too.
	k = newStageKit(t)
	k.tt.Key(ui.Alt, ui.KeyF) // no Frame after it: the press's and the release's draw it
	if _, ok := k.stage(); !ok || !k.s.IsOpen() {
		t.Fatalf("Alt+F: open %v, shows %v", k.s.IsOpen(), ok)
	}
}

// 5. Right to left, File is the first tab at the right, and the column is
// at the right of the content.
func TestBackstageRTL(t *testing.T) {
	k := newStageKit(t)
	k.tt.SetDirection(ui.RightToLeft)
	k.tt.Frame()
	file, home := nodeOf(t, k.tt, ui.RoleButton, "File").Bounds, nodeOf(t, k.tt, ui.RoleTab, "Home").Bounds
	if file.X < home.X+home.W-0.5 {
		t.Fatalf("right to left, File at %v is not right of Home at %v", file, home)
	}
	k.click(t, ui.RoleButton, "File")
	info, page := nodeOf(t, k.tt, ui.RoleButton, "Info").Bounds, nodeOf(t, k.tt, ui.RoleText, "Info page").Bounds
	if info.X < page.X+page.W {
		t.Fatalf("right to left, the column's Info at %v is not right of the content %v", info, page)
	}
	if info.X+info.W < 790 {
		t.Fatalf("right to left, the column's Info at %v is not at the window's right edge", info)
	}
	back := nodeOf(t, k.tt, ui.RoleButton, "Close").Bounds
	if back.Y > info.Y {
		t.Fatalf("right to left, the back arrow at %v is not at the column's top, above %v", back, info)
	}
}

// 6. A ribbon without a Backstage builds as before: the tabs where they
// were, the same nodes and tips (the values the ribbon had before backstage.go).
func TestBackstageOffIsUnchanged(t *testing.T) {
	_, tt := tipKit(t)
	home, insert := nodeOf(t, tt, ui.RoleTab, "Home").Bounds, nodeOf(t, tt, ui.RoleTab, "Insert").Bounds
	// Home first at the window's corner, Insert one gap of the strip after it.
	if home.X != 0 || home.Y != 0 || !near1(insert.X-(home.X+home.W), offGap) || len(nodesOf(tt)) != offNodes {
		t.Fatalf("without a Backstage: Home %v, Insert %v, %d nodes; before, Home at 0 0, Insert %v after it, %d nodes", home, insert, len(nodesOf(tt)), offGap, offNodes)
	}
	typeTip(tt, ui.KeyF10)
	wantTips(t, tt, tabTips)
	if countNodes(tt, ui.RoleButton, "File") != 0 {
		t.Fatal("a File button shows without SetBackstage")
	}
}

// The gap between the ribbon's Home and Insert tabs, and its form's nodes,
// before backstage.go (main b08e03a30), which do not hang on the font.
const (
	offGap   = 4
	offNodes = 16
)

// 7. The setters from another goroutine while frames run show on a following
// frame, without a race.
func TestBackstageFromGoroutine(t *testing.T) {
	k := newStageKit(t)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range 40 {
			if i%3 == 0 {
				k.s.Show()
			} else {
				k.s.Close()
			}
			if i%10 == 0 {
				k.s.AddPage("More", Label("More page")).AddCommand("Run", func() {}).AddSeparator()
			}
			k.s.OnClosed(func() {})
			_ = k.s.IsOpen()
		}
		k.s.Show()
	}()
	for running := true; running; {
		select {
		case <-done:
			running = false
		default:
			k.tt.Frame()
		}
	}
	k.tt.Frame()
	if _, ok := k.stage(); !ok || !k.s.IsOpen() {
		t.Fatalf("after the goroutine: open %v, shows %v", k.s.IsOpen(), ok)
	}
	if n := countNodes(k.tt, ui.RoleButton, "More"); n != 4 {
		t.Fatalf("%d pages More in the column, want 4", n)
	}
}

// 8. A frame at rest allocates no more with a closed Backstage than the
// ribbon alone, and no more open than the ribbon beside the page's content.
func TestBackstageAllocNothingAtRest(t *testing.T) {
	withMac(t, false)
	frames := func(form *Form, show func()) float64 {
		tt := ui.NewTester(form.view, 800, 400)
		tt.Frame()
		if show != nil {
			show()
		}
		for range 10 {
			tt.Frame()
		}
		tt.Advance(time.Second)
		for range 10 {
			tt.Frame()
		}
		return allocrun.Least(30, tt.Frame)
	}
	ribbon := func() *RibbonWidget {
		return Ribbon().AddTab("Home").AddGroup("Clipboard").AddLarge(ToolButton("Paste").SetIcon(chevronDown))
	}
	ref := frames(NewForm("A", 800, 400).SetContent(VBox(0).Add(ribbon(), TextBox())), nil)
	r := ribbon()
	r.SetBackstage("File").AddPage("Info", Label("Info page")).AddCommand("Save", func() {})
	closed := frames(NewForm("A", 800, 400).SetContent(VBox(0).Add(r, TextBox())), nil)
	if closed > ref {
		t.Fatalf("a closed Backstage's frame at rest allocates %v times; the ribbon alone, %v", closed, ref)
	}
	both := frames(NewForm("A", 800, 400).SetContent(VBox(0).Add(ribbon(), TextBox(), Label("Info page"))), nil)
	r = ribbon()
	s := r.SetBackstage("File").AddPage("Info", Label("Info page")).AddCommand("Save", func() {})
	open := frames(NewForm("A", 800, 400).SetContent(VBox(0).Add(r, TextBox())), func() { s.Show() })
	if open > both {
		t.Fatalf("an open Backstage's frame at rest allocates %v times; the ribbon beside its page, %v", open, both)
	}
	t.Logf("closed %v, ribbon %v; open %v, both %v", closed, ref, open, both)
}

// Own case: while it shows, the form under it is inert: a click where the
// text box is does not focus it, Tab stays in the Backstage, and F10, Alt+H
// and Ctrl+F1 do nothing to the ribbon.
func TestBackstageCoversTheForm(t *testing.T) {
	k := newStageKit(t)
	body := nodeOf(t, k.tt, ui.RoleTextField, "Body").Bounds
	k.s.Show()
	k.tt.Frame()
	k.tt.ClickAt(centrePt(body))
	k.tt.Frame()
	if k.tt.Focused("Body") || !k.s.IsOpen() {
		t.Fatalf("a click under the Backstage: the text box focused %v, open %v", k.tt.Focused("Body"), k.s.IsOpen())
	}
	for range 6 {
		typeTip(k.tt, ui.KeyTab)
		if k.tt.Focused("Body") {
			t.Fatal("Tab reached the text box under the Backstage")
		}
	}
	typeTip(k.tt, ui.KeyF10)
	k.tt.Key(ui.Alt, ui.KeyH)
	k.tt.Frame()
	k.tt.Key(ui.Ctrl, ui.KeyF1)
	k.tt.Frame()
	// The ribbon is out of assistive technology's sight under it: closed, it
	// shows no tips, its tab and its groups as they were.
	k.s.Close()
	k.tt.Frame()
	if got := tipsRead(k.tt); len(got) != 0 || k.r.Collapsed() || k.r.Tab() != 0 || !k.shows("Paste") {
		t.Fatalf("keys under the Backstage: tips %v, collapsed %v, tab %d, Paste shows %v", got, k.r.Collapsed(), k.r.Tab(), k.shows("Paste"))
	}
}

// Own case: a measure (a form's SetSize(w, 0)) in the frame it opens leaves
// the Backstage to the frame: it shows, with the focus in it.
func TestBackstageSurvivesAMeasure(t *testing.T) {
	k := newStageKit(t)
	k.tt.ClickAt(centrePt(nodeOf(t, k.tt, ui.RoleTextField, "Body").Bounds))
	k.tt.Frame()
	k.s.Show()
	k.form.SetSize(700, 0)
	k.tt.Frame()
	if _, ok := k.stage(); !ok || k.tt.Focused("Body") {
		t.Fatalf("after a measure: shows %v, the text box focused %v", ok, k.tt.Focused("Body"))
	}
	typeTip(k.tt, ui.KeyDown)
	typeTip(k.tt, ui.KeyEnter)
	k.ran()
	if k.saved != 1 {
		t.Fatalf("after a measure, Down and Enter ran Save %d times, want once", k.saved)
	}
}

// Round 2: the ribbon out of sight (hidden, or its form shown again) closes
// the Backstage, as a gallery's drop-down, with no OnClosed: no user closed
// it. Show in the frame the ribbon shows again opens it.
func TestBackstageClosesOutOfSight(t *testing.T) {
	k := newStageKit(t)
	k.s.Show()
	k.tt.Frame()
	k.r.SetVisible(false)
	k.tt.Frame()
	k.r.SetVisible(true)
	k.tt.Frame()
	k.ran()
	if _, ok := k.stage(); ok || k.s.IsOpen() || k.closed != 0 {
		t.Fatalf("the ribbon hidden and shown again: open %v, shows %v, OnClosed ran %d times; want closed and none", k.s.IsOpen(), ok, k.closed)
	}
	k.r.SetVisible(false)
	k.tt.Frame()
	k.r.SetVisible(true)
	k.s.Show()
	k.tt.Frame()
	if _, ok := k.stage(); !ok || !k.s.IsOpen() {
		t.Fatalf("Show as the ribbon shows again: open %v, shows %v", k.s.IsOpen(), ok)
	}
	// Its form shown again (Form.Show counts a show for what it holds).
	// ui 1.0 makes the view of a form shown again anew: the old one goes.
	k.tt.Close()
	k.tt = k.tester(800)
	k.ran()
	if _, ok := k.stage(); ok || k.s.IsOpen() || k.closed != 0 {
		t.Fatalf("its form shown again: open %v, shows %v, OnClosed ran %d times; want closed and none", k.s.IsOpen(), ok, k.closed)
	}
}

// Round 2: ValidateChildren reaches the controls of the Backstage's pages,
// open or not: a rule failing on a field of its Options page fails it.
func TestBackstageValidateChildren(t *testing.T) {
	withMac(t, false)
	k := newRibbonKit(t)
	errs := ErrorProvider()
	name := Rule(errs, TextBox(), Required("Enter your name"))
	k.r.SetBackstage("File").AddPage("Options", Fields().Row("Name", name))
	k.tester(800)
	if k.form.ValidateChildren() {
		t.Fatal("ValidateChildren passed with an empty required field on the Backstage's Options page")
	}
	name.SetText("Ada")
	if !k.form.ValidateChildren() {
		t.Fatal("ValidateChildren failed with the Options page's field filled")
	}
}

// Own case: the File tab is not one of the ribbon's tabs: Tab and SetTab
// do not count it, the arrows pass it, and the commands' tips and their
// letters work as without it.
func TestBackstageFileIsNoTab(t *testing.T) {
	k := newStageKit(t)
	if k.r.Tab() != 0 || !k.shows("Paste") {
		t.Fatalf("Tab() %d, Paste shows %v: want Home, tab 0", k.r.Tab(), k.shows("Paste"))
	}
	k.r.SetTab(1)
	k.tt.Frame()
	if !k.shows("Table") || k.shows("Paste") {
		t.Fatal("SetTab(1) does not show Insert")
	}
	k.r.SetTab(0).Focus()
	k.tt.Frame()
	typeTip(k.tt, ui.KeyRight)
	if k.r.Tab() != 1 {
		t.Fatalf("Right from Home: Tab %d, want Insert's 1", k.r.Tab())
	}
	typeTip(k.tt, ui.KeyLeft)
	if k.r.Tab() != 0 {
		t.Fatalf("Left from Insert: Tab %d, want Home's 0", k.r.Tab())
	}
	typeTip(k.tt, ui.KeyLeft) // wraps to the last tab, past File
	if k.r.Tab() != 1 || k.s.IsOpen() {
		t.Fatalf("Left from Home: Tab %d, open %v; want Insert and closed", k.r.Tab(), k.s.IsOpen())
	}
	k.r.SetTab(0)
	k.tt.Frame()
	// On Home's commands, File has no badge, and C clicks Cut.
	typeTip(k.tt, ui.KeyF10)
	typeTip(k.tt, ui.KeyH)
	wantTips(t, k.tt, homeTips)
	typeTip(k.tt, ui.KeyC)
	Update(func() {})
	if len(k.cutRan) != 1 || k.s.IsOpen() {
		t.Fatalf("the tip C: Cut ran %d times, open %v; want once and closed", len(k.cutRan), k.s.IsOpen())
	}
}

// Own case: a disabled ribbon's File tab opens nothing, by a click or its
// key tip.
func TestBackstageDisabledRibbon(t *testing.T) {
	k := newStageKit(t)
	k.r.SetDisabled(true)
	k.tt.Frame()
	k.click(t, ui.RoleButton, "File")
	if k.s.IsOpen() {
		t.Fatal("a click on a disabled ribbon's File tab opened the Backstage")
	}
	typeTip(k.tt, ui.KeyF10)
	typeTip(k.tt, ui.KeyF)
	k.ran()
	if k.s.IsOpen() {
		t.Fatal("F10 and F on a disabled ribbon opened the Backstage")
	}
}

// Own case: SetBackstage again gives the same Backstage, titled anew, with
// one File tab; an empty Backstage opens with its back arrow alone and
// Escape closes it; a command with no fn closes it and panics not.
func TestBackstageEdges(t *testing.T) {
	withMac(t, false)
	panics := 0
	OnPanic(func(any, []byte) { panics++ })
	t.Cleanup(func() { OnPanic(nil) })
	k := newRibbonKit(t)
	s := k.r.SetBackstage("Fichier")
	if again := k.r.SetBackstage("File"); again != s {
		t.Fatal("a second SetBackstage made another Backstage")
	}
	tt := k.tester(800)
	if n, m := countNodes(tt, ui.RoleButton, "File"), countNodes(tt, ui.RoleButton, "Fichier"); n != 1 || m != 0 {
		t.Fatalf("%d File tabs and %d Fichier tabs, want 1 and 0", n, m)
	}
	s.Show()
	tt.Frame()
	if countNodes(tt, ui.RoleButton, "Close") != 1 {
		t.Fatalf("an empty Backstage shows no back arrow: %q", tt.Texts())
	}
	typeTip(tt, ui.KeyEnter)
	typeTip(tt, ui.KeyDown)
	typeTip(tt, ui.KeyEnter)
	if !s.IsOpen() || panics != 0 {
		t.Fatalf("Down and Enter in an empty Backstage: open %v, %d panics", s.IsOpen(), panics)
	}
	typeTip(tt, ui.KeyEscape)
	if s.IsOpen() {
		t.Fatal("Escape did not close an empty Backstage")
	}
	s.AddCommand("Nothing", nil).AddPage("Empty", nil)
	s.Show()
	tt.Frame()
	tt.ClickAt(centrePt(nodeOf(t, tt, ui.RoleButton, "Empty").Bounds))
	tt.Frame()
	tt.ClickAt(centrePt(nodeOf(t, tt, ui.RoleButton, "Nothing").Bounds))
	tt.Frame()
	Update(func() {})
	if s.IsOpen() || panics != 0 {
		t.Fatalf("a command with no fn: open %v, %d panics", s.IsOpen(), panics)
	}
}
