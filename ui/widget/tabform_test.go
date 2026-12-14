//go:build widget_unported

package widget

import (
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/ui"
)

// tabKit is a form 800 × 400 whose title bar shows the tabs Alpha, Beta
// and Gamma, each page a VBox holding a TextBox, Alpha shown. The "+" adds
// a page "New n"; OnSwitch counts; OnPageClosing records and closes.
type tabKit struct {
	f        *Form
	nb       *TabControlWidget
	tt       *ui.Tester
	pages    [3]*BoxWidget
	boxes    [3]*TextBoxWidget
	added    atomic.Int32
	switches atomic.Int32

	mu    sync.Mutex
	asked []Control
}

func newTabKit(t *testing.T, bar ui.TitleBar, rtl bool) *tabKit {
	t.Helper()
	k := &tabKit{}
	for i := range k.pages {
		k.boxes[i] = TextBox()
		k.pages[i] = VBox(4).Add(k.boxes[i])
	}
	k.nb = TabControl().AddPage("Alpha", k.pages[0]).AddPage("Beta", k.pages[1]).AddPage("Gamma", k.pages[2]).
		OnSwitch(func() { k.switches.Add(1) }).
		OnPageClosing(func(p Control) bool {
			k.mu.Lock()
			defer k.mu.Unlock()
			k.asked = append(k.asked, p)
			return true
		}).
		SetNewPageButton(func() {
			n := k.added.Add(1)
			k.nb.AddPage(fmt.Sprintf("New %d", n), Label("new page"))
		})
	k.f = NewForm("Browser", 800, 400).SetTitleTabs(k.nb)
	k.tt = ui.NewTester(k.f.view, 800, 400)
	k.tt.SetTitleBar(bar)
	if rtl {
		k.tt.SetDirection(ui.RightToLeft)
	}
	settle(k.tt)
	return k
}

func (k *tabKit) flush(t *testing.T) {
	t.Helper()
	settle(k.tt)
	flushEvents(t)
	settle(k.tt)
}

func (k *tabKit) state(t *testing.T, names []string, chosen int) {
	t.Helper()
	got, ch := tabNames(k.tt)
	if !slices.Equal(got, names) || ch != chosen || k.nb.Page() != chosen {
		t.Fatalf("tabs %q chosen %d, Page %d; want %q chosen %d", got, ch, k.nb.Page(), names, chosen)
	}
}

func (k *tabKit) askedPages() []Control {
	k.mu.Lock()
	defer k.mu.Unlock()
	return slices.Clone(k.asked)
}

// textBoxFocused reports whether a text field has the focus.
func textBoxFocused(tt *ui.Tester) bool {
	for _, n := range tt.Nodes() {
		if n.Role == ui.RoleTextField && n.Focused {
			return true
		}
	}
	return false
}

// newButton returns the box of the "+" button, labeled New.
func newButton(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	for _, n := range tt.Nodes() {
		if n.Role == ui.RoleButton && n.Label == "New" {
			return n.Bounds
		}
	}
	t.Fatalf("no button New in %q", tt.Texts())
	return ui.Rect{}
}

// T1. The tabs draw in the title bar's row, between its insets, before the
// window buttons; the page fills the form under them; the "+" follows the
// last tab. With many tabs, none and not the "+" run under the buttons.
func TestTabFormStripInTitleBar(t *testing.T) {
	for _, bar := range []ui.TitleBar{windowsBar, macBar} {
		k := newTabKit(t, bar, false)
		var tabs []ui.Rect
		for _, s := range []string{"Alpha", "Beta", "Gamma"} {
			tabs = append(tabs, tabBounds(t, k.tt, s))
		}
		plus := newButton(t, k.tt)
		page := nodeOf(t, k.tt, ui.RoleTextField, "").Bounds
		for i, r := range tabs {
			if r.Y < 0 || r.Y+r.H > page.Y {
				t.Fatalf("%v: tab %d %v not above the page %v", bar, i, r, page)
			}
			if r.X < bar.Left || r.X+r.W > 800-bar.Right {
				t.Fatalf("%v: tab %d %v runs under the window buttons", bar, i, r)
			}
			if i > 0 && r.X < tabs[i-1].X+tabs[i-1].W {
				t.Fatalf("%v: tabs out of order %v", bar, tabs)
			}
		}
		if tabs[0].X > bar.Left+20 {
			t.Fatalf("%v: the first tab begins at %v, not at the start inset", bar, tabs[0].X)
		}
		if plus.X < tabs[2].X+tabs[2].W || plus.X+plus.W > 800-bar.Right || plus.Y+plus.H > page.Y {
			t.Fatalf("%v: + %v not after the last tab %v, before the buttons", bar, plus, tabs[2])
		}
		if k.tt.HasText("Browser") {
			t.Fatalf("%v: the title still shows with title tabs", bar)
		}
		// The header bar's widgets stay at its ends, around the tabs.
		k.f.HeaderBar().PackStart(Button("Back")).PackEnd(Button("Menu"))
		settle(k.tt)
		back, menu := nodeBox(t, k.tt, "Back"), nodeBox(t, k.tt, "Menu")
		tabs[0], plus = tabBounds(t, k.tt, "Alpha"), newButton(t, k.tt)
		if back.X < bar.Left || back.X+back.W > tabs[0].X {
			t.Fatalf("%v: Back %v not between the start inset and the tabs %v", bar, back, tabs[0])
		}
		if right := menu.X + menu.W; right > 800-bar.Right || right < 800-bar.Right-20 || menu.X < plus.X+plus.W {
			t.Fatalf("%v: Menu %v not at the end, after the + %v", bar, menu, plus)
		}
		// Many tabs: they stop before the "+", which stops before the buttons.
		for i := range 30 {
			k.nb.AddPage(fmt.Sprintf("Document %d", i), Label("doc"))
		}
		settle(k.tt)
		plus = newButton(t, k.tt)
		if plus.W == 0 || plus.X+plus.W > 800-bar.Right {
			t.Fatalf("%v: with 33 tabs the + is at %v, past %v", bar, plus, 800-bar.Right)
		}
		for _, n := range k.tt.Nodes() {
			if n.Role == ui.RoleTab && n.Bounds.W > 0 && n.Bounds.X+n.Bounds.W > plus.X {
				t.Fatalf("%v: tab %q %v runs under the + %v", bar, n.Label, n.Bounds, plus)
			}
		}
	}

	// A shown form: its title bar is hidden; a press on the empty strip drags
	// the window, a press on a tab or the "+" does not.
	nb := TabControl().AddPage("One", Label("one")).SetNewPageButton(func() {})
	f := NewForm("Tab drag", 800, 400).SetTitleTabs(nb)
	f.Show()
	t.Cleanup(f.Close)
	fw := waitFake(t, "Tab drag")
	settleFake(fw)
	var one, plus ui.Rect
	for _, n := range accessNodes(fw) {
		b := ui.Rect{X: float32(n.Bounds.X), Y: float32(n.Bounds.Y), W: float32(n.Bounds.W), H: float32(n.Bounds.H)}
		switch n.Label {
		case "One":
			one = b
		case "New":
			plus = b
		}
	}
	if one.W == 0 || plus.W == 0 {
		t.Fatalf("tab %v, + %v: not both in the window", one, plus)
	}
	pressFake(fw, one.X+one.W/2, one.Y+one.H/2)
	pressFake(fw, plus.X+plus.W/2, plus.Y+plus.H/2)
	if n := fw.Drags(); n != 0 {
		t.Fatalf("a press on the tab and on the + dragged the window %d times", n)
	}
	pressFake(fw, plus.X+plus.W+100, plus.Y+plus.H/2)
	if n := fw.Drags(); n != 1 {
		t.Fatalf("a press on the empty strip dragged the window %d times, want 1", n)
	}
}

// T2. The "+" and Ctrl+T each run the function once, and the page it adds
// shows, selected, with OnSwitch once; a plain TabControl gets the "+" too.
func TestTabFormNewPage(t *testing.T) {
	k := newTabKit(t, windowsBar, false)
	if err := k.tt.Click("New"); err != nil {
		t.Fatal(err)
	}
	k.flush(t)
	if n := k.added.Load(); n != 1 {
		t.Fatalf("the + ran the function %d times, want 1", n)
	}
	k.state(t, []string{"Alpha", "Beta", "Gamma", "New 1"}, 3)
	if n := k.switches.Load(); n != 1 {
		t.Fatalf("OnSwitch ran %d times after the +, want 1", n)
	}
	k.tt.Key(ui.Ctrl, ui.KeyT)
	k.flush(t)
	if n := k.added.Load(); n != 2 {
		t.Fatalf("Ctrl+T ran the function %d times in all, want 2", n)
	}
	k.state(t, []string{"Alpha", "Beta", "Gamma", "New 1", "New 2"}, 4)
	if n := k.switches.Load(); n != 2 {
		t.Fatalf("OnSwitch ran %d times, want 2", n)
	}
	// Two pages added: the last shows.
	k.nb.SetNewPageButton(func() { k.nb.AddPage("X", Label("x")).AddPage("Y", Label("y")) })
	k.tt.Key(ui.Ctrl, ui.KeyT)
	k.flush(t)
	k.state(t, []string{"Alpha", "Beta", "Gamma", "New 1", "New 2", "X", "Y"}, 6)
	k.nb.RemovePage(6).RemovePage(5).SetPage(4)
	// A function that adds no page leaves the page shown.
	k.nb.SetNewPageButton(func() { k.added.Add(1) })
	k.tt.Key(ui.Ctrl, ui.KeyT)
	k.flush(t)
	k.state(t, []string{"Alpha", "Beta", "Gamma", "New 1", "New 2"}, 4)
	// A click whose posted run comes after SetNewPageButton(nil) does nothing.
	k.nb.SetNewPageButton(nil)
	k.nb.addNewPage()
	k.nb.SetNewPageButton(func() { k.added.Add(1) })
	// nil takes the button and Ctrl+T away.
	k.nb.SetNewPageButton(nil)
	settle(k.tt)
	if countNodes(k.tt, ui.RoleButton, "New") != 0 {
		t.Fatal("the + still shows after SetNewPageButton(nil)")
	}
	k.tt.Key(ui.Ctrl, ui.KeyT)
	k.flush(t)
	if n := k.added.Load(); n != 3 {
		t.Fatalf("Ctrl+T without the button ran a function: %d calls, want 3", n)
	}
	// The form's own Ctrl+T gets the key then, once.
	var own atomic.Int32
	k.f.Shortcut(ui.Ctrl, ui.KeyT, func() { own.Add(1) })
	k.tt.Key(ui.Ctrl, ui.KeyT)
	k.flush(t)
	if n := own.Load(); n != 1 || k.added.Load() != 3 {
		t.Fatalf("the form's Ctrl+T ran %d times, the + %d times in all; want 1 and 3", n, k.added.Load())
	}

	// Not in a title bar: the "+" follows the last tab, and clicking it adds.
	added := 0
	var nb *TabControlWidget
	nb = TabControl().AddPage("A", Label("page A")).SetNewPageButton(func() { added++; nb.AddPage("B", Label("page B")) })
	tt := ui.NewTester(NewForm("Plain", 500, 300).SetContent(nb).view, 500, 300)
	settle(tt)
	a, plus := tabBounds(t, tt, "A"), newButton(t, tt)
	if plus.X < a.X+a.W || plus.Y > a.Y+a.H || plus.Y+plus.H < a.Y {
		t.Fatalf("+ %v not after the tab %v, in its row", plus, a)
	}
	if err := tt.Click("New"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	flushEvents(t)
	settle(tt)
	if names, ch := tabNames(tt); added != 1 || !slices.Equal(names, []string{"A", "B"}) || ch != 1 {
		t.Fatalf("after the +: %d calls, tabs %q chosen %d", added, names, ch)
	}
	// Ctrl+T in the control clicks it too.
	tt.Key(0, ui.KeyTab)
	settle(tt)
	tt.Key(ui.Ctrl, ui.KeyT)
	settle(tt)
	flushEvents(t)
	settle(tt)
	if names, ch := tabNames(tt); added != 2 || len(names) != 3 || ch != 2 {
		t.Fatalf("after Ctrl+T in the control: %d calls, tabs %q chosen %d", added, names, ch)
	}
	// Many tabs: the + stays in the control.
	for i := range 30 {
		nb.AddPage(fmt.Sprintf("Document %d", i), Label("doc"))
	}
	settle(tt)
	if plus := newButton(t, tt); plus.W == 0 || plus.X+plus.W > 500 {
		t.Fatalf("with 33 tabs the + is at %v, out of the control", plus)
	}
	nb.SetNewPageButton(nil)
	settle(tt)
	if n := countNodes(tt, ui.RoleButton, "New"); n != 0 {
		t.Fatalf("%d buttons New after SetNewPageButton(nil)", n)
	}
}

// T3. Ctrl+Tab and Ctrl+Shift+Tab move between the tabs, wrapping, from
// wherever the focus is, once each; Ctrl+W closes the tab shown through
// OnPageClosing, when the tabs are closable, and does nothing when not.
func TestTabFormKeys(t *testing.T) {
	k := newTabKit(t, windowsBar, false)
	names := []string{"Alpha", "Beta", "Gamma"}
	k.tt.Key(ui.Ctrl, ui.KeyTab)
	k.flush(t)
	k.state(t, names, 1)
	k.tt.Key(ui.Ctrl|ui.Shift, ui.KeyTab)
	k.flush(t)
	k.state(t, names, 0)
	k.tt.Key(ui.Ctrl|ui.Shift, ui.KeyTab)
	k.flush(t)
	k.state(t, names, 2)
	if n := k.switches.Load(); n != 3 {
		t.Fatalf("OnSwitch ran %d times for three moves", n)
	}
	// The focus in the page's text box: Ctrl+Tab moves once.
	k.tt.Key(ui.Ctrl, ui.KeyTab)
	k.flush(t)
	k.state(t, names, 0)
	k.boxes[0].Focus()
	k.flush(t)
	if !textBoxFocused(k.tt) {
		t.Fatal("Alpha's text box did not take the focus")
	}
	k.tt.Key(ui.Ctrl, ui.KeyTab)
	k.flush(t)
	k.state(t, names, 1)
	// Not closable: Ctrl+W closes nothing.
	k.tt.Key(ui.Ctrl, ui.KeyW)
	k.flush(t)
	if len(k.askedPages()) != 0 {
		t.Fatalf("Ctrl+W asked about %d pages of tabs that do not close", len(k.askedPages()))
	}
	k.state(t, names, 1)
	// Closable: Ctrl+W asks about the page shown, once, and closes it.
	k.nb.SetClosable(true)
	settle(k.tt)
	k.tt.Key(ui.Ctrl, ui.KeyW)
	k.flush(t)
	if a := k.askedPages(); len(a) != 1 || a[0] != k.pages[1] {
		t.Fatalf("Ctrl+W asked about %v, want Beta's page once", a)
	}
	k.state(t, []string{"Alpha", "Gamma"}, 0)
	// With the focus in the strip, the keys still act once.
	k.tt.Key(0, ui.KeyTab)
	k.flush(t)
	k.tt.Key(ui.Ctrl, ui.KeyTab)
	k.flush(t)
	k.state(t, []string{"Alpha", "Gamma"}, 1)
	// One tab left: Ctrl+Tab has nowhere to go, and switches nothing.
	k.tt.Key(ui.Ctrl, ui.KeyW)
	k.flush(t)
	k.state(t, []string{"Alpha"}, 0)
	k.boxes[0].Focus() // out of the strip, whose own keys check this too
	k.flush(t)
	if !textBoxFocused(k.tt) {
		t.Fatal("Alpha's text box did not take the focus")
	}
	before := k.switches.Load()
	k.tt.Key(ui.Ctrl, ui.KeyTab)
	k.tt.Key(ui.Ctrl|ui.Shift, ui.KeyTab)
	k.flush(t)
	k.state(t, []string{"Alpha"}, 0)
	if n := k.switches.Load(); n != before {
		t.Fatalf("Ctrl+Tab with one tab ran OnSwitch %d times", n-before)
	}
	// The last tab closes, and Ctrl+W with none does nothing.
	k.tt.Key(ui.Ctrl, ui.KeyW)
	k.flush(t)
	k.tt.Key(ui.Ctrl, ui.KeyW)
	k.flush(t)
	if names, _ := tabNames(k.tt); len(names) != 0 {
		t.Fatalf("tabs %q after closing them all", names)
	}
	if a := k.askedPages(); len(a) != 3 {
		t.Fatalf("Ctrl+W asked about %d pages in all, want 3", len(a))
	}
	// Ctrl+T in the empty form: the page shows, and OnSwitch runs once.
	before = k.switches.Load()
	k.tt.Key(ui.Ctrl, ui.KeyT)
	k.flush(t)
	k.state(t, []string{"New 1"}, 0)
	if n := k.switches.Load() - before; n != 1 {
		t.Fatalf("the first page of an empty control ran OnSwitch %d times, want 1", n)
	}
}

// T3b. In the title bar the tabs clamp a page out of range, as in the
// control, and StripStyle styles them there.
func TestTabFormClampsAndStyles(t *testing.T) {
	k := newTabKit(t, windowsBar, false)
	k.nb.SetPage(9)
	k.flush(t)
	k.state(t, []string{"Alpha", "Beta", "Gamma"}, 2)
	k.nb.StripStyle(Style{}.Padding(2))
	settle(k.tt)
	if g := tabBounds(t, k.tt, "Alpha"); g.X < windowsBar.Left+space(2)+space(2) {
		t.Fatalf("StripStyle's padding did not reach the tabs in the title bar: Alpha at %v", g)
	}
}

// T3c. A ribbon's Quick Access Toolbar on a page goes in the title bar's
// start area, before the tabs, once, and the form rests.
func TestTabFormRibbonQAT(t *testing.T) {
	r := Ribbon().AddTab("Home").AddGroup("G").AddLarge(ToolButton("Big").SetIcon(chevronDown)).
		AddQuickAccess(ToolButton("Save").SetIcon(chevronDown))
	nb := TabControl().AddPage("Doc", VBox(0).Add(r, Label("body")))
	f := NewForm("Ribbon tabs", 800, 400).SetTitleTabs(nb)
	tt := ui.NewTester(f.view, 800, 400)
	tt.SetTitleBar(windowsBar)
	for range 4 {
		tt.Frame()
	}
	if n := countNodes(tt, ui.RoleButton, "Save"); n != 1 {
		t.Fatalf("%d buttons Save, want 1", n)
	}
	if save, doc := nodeBox(t, tt, "Save"), tabBounds(t, tt, "Doc"); save.X+save.W > doc.X || save.Y > doc.Y+doc.H {
		t.Fatalf("Save %v is not before the tab %v in the title bar", save, doc)
	}
	if tt.FramePending() {
		t.Fatal("the form still asks for frames at rest")
	}
}

// T4. In a right-to-left window the tabs start at the right, after the
// insets there, and the "+" is left of the last tab.
func TestTabFormRTL(t *testing.T) {
	for _, bar := range []ui.TitleBar{windowsBar, macBar} {
		k := newTabKit(t, bar, true)
		a, b, g := tabBounds(t, k.tt, "Alpha"), tabBounds(t, k.tt, "Beta"), tabBounds(t, k.tt, "Gamma")
		plus := newButton(t, k.tt)
		if right := a.X + a.W; right > 800-bar.Right || right < 800-bar.Right-20 {
			t.Fatalf("rtl %v: the first tab ends at %v, not at the right inset %v", bar, right, 800-bar.Right)
		}
		if !(b.X+b.W <= a.X && g.X+g.W <= b.X && plus.X+plus.W <= g.X) {
			t.Fatalf("rtl %v: Alpha %v Beta %v Gamma %v + %v not right to left", bar, a, b, g, plus)
		}
		if plus.X < bar.Left {
			t.Fatalf("rtl %v: + %v under the left inset", bar, plus)
		}
	}
}

// T5. Off means unchanged: a TabControl not set as title tabs, closable or
// not, and a header bar's form draw the same with tabform's hooks installed
// as without them.
func TestTabFormOffIsUnchanged(t *testing.T) {
	type node struct {
		role   ui.Role
		label  string
		bounds ui.Rect
		on     bool
	}
	draw := func(closable, header bool) []node {
		nb := TabControl().AddPage("A", Label("page A")).AddPage("B", Label("page B")).SetClosable(closable)
		f := NewForm("Plain", 500, 300).SetContent(nb)
		if header {
			f.UseHeaderBar("sub").PackStart(Button("S")).PackEnd(Button("E"))
		}
		tt := ui.NewTester(f.view, 500, 300)
		tt.SetTitleBar(windowsBar)
		settle(tt)
		var out []node
		for _, n := range tt.Nodes() {
			out = append(out, node{n.Role, n.Label, n.Bounds, n.Checked})
		}
		return out
	}
	mu.Lock()
	h, p := headerTabs, tabPage
	headerTabs, tabPage = nil, nil
	mu.Unlock()
	var off [4][]node
	for i := range off {
		off[i] = draw(i&1 != 0, i&2 != 0)
	}
	mu.Lock()
	headerTabs, tabPage = h, p
	mu.Unlock()
	NewForm("Other", 500, 300).SetTitleTabs(TabControl()) // installs the hooks
	for i := range off {
		if on := draw(i&1 != 0, i&2 != 0); !slices.Equal(on, off[i]) {
			t.Fatalf("closable %v, header %v: with the hooks\n%v\nwithout\n%v", i&1 != 0, i&2 != 0, on, off[i])
		}
	}
}

// T5b. The tabs go back into the control when the header bar hides, and
// after SetTitleTabs(nil), from the first frame, and the title shows again.
func TestTabFormTitleTabsOff(t *testing.T) {
	k := newTabKit(t, windowsBar, false)
	k.f.HeaderBar().SetVisible(false)
	settle(k.tt)
	k.state(t, []string{"Alpha", "Beta", "Gamma"}, 0)
	k.f.HeaderBar().SetVisible(true)
	settle(k.tt)
	// Content changed while the header bar drew the tabs, then the tabs
	// off and the control back as the content.
	k.f.SetContent(Label("elsewhere"))
	settle(k.tt)
	// Shown out of any form meanwhile, it draws its tabs itself.
	other := ui.NewTester(content(k.nb), 500, 300)
	other.Frame()
	if names, _ := tabNames(other); !slices.Equal(names, []string{"Alpha", "Beta", "Gamma"}) {
		t.Fatalf("out of a form: tabs %q", names)
	}
	k.f.SetTitleTabs(nil).SetContent(k.nb)
	k.tt.Frame()
	k.state(t, []string{"Alpha", "Beta", "Gamma"}, 0)
	if !k.tt.HasText("Browser") {
		t.Fatalf("the title is not back: %q", k.tt.Texts())
	}
	if a, title := tabBounds(t, k.tt, "Alpha"), find(t, k.tt, "Browser"); a.Y < title.Y+title.H {
		t.Fatalf("the tab Alpha %v is not under the title %v", a, title)
	}
}

// T6. Setters from another goroutine while the form draws show on the next
// frame, without a race.
func TestTabFormFromGoroutine(t *testing.T) {
	nb := TabControl().AddPage("Alpha", Label("a"))
	f := NewForm("Browser", 800, 400)
	tt := ui.NewTester(f.view, 800, 400)
	tt.SetTitleBar(windowsBar)
	tt.Frame()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		f.SetTitleTabs(nb)
		nb.SetNewPageButton(func() {})
		nb.AddPage("Beta", Label("b"))
		nb.SetClosable(true)
		nb.SetPage(1)
	}()
	for range 20 {
		tt.Frame()
	}
	wg.Wait()
	settle(tt)
	newButton(t, tt)
	if names, ch := tabNames(tt); !slices.Equal(names, []string{"Alpha", "Beta"}) || ch != 1 {
		t.Fatalf("tabs %q chosen %d", names, ch)
	}
	if beta, page := tabBounds(t, tt, "Beta"), find(t, tt, "b"); beta.Y+beta.H > page.Y {
		t.Fatalf("the tab Beta %v is not above its page %v", beta, page)
	}
}

// T7. A frame at rest allocates no more with the tabs in the title bar and
// the "+" than the same TabControl, closable, in a header bar's form.
func TestTabFormAllocations(t *testing.T) {
	frames := func(title bool) float64 {
		nb := TabControl().AddPage("Alpha", Label("a")).AddPage("Beta", Label("b")).SetClosable(true)
		f := NewForm("Browser", 800, 400)
		if title {
			nb.SetNewPageButton(func() {})
			f.SetTitleTabs(nb)
		} else {
			f.UseHeaderBar("")
			f.SetContent(nb)
		}
		tt := ui.NewTester(f.view, 800, 400)
		tt.SetTitleBar(windowsBar)
		for range 10 {
			tt.Frame()
		}
		return allocrun.Least(30, tt.Frame)
	}
	got, ref := frames(true), frames(false)
	t.Logf("allocations in a frame: title tabs %v, the same in a header bar's form %v", got, ref)
	if got > ref {
		t.Fatalf("a frame with title tabs allocates %v, without %v", got, ref)
	}
	// The "+" in a plain form, against the same control without it.
	plain := func(plus bool) float64 {
		nb := TabControl().AddPage("Alpha", Label("a")).AddPage("Beta", Label("b")).SetClosable(true)
		if plus {
			nb.SetNewPageButton(func() {})
		}
		tt := ui.NewTester(NewForm("Plain", 800, 400).SetContent(nb).view, 800, 400)
		for range 10 {
			tt.Frame()
		}
		return allocrun.Least(30, tt.Frame)
	}
	got, ref = plain(true), plain(false)
	t.Logf("allocations in a frame: a plain TabControl with the + %v, without %v", got, ref)
	if got > ref {
		t.Fatalf("a frame with the + allocates %v, without %v", got, ref)
	}
}
