package widget

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Without a skin, what is typed into has the fork's look: the fill of
// fields and the controls' outline, in the light theme and the dark one; a
// ComboBox that is not typed into has that outline around the theme's
// surface, and a Switch's track is that outline while off.
func TestFieldsHaveTheForksLook(t *testing.T) {
	calmOff()
	near := func(got color.RGBA, want style.Color) bool {
		d := func(a, b uint8) bool { return int(a)+2 >= int(b) && int(b)+2 >= int(a) }
		return d(got.R, want.R) && d(got.G, want.G) && d(got.B, want.B)
	}
	fields := []struct {
		name string
		make func() Control
		fill bool
	}{
		{"TextBox", func() Control { return TextBox() }, true},
		{"MultilineTextBox", func() Control { return MultilineTextBox() }, true},
		{"NumericUpDown", func() Control { return NumericUpDown(0, 100, 1) }, true},
		{"NumericUpDown.SideButtons", func() Control { return NumericUpDown(0, 100, 1).SideButtons() }, true},
		{"ComboBox.Editable", func() Control { return ComboBox(Option{"a", "A"}).Editable() }, true},
		{"TokenEdit", func() Control { return TokenEdit() }, true},
		{"ComboBox", func() Control { return ComboBox(Option{"a", "A"}) }, false},
		{"Switch", func() Control { return Switch() }, false},
	}
	for _, dark := range []bool{false, true} {
		line, fill := plainOutline, plainField
		if dark {
			line, fill = plainOutlineDark, plainFieldDark
		}
		for _, f := range fields {
			tt := NewTester(t, VBox(0).Add(f.make()), 300, 80)
			tt.SetDark(dark)
			tt.Settle()
			img := tt.Image()
			x := 0
			if f.name == "Switch" {
				x = 20 // the track, off, past the knob
			}
			if got := img.RGBAAt(x, 10); !near(got, line) {
				t.Errorf("dark %v, %s: the outline is %v, want %v", dark, f.name, got, line)
			}
			if got := img.RGBAAt(8, 10); f.fill && !near(got, fill) {
				t.Errorf("dark %v, %s: the fill is %v, want %v", dark, f.name, got, fill)
			}
		}
	}
	// The focus takes the outline to the accent.
	tt := NewTester(t, VBox(0).Add(TextBox().SetAccessibleName("tb")), 300, 80)
	tt.Find(ByLabel("tb")).Click()
	tt.Settle()
	if got := tt.Image().RGBAAt(0, 10); near(got, plainOutline) {
		t.Errorf("a focused TextBox keeps the outline %v, not the accent", got)
	}
}

// A NumericUpDown at its minimum shows its up arrow, which still steps, as
// dark as the text, and its down arrow faint, as the fork's.
func TestNumericUpDownArrowsAtTheMinimum(t *testing.T) {
	calmOff()
	n := NumericUpDown(0, 100, 1)
	tt := NewTester(t, VBox(0).Add(n), 250, 60)
	tt.Settle()
	img := tt.Image()
	darkest := func(r ui.Rect) int {
		d := 255
		for x := int(r.X); x < int(r.X+r.W); x++ {
			for y := int(r.Y); y < int(r.Y+r.H); y++ {
				d = min(d, int(img.RGBAAt(x, y).R))
			}
		}
		return d
	}
	up := darkest(tt.Find(ByRole(ui.RoleButton).Label("Increase")).Bounds())
	down := darkest(tt.Find(ByRole(ui.RoleButton).Label("Decrease")).Bounds())
	if up > 80 {
		t.Errorf("the up arrow's darkest pixel is %d, want the text's dark (the fork's: 24)", up)
	}
	if down < 160 {
		t.Errorf("the disabled down arrow's darkest pixel is %d, want the fork's faint muted text (172)", down)
	}
	n.SetValue(5)
	tt.Settle()
	img = tt.Image()
	if down := darkest(tt.Find(ByRole(ui.RoleButton).Label("Decrease")).Bounds()); down > 80 {
		t.Errorf("enabled again, the down arrow's darkest pixel is %d, want the text's dark", down)
	}
	n.SetValue(0)
	tt.Settle()
	img = tt.Image()
	if down := darkest(tt.Find(ByRole(ui.RoleButton).Label("Decrease")).Bounds()); down < 160 {
		t.Errorf("at the minimum again, the down arrow's darkest pixel is %d, want it faint", down)
	}
}

// Without a skin, an unchecked check box's or radio button's box is in the
// controls' outline, as the fork's; checked, it is ui's fill, and the pointer
// over it takes the outline to the accent.
func TestCheckBoxesHaveTheForksOutline(t *testing.T) {
	calmOff()
	// A radio button's edge is a circle's, smoothed.
	tol := map[string]int{"CheckBox": 2, "RadioButton": 9}
	for _, dark := range []bool{false, true} {
		line := plainOutline
		if dark {
			line = plainOutlineDark
		}
		for _, kind := range []string{"CheckBox", "RadioButton"} {
			for _, on := range []bool{false, true} {
				var w Control = CheckBox("Mark").SetChecked(on)
				if kind == "RadioButton" {
					w = RadioButton("Mark").SetChecked(on)
				}
				tt := NewTester(t, VBox(4).Add(w), 200, 60)
				tt.SetDark(dark)
				tt.Settle()
				b := tt.Find(ByLabel("Mark")).Bounds()
				at := func() color.RGBA { return tt.Image().RGBAAt(int(b.X), int(b.Y+b.H/2)) }
				near := func(got color.RGBA, want style.Color) bool {
					d := func(a, b uint8) bool { return int(a)+tol[kind] >= int(b) && int(b)+tol[kind] >= int(a) }
					return d(got.R, want.R) && d(got.G, want.G) && d(got.B, want.B)
				}
				if got := at(); near(got, line) == on {
					t.Errorf("dark %v, %s checked %v: the box's edge is %v; the outline %v is for unchecked boxes alone", dark, kind, on, got, line)
				}
				if on {
					continue
				}
				tt.MoveTo(ui.Point{X: b.X + 4, Y: b.Y + b.H/2})
				tt.Settle()
				if got := at(); near(got, line) {
					t.Errorf("dark %v, %s under the pointer: the box's edge is still the outline %v", dark, kind, got)
				}
			}
		}
	}
}
