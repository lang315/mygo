package widget

import (
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// redPixels counts the pixels of a clearly red hue inside r of the frame.
func redPixels(tt *Tester, r ui.Rect) int {
	img := tt.Image()
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			if c.R > 180 && c.G < 90 && c.B < 90 {
				n++
			}
		}
	}
	return n
}

// valued is a field that Rule takes, as a TextBox is until that is ported.
type valued struct {
	*CustomWidget
	value string
}

func newValued(value string) *valued {
	v := &valued{value: value}
	v.CustomWidget = field(value)
	return v
}

func (v *valued) bindValue() string  { mu.Lock(); defer mu.Unlock(); return v.value }
func (v *valued) bindApply(s string) { v.change(func() { v.value = s }) }

// A control shows its error as a mark over it, at its end, and for assistive
// technology as an invalid value with the message before its own tooltip. The
// mark moves nothing, and goes with the error.
func TestAnErrorMarksAControl(t *testing.T) {
	ep := ErrorProvider()
	in := field("ERR").SetAccessibleName("Full name")
	tt := NewTester(t, VBox(8).Add(Label("Name"), in), 400, 200)
	access := func() ui.AccessInfo { a, _ := tt.AccessByRole(ui.RoleTextField, "Full name"); return a }
	field := tt.Find(ByRole(ui.RoleTextField))
	box := field.Bounds()
	inside := ui.Rect{X: box.X + 3, Y: box.Y + 3, W: box.W - 6, H: box.H - 6} // its border is red too
	for round, tooltip := range []string{"", "Your name", ""} {
		in.SetTooltip(tooltip)
		ep.SetError(in, "Name is required")
		tt.Settle()
		want := "Name is required"
		if tooltip != "" {
			want += "\n" + tooltip
		}
		n := access()
		if !n.Invalid || n.Description != want || field.Bounds() != box {
			t.Errorf("round %d: invalid %v, description %q, want %q; at %v, before %v", round, n.Invalid, n.Description, want, field.Bounds(), box)
		}
		if got := tt.Announcements(); len(got) != 0 {
			t.Errorf("round %d: setting an error announced %q", round, got)
		}
		end := ui.Rect{X: box.X + box.W - errorMarkInset - errorMarkSize, Y: inside.Y, W: errorMarkSize, H: inside.H}
		if all, at := redPixels(tt, inside), redPixels(tt, end); at == 0 || all != at {
			t.Errorf("round %d: %d red pixels, %d of them at the end of the field", round, all, at)
		}
		tt.SetDirection(ui.RightToLeft)
		tt.Settle()
		if b := field.Bounds(); redPixels(tt, ui.Rect{X: b.X + 3, Y: b.Y + 3, W: 20, H: b.H - 6}) == 0 {
			t.Errorf("round %d: right to left, the mark is not at the left end", round)
		}
		tt.SetDirection(ui.LeftToRight)
		ep.SetError(in, "")
		tt.Settle()
		if n := access(); n.Invalid || n.Description != tooltip || redPixels(tt, ui.Rect{W: 400, H: 200}) != 0 {
			t.Errorf("round %d: the error stayed: invalid %v, description %q", round, n.Invalid, n.Description)
		}
	}
}

// The mark's glyph follows the skin, as it changes under a shown error.
func TestTheErrorGlyphFollowsTheSkin(t *testing.T) {
	ep, in := ErrorProvider(), Button("A button of some width")
	tt := NewTester(t, VBox(8).Add(in), 400, 200)
	ep.SetError(in, "bad")
	tt.Settle()
	b := tt.Find(ByRole(ui.RoleButton)).Bounds()
	bar := ui.Rect{X: b.X + b.W - errorMarkInset - errorMarkSize/2 - 1, Y: b.Y + (b.H-errorMarkSize)/2 + 3, W: 2, H: errorMarkSize - 9}
	if n := countNear(tt.Image(), bar, false, plainErrorGlyph, 24); n < 3 {
		t.Errorf("without a skin: %d white pixels in the glyph", n)
	}
	light, dark := useTestSkin(t)
	skinhook.Changed()
	tt.Settle()
	if n := countNear(tt.Image(), bar, false, light.Danger.On, 24); n < 3 {
		t.Errorf("light: %d pixels of the skin's color in the glyph", n)
	}
	tt.SetDark(true)
	tt.Settle()
	if n := countNear(tt.Image(), bar, false, dark.Danger.On, 24); n < 3 {
		t.Errorf("dark: %d pixels of the skin's color in the glyph", n)
	}
}

// pages is a container that shows one of its children at a time.
type pages struct {
	*CustomWidget
	all []Control
	at  int
}

func newPages(all ...Control) *pages {
	p := &pages{all: all}
	p.CustomWidget = Custom(func(*ui.Context) ui.Element {
		return ui.Column().Children(func() { View(p.all[p.at])() })
	})
	return p
}

func (p *pages) children() []Control { return p.all }
func (p *pages) showPage(i int)      { p.Change(func() { p.at = i }) }

// FocusFirst goes to the first control in Tab's order that can take the focus,
// and shows the pages it is on, one in another.
func TestFocusFirstOfAForm(t *testing.T) {
	ep := ErrorProvider()
	hidden, disabled, in, paged, last := field(""), field(""), field(""), field("paged"), field("last")
	inner := newPages(Label("1"), paged)
	outer := newPages(Label("a"), VBox(0).Add(inner))
	f := NewForm("focus", 400, 300).SetContent(VBox(4).Add(hidden.SetVisible(false), disabled.SetDisabled(true),
		VBox(0).Add(in).SetDisabled(true), outer, last))
	tt := TestForm(t, f)
	if ep.FocusFirst(f) {
		t.Error("FocusFirst said yes with no error")
	}
	for _, w := range []*CustomWidget{last, hidden, disabled, in} {
		ep.SetError(w, "bad")
	}
	focused := func(value string) bool {
		tt.Settle()
		for _, n := range tt.FindAll(ByRole(ui.RoleTextField)) {
			if n.Focused() {
				return n.Value() == value
			}
		}
		return false
	}
	if !ep.FocusFirst(f) || !focused("last") {
		t.Error("the focus did not go past the controls that cannot take it")
	}
	ep.SetError(paged, "bad")
	if !ep.FocusFirst(f) || !focused("paged") || outer.at != 1 || inner.at != 1 {
		t.Errorf("the focus did not go to the page: pages %d and %d", outer.at, inner.at)
	}
}

// ValidateChildren runs the handlers, then the rules, of every control but the
// hidden, in order, and announces the first failure once.
func TestValidateChildrenOfAForm(t *testing.T) {
	ep := ErrorProvider()
	var ran []string
	mk := func(name, msg string) *valued {
		v := newValued("")
		v.OnValidating(func() bool { ran = append(ran, name); ep.SetError(v, msg); return msg == "" })
		return v
	}
	ruled := newValued("")
	Rule(ep, ruled, Required("required"))
	f := NewForm("v", 400, 300).SetContent(VBox(4).Add(ruled, mk("a", ""), newPages(Label("x"), mk("paged", "first")),
		mk("hidden", "no").SetVisible(false), mk("off", "second").SetDisabled(true)))
	tt := TestForm(t, f)
	if f.ValidateChildren() {
		t.Error("it said true")
	}
	if want := []string{"a", "paged", "off"}; !slices.Equal(ran, want) {
		t.Errorf("ran %q, want %q", ran, want)
	}
	tt.Settle()
	if got := tt.Announcements(); !slices.Equal(got, []string{"first"}) || ep.Error(ruled) != "required" {
		t.Errorf("announced %q, the rule says %q", got, ep.Error(ruled))
	}
	ep.Clear()
	if ep.HasErrors() {
		t.Error("errors after Clear")
	}
}

// The rules of a control run as the focus leaves it, after its OnFocusOut, for
// the providers that ask, and also where the rule came after the focus.
func TestRulesOnLeave(t *testing.T) {
	for i, late := range []bool{false, true, false} {
		var ran []string
		want := []string{"out", "rule"}
		ep := ErrorProvider().SetValidateOnLeave(true)
		in, other := newValued(""), field("")
		if i < 2 {
			in.OnFocusOut(func() { ran = append(ran, "out") })
		} else {
			want = want[1:] // with rules alone
		}
		rule := func() {
			Rule(ep, in, func(string) string { ran = append(ran, "rule"); return "bad" })
			Rule(ErrorProvider(), in, func(string) string { ran = append(ran, "quiet"); return "" })
		}
		if !late {
			rule()
		}
		tt := NewTester(t, VBox(4).Add(in, other), 400, 200)
		in.Focus()
		tt.Settle()
		if late {
			rule()
		}
		tt.Settle()
		other.Focus()
		tt.Settle()
		if !slices.Equal(ran, want) || ep.Error(in) != "bad" {
			t.Errorf("round %d: ran %q, want %q; error %q", i, ran, want, ep.Error(in))
		}
	}
}
