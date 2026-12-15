package widget

// The findings of review 3h (strips, bars and simple controls), ported
// from its repros: each asserts the fork's (cdfe43403) behaviour.

import (
	"fmt"
	"image"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
)

func zFindNode(tt *Tester, role any, name string) (ui.AccessInfo, bool) {
	for _, a := range tt.AccessAll() {
		if any(a.Role) == role && a.Name == name {
			return a, true
		}
	}
	return ui.AccessInfo{}, false
}

// 1. Under Calm, the 3h controls are as high as a Button (the skin's
// ControlHeight), as on the fork.
func TestCalmStripControlsAreAsHighAsAButton(t *testing.T) {
	useCalm(t, true)
	tt := zTester(t, VBox(4).Add(Button("Plain")), 360, 100)
	want := tt.Find(ByLabel("Plain")).Bounds().H
	type tc struct {
		name string
		ctl  Control
		role any
		node string
	}
	for _, c := range []tc{
		{"CheckButton", CheckButton("Bold"), ui.RoleToggleButton, "Bold"},
		{"Segmented", Segmented("Day", "Week"), ui.RoleRadioGroup, ""},
		{"SplitButton", SplitButton("Save"), ui.RoleButton, "Save"},
		{"ToolButton in a ToolStrip", ToolStrip(ToolButton("New")), ui.RoleButton, "New"},
	} {
		tt := zTester(t, VBox(4).Add(c.ctl), 360, 100)
		a, ok := zFindNode(tt, c.role, c.node)
		if !ok {
			t.Errorf("%s: no node", c.name)
			continue
		}
		if a.Bounds.H < want-3 { // the fork's split parts are 34 in a group of 36
			t.Errorf("%s is %.0f high under Calm, a Button %.0f", c.name, a.Bounds.H, want)
		}
	}
	// SearchBox: two in a VBox(4) are a Button's height apart.
	tt = zTester(t, VBox(4).Add(SearchBox(), SearchBox()), 360, 200)
	f := tt.FindAll(ByRole(ui.RoleTextField))
	if d := f[1].Bounds().Y - f[0].Bounds().Y; d < want+4-1 {
		t.Errorf("SearchBox is %.0f high under Calm (the next one %.0f below), a Button %.0f", d-4, d, want)
	}
}

// 4. Under Calm, a checked ToolButton is filled as the fork's tool strip
// fills it (grey), not with a CheckButton's accent.
func TestCalmCheckedToolButtonIsNotACheckButton(t *testing.T) {
	useCalm(t, true)
	sample := func(c Control, role any, name string) [3]uint8 {
		tt := zTester(t, VBox(4).Add(c), 360, 100)
		a, ok := zFindNode(tt, role, name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		im := tt.Image()
		s := float32(im.Bounds().Dx()) / 360
		p := image.Pt(int((a.Bounds.X+6)*s), int((a.Bounds.Y+a.Bounds.H/2)*s))
		o := im.PixOffset(p.X, p.Y)
		return [3]uint8{im.Pix[o], im.Pix[o+1], im.Pix[o+2]}
	}
	tool := sample(ToolStrip(ToolButton("Bold").SetToggle(true).SetChecked(true)), ui.RoleToggleButton, "Bold")
	check := sample(CheckButton("Bold").SetChecked(true), ui.RoleToggleButton, "Bold")
	t.Logf("checked ToolButton %x, checked CheckButton %x", tool, check)
	if want := [3]uint8{0xdf, 0xe3, 0xe9}; tool != want { // Calm's SurfacePressed, the fork's pixel
		t.Errorf("a checked ToolButton under Calm is filled %x, want the fork's %x", tool, want)
	}
	if tool == check {
		t.Errorf("a checked ToolButton under Calm is filled %x, a checked CheckButton's accent; the fork's is grey", tool)
	}
}

// 5. A toggle ToolButton is as wide as a plain one of the same text.
func TestToggleToolButtonIsAsWideAsAPlainOne(t *testing.T) {
	tt := zTester(t, ToolStrip(ToolButton("Bold"), ToolButton("Bold").SetToggle(true)), 400, 100)
	plain, _ := zFindNode(tt, ui.RoleButton, "Bold")
	toggle, _ := zFindNode(tt, ui.RoleToggleButton, "Bold")
	if toggle.Bounds.W > plain.Bounds.W+1 {
		t.Errorf("toggle ToolButton %.0f wide, plain %.0f", toggle.Bounds.W, plain.Bounds.W)
	}
}

func (l *zLog) add(format string, a ...any) {
	l.mu.Lock()
	l.ev = append(l.ev, fmt.Sprintf(format, a...))
	l.mu.Unlock()
}

// take returns the events since the last take.
func (l *zLog) take() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := strings.Join(l.ev, ",")
	l.ev = nil
	return "[" + s + "]"
}

func zTester(t *testing.T, c Control, w, h int) *Tester {
	tt := NewTester(t, c, w, h)
	tt.Settle()
	return tt
}

// zFocused names the focused node.
func zFocused(tt *Tester) string {
	for _, a := range tt.AccessAll() {
		if a.Focused {
			return fmt.Sprintf("%s %q", roleName(a.Role), a.Name)
		}
	}
	return "none"
}

// zKey presses a key, settles, and returns the focused node.
func zKey(tt *Tester, m ui.Modifiers, k ui.Key) {
	tt.Tester.Key(m, k)
	tt.Settle()
}

func zCenter(r ui.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }

// zGo runs fn on another goroutine and waits for it, with no frame between.
func zGo(fn func()) {
	done := make(chan struct{})
	go func() { fn(); close(done) }()
	<-done
}

type zStrip struct {
	f                                    *Form
	newB, bold, cut, del, help, mnemonic *ToolButtonWidget
	ready, pos                           *StatusLabelWidget
	box                                  *TextBoxWidget
}

func zStripForm(log *zLog, w, h int) zStrip {
	var s zStrip
	s.newB = ToolButton("New").OnClick(func() { log.add("new") })
	s.bold = ToolButton("Bold").SetToggle(true)
	s.bold.OnChange(func() { log.add("bold %v", s.bold.Checked()) })
	s.cut = ToolButton("").SetIcon(navIcon).SetTooltip("Cut").OnClick(func() { log.add("cut") })
	s.del = ToolButton("Delete").Destructive().OnClick(func() { log.add("delete") })
	s.mnemonic = ToolButton("&Open").OnClick(func() { log.add("open") })
	s.help = ToolButton("Help").OnClick(func() { log.add("help") })
	s.ready = StatusLabel("Ready")
	s.pos = StatusLabel("Ln 1").SetIcon(navIcon)
	s.box = TextBox()
	s.f = NewForm("Shell", w, h).
		ToolStrip(ToolStrip(s.newB, s.bold, Separator(), s.cut, s.del, s.mnemonic, Spring(), s.help)).
		StatusStrip(StatusStrip(s.ready, Spring(), s.pos))
	s.f.SetContent(s.box)
	return s
}

type zLog struct {
	mu sync.Mutex
	ev []string
}

// 10 (inherited). A setter that remakes the control, from another
// goroutine, then a key at once: the key acts, from the setter's state.
func TestKeyRightAfterARemakingSetterIsNotLost(t *testing.T) {
	{
		tb := TrackBar(0, 100).SetValue(40)
		tt := zTester(t, tb, 400, 100)
		tt.Find(ByRole(ui.RoleSlider)).Focus()
		tt.Settle()
		zGo(func() { tb.SetStep(25) })
		zKey(tt, 0, ui.KeyRight)
		if tb.Value() != 75 {
			t.Errorf("TrackBar SetStep(25) from a goroutine, then Right: %g, want 75", tb.Value())
		}
	}
	{
		r := RangeTrackBar(0, 100).SetValues(20, 40)
		tt := zTester(t, r, 400, 100)
		tt.Find(ByRole(ui.RoleSlider).Label("maximum")).Focus()
		tt.Settle()
		zGo(func() { r.SetStep(25) })
		zKey(tt, 0, ui.KeyRight)
		if _, hi := r.Values(); hi != 75 {
			t.Errorf("RangeTrackBar SetStep(25) from a goroutine, then Right on the high knob: %g, want 75", hi)
		}
	}
	{
		s := Segmented("A", "B", "C")
		tt := zTester(t, s, 400, 100)
		tt.Find(ByLabel("A")).Focus()
		tt.Settle()
		zGo(func() { s.SetFillWidth(true) })
		zKey(tt, 0, ui.KeyRight)
		if s.Selected() != 1 {
			t.Errorf("Segmented SetFillWidth from a goroutine, then Right: %d, want 1", s.Selected())
		}
	}
	{
		b := ToolButton("Bold")
		tt := zTester(t, ToolStrip(b), 400, 100)
		tt.Find(ByLabel("Bold")).Focus()
		tt.Settle()
		zGo(func() { b.SetToggle(true) })
		zKey(tt, 0, ui.KeySpace)
		if !b.Checked() {
			t.Errorf("ToolButton SetToggle(true) from a goroutine, then Space: not checked")
		}
	}
	{
		tb := TextBox() // SetSuggestions remakes it
		tt := zTester(t, VBox(0).Add(tb), 400, 200)
		tt.Find(ByRole(ui.RoleTextField)).Focus()
		tt.Settle()
		zGo(func() { tb.SetSuggestions("Hanoi", "Hue") })
		tt.Tester.Type("x")
		tt.Settle()
		if tb.Text() != "x" {
			t.Errorf("TextBox SetSuggestions from a goroutine, then x: %q (focus %s)", tb.Text(), zFocused(tt))
		}
	}
}

// 11 (inherited). A focused control hidden, then shown, has the focus back,
// unless the focus moved meanwhile; while hidden, keys go nowhere.
func TestFocusComesBackAfterHideAndShow(t *testing.T) {
	tb := TrackBar(0, 100).SetStep(10).SetValue(40)
	tt := zTester(t, VBox(0).Add(Label("first"), tb, Button("other")), 400, 200)
	tt.Find(ByRole(ui.RoleSlider)).Focus()
	tt.Settle()
	tb.SetVisible(false)
	tt.Settle()
	zKey(tt, 0, ui.KeyRight)
	if tb.Value() != 40 || zFocused(tt) != "none" {
		t.Errorf("TrackBar hidden, then Right: %g, focus %s; want 40, none", tb.Value(), zFocused(tt))
	}
	tb.SetVisible(true)
	tt.Settle()
	zKey(tt, 0, ui.KeyRight)
	if tb.Value() != 50 {
		t.Errorf("TrackBar hidden and shown, then Right: %g, want 50 (focus %s)", tb.Value(), zFocused(tt))
	}

	// The focus moved while it was hidden: it stays where it went.
	tb.SetVisible(false)
	tt.Settle()
	tt.Find(ByLabel("other")).Focus()
	tt.Settle()
	tb.SetVisible(true)
	tt.Settle()
	if f := zFocused(tt); f != `button "other"` {
		t.Errorf("focus moved to other while the TrackBar hid, then it shows: focus %s", f)
	}

	b, x, cb := Button("Plain"), TextBox(), CheckBox("Check")
	for _, c := range []struct {
		name string
		ctl  Control
		q    Query
		vis  func(bool)
	}{{"Button", b, ByLabel("Plain"), func(v bool) { b.SetVisible(v) }},
		{"TextBox", x, ByRole(ui.RoleTextField), func(v bool) { x.SetVisible(v) }},
		{"CheckBox", cb, ByLabel("Check"), func(v bool) { cb.SetVisible(v) }}} {
		tt := zTester(t, VBox(0).Add(Label("first"), c.ctl, Button("other")), 400, 300)
		tt.Find(c.q).Focus()
		tt.Settle()
		was := zFocused(tt)
		c.vis(false)
		tt.Settle()
		c.vis(true)
		tt.Settle()
		if now := zFocused(tt); now != was {
			t.Errorf("%s hidden and shown: focus %s, was %s", c.name, now, was)
		}
	}

	// BreadCrumb makes its links anew as it hides: the one in the same place
	// has the focus back.
	crumb := BreadCrumb("A", "B", "C")
	tt = zTester(t, VBox(0).Add(Button("first"), crumb), 400, 200)
	tt.Find(ByRole(ui.RoleLink).Label("B")).Focus()
	tt.Settle()
	crumb.SetVisible(false)
	tt.Settle()
	crumb.SetVisible(true)
	tt.Settle()
	if f := zFocused(tt); f != `link "B"` {
		t.Errorf("BreadCrumb hidden and shown: focus %s, want link B", f)
	}

	// A box hidden with the focus in it gives it back to the same control.
	inner := TrackBar(0, 100).SetStep(10).SetValue(40)
	box := VBox(0).Add(Button("a"), inner)
	tt = zTester(t, VBox(0).Add(box, Button("other")), 400, 200)
	tt.Find(ByRole(ui.RoleSlider)).Focus()
	tt.Settle()
	box.SetVisible(false)
	tt.Settle()
	box.SetVisible(true)
	tt.Settle()
	zKey(tt, 0, ui.KeyRight)
	if inner.Value() != 50 {
		t.Errorf("a box hidden and shown, then Right on its TrackBar: %g, want 50 (focus %s)", inner.Value(), zFocused(tt))
	}
}

// 7. Alt+Down on a SplitButton's arrow part opens its menu.
func TestSplitButtonArrowAltDownOpensTheMenu(t *testing.T) {
	sb := SplitButton("Save", MenuItem{Text: "Save as"})
	tt := zTester(t, sb, 400, 200)
	tt.Find(ByLabel("More options")).Focus()
	tt.Settle()
	zKey(tt, ui.Alt, ui.KeyDown)
	if len(tt.Menu()) == 0 {
		t.Errorf("Alt+Down on the arrow part opened no menu (focus %s)", zFocused(tt))
	}
}

// 9. Assistive technology sees a SplitButton's two parts in a group.
func TestSplitButtonPartsAreAGroup(t *testing.T) {
	tt := zTester(t, SplitButton("Save"), 400, 100)
	if !tt.Has(ByRole(ui.RoleGroup)) {
		t.Errorf("no group around the split button's parts")
	}
}

// 3. TrackBar's keys move as the fork's: the arrows by 1% of the range (or
// the step), Page Up and Page Down by 10% (at least a step).
func TestTrackBarKeyStepsAsTheForks(t *testing.T) {
	for _, c := range []struct {
		step, from float64
		key        ui.Key
		want       float64
	}{{0, 50, ui.KeyRight, 51}, {0, 50, ui.KeyLeft, 49}, {0, 50, ui.KeyPageUp, 60}, {0, 50, ui.KeyPageDown, 40},
		{10, 50, ui.KeyPageUp, 60}, {10, 50, ui.KeyPageDown, 40}, {7, 49, ui.KeyPageUp, 56}} {
		tb := TrackBar(0, 100).SetStep(c.step).SetValue(c.from)
		tt := zTester(t, tb, 400, 100)
		tt.Find(ByRole(ui.RoleSlider)).Focus()
		tt.Settle()
		zKey(tt, 0, c.key)
		if tb.Value() != c.want {
			t.Errorf("step %g, at %g, key %d: %g, want %g", c.step, c.from, c.key, tb.Value(), c.want)
		}
		if c.key == ui.KeyRight && c.step == 0 {
			if a, _ := zFindNode(tt, ui.RoleSlider, ""); a.Step != 1 {
				s := a.Step
				t.Errorf("continuous track tells assistive technology a step of %g, want 1", s)
			}
		}
	}
}

// 8. Right on the last item of a tool strip wraps to the first.
func TestToolStripArrowsWrap(t *testing.T) {
	var log zLog
	s := zStripForm(&log, 120, 300)
	tt := TestForm(t, s.f)
	tt.Settle()
	tt.Find(ByLabel("More")).Focus()
	tt.Settle()
	zKey(tt, 0, ui.KeyRight)
	if f := zFocused(tt); f != `button "New"` {
		t.Errorf("Right on More (the last): focus %s, want the first, New", f)
	}
}

// 6. Focus() on a ToolButton gone into the overflow menu, then Space, does
// not click another button.
func TestFocusOnAnOverflowedToolButtonClicksNoOther(t *testing.T) {
	var log zLog
	s := zStripForm(&log, 120, 300)
	tt := TestForm(t, s.f)
	tt.Settle()
	s.newB.Focus()
	tt.Settle()
	s.bold.Focus() // overflowed
	tt.Settle()
	zKey(tt, 0, ui.KeySpace)
	if ev := log.take(); ev != "[]" {
		t.Errorf("Focus() on the overflowed Bold, then Space, ran %s (focus %s)", ev, zFocused(tt))
	}
}

// 2. A BreadCrumb narrower than its items keeps each item's text inside its
// link: the fork shortens them; new draws them over each other.
func TestBreadCrumbTextsStayInTheirLinks(t *testing.T) {
	tt := zTester(t, BreadCrumb("C:", "Users", "ada", "Documents", "Projects", "mygo"), 200, 60)
	nodes := tt.AccessAll()
	for i, a := range nodes {
		if a.Role != ui.RoleLink || i+1 >= len(nodes) || nodes[i+1].Role != ui.RoleText {
			continue
		}
		txt := nodes[i+1]
		if right, end := txt.Bounds.X+txt.Bounds.W, a.Bounds.X+a.Bounds.W; right > end+1 && !txt.Offscreen {
			t.Errorf("crumb %q: text ends at %.0f, its link at %.0f", a.Name, right, end)
		}
	}
}

// At 220 DIPs the current item shows too, shortened as the others, as the
// fork's did.
func TestBreadCrumbCurrentItemShowsWhenNarrow(t *testing.T) {
	tt := zTester(t, BreadCrumb("C:", "Users", "ada", "Documents", "Projects", "mygo"), 220, 60)
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleText && a.Name == "mygo" && (a.Offscreen || a.Bounds.W <= 0 || a.Bounds.X+a.Bounds.W > 221) {
			t.Errorf("the current item at %v, offscreen %v", a.Bounds, a.Offscreen)
		}
	}
}

// Focus() on a control that a box, a tab page or a closed section hides
// waits and leaves the focus where it is: only a strip's overflow menu
// takes it away.
func TestFocusOnAControlHiddenByItsBoxLeavesTheFocus(t *testing.T) {
	for _, c := range []struct {
		name string
		mk   func(b Control) Control
	}{
		{"hidden box", func(b Control) Control { return VBox(0).Add(b).SetVisible(false) }},
		{"tab page", func(b Control) Control { return TabControl().AddPage("one", Label("x")).AddPage("two", b) }},
		{"closed accordion", func(b Control) Control { return Accordion().AddSection("s", b).SetOpen(-1) }},
	} {
		a, b := Button("A"), Button("B")
		tt := tester(t, VBox(0).Add(a, c.mk(b)))
		a.Focus()
		tt.Frame()
		b.Focus()
		tt.Frame()
		tt.Frame()
		if got := focused(tt); got != "A" {
			t.Errorf("%s: Focus() on B there moved the focus from A to %q", c.name, got)
		}
	}
}
