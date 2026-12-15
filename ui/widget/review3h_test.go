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
