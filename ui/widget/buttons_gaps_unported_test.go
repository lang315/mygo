//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SetAccessibleName names the control itself, not a box around it, plain
// and in a Fields row, whose label it wins over; a group of controls, and a
// container, is named as a group. An icon-only button's name wins over its
// tooltip.
func TestSetAccessibleNameOnEveryControl(t *testing.T) {
	key := func(r *namedRow) int { return r.id }
	text := func(r *namedRow) string { return "x" }
	ab := []Option{{"a", "A"}, {"b", "B"}}
	for _, c := range []struct {
		name string
		role ui.AccessRole
		make func() Control
	}{
		{"Button", ui.RoleButton, func() Control { return Button("Go").SetAccessibleName("ZZ") }},
		{"icon-only Button", ui.RoleButton, func() Control {
			return Button("").SetIcon(chevronDown).SetTooltip("Tip").SetAccessibleName("ZZ")
		}},
		{"ToolButton", ui.RoleButton, func() Control {
			return ToolStrip(ToolButton("").SetIcon(chevronDown).SetTooltip("Tip").SetAccessibleName("ZZ"))
		}},
		{"LinkLabel", ui.RoleLink, func() Control { return LinkLabel("Site", "https://example.com").SetAccessibleName("ZZ") }},
		{"Toggle", ui.RoleToggleButton, func() Control { return Toggle("T").SetAccessibleName("ZZ") }},
		{"CheckBox", ui.RoleCheckBox, func() Control { return CheckBox("C").SetAccessibleName("ZZ") }},
		{"Switch", ui.RoleSwitch, func() Control { return Switch().SetAccessibleName("ZZ") }},
		{"CheckBoxGroup", ui.RoleGroup, func() Control { return CheckBoxGroup(false, ab...).SetAccessibleName("ZZ") }},
		{"TagSelect", ui.RoleGroup, func() Control { return TagSelect(ab...).SetAccessibleName("ZZ") }},
		{"RadioGroup", ui.RoleRadioGroup, func() Control { return RadioGroup(false, ab...).SetAccessibleName("ZZ") }},
		{"RangeSpin", ui.RoleGroup, func() Control { return RangeSpin(0, 10, 0, 10, 1, "to", "").SetAccessibleName("ZZ") }},
		{"ComboBox", ui.RolePopUpButton, func() Control { return ComboBox(ab...).SetAccessibleName("ZZ") }},
		{"ProgressBar", ui.RoleProgress, func() Control { return ProgressBar().SetAccessibleName("ZZ") }},
		{"DateTimePicker", ui.RolePopUpButton, func() Control { return DateTimePicker().SetAccessibleName("ZZ") }},
		{"MonthCalendar", ui.RoleTable, func() Control { return MonthCalendar().SetAccessibleName("ZZ") }},
		{"DomainUpDown", ui.RoleStepper, func() Control { return DomainUpDown("a", "b").SetAccessibleName("ZZ") }},
		{"MaskedTextBox", ui.RoleTextField, func() Control { return MaskedTextBox("000").SetAccessibleName("ZZ") }},
		{"MenuButton", ui.RoleMenuButton, func() Control { return MenuButton("M").SetAccessibleName("ZZ") }},
		{"TextBox", ui.RoleTextField, func() Control { return TextBox().SetAccessibleName("ZZ") }},
		{"MultilineTextBox", ui.RoleTextField, func() Control { return MultilineTextBox().SetAccessibleName("ZZ") }},
		{"TrackBar", ui.RoleSlider, func() Control { return TrackBar(0, 10).SetAccessibleName("ZZ") }},
		{"ListBox", ui.RoleList, func() Control { return ListBox(key, text).SetAccessibleName("ZZ") }},
		{"TreeView", ui.RoleTree, func() Control { return TreeView(key, text).SetAccessibleName("ZZ") }},
		{"VBox", ui.RoleGroup, func() Control { return VBox(0).Add(TextBox()).SetAccessibleName("ZZ") }},
	} {
		for _, inRow := range []bool{false, true} {
			w := c.make()
			if inRow {
				w = Fields().Row("Row", w)
			}
			tt := NewTester(t, VBox(0).Add(w), 0, 0)
			named := tt.FindAll(ByLabel("ZZ"))
			if len(named) != 1 || named[0].Role() != c.role {
				t.Errorf("%s (in a row: %v): named %v, want one %s", c.name, inRow, named, roleName(c.role))
				continue
			}
			if inRow && tt.Has(ByRole(c.role).Label("Row")) {
				t.Errorf("%s: the row's label names it over its accessible name", c.name)
			}
			if tt.Has(ByLabel("Tip")) {
				t.Errorf("%s: the tooltip names it over its accessible name", c.name)
			}
		}
	}
}

// A button with no text is named by its tooltip even when its PNG icon is
// no image, so it still has a name.
func TestButtonWithBadPNGNamedByTooltip(t *testing.T) {
	junk := []byte("no image")
	tt := NewTester(t, VBox(0).Add(
		Button("").SetIconPNG(junk).SetTooltip("Paint"),
		ToolStrip(ToolButton("").SetIconPNG(junk).SetTooltip("Erase")),
	), 0, 0)
	tt.Find(ByRole(ui.RoleButton).Label("Paint"))
	tt.Find(ByRole(ui.RoleButton).Label("Erase"))
}

// A PNG icon draws in its own colors, not the text's, at 1× and 2×.
func TestButtonPNGIconDrawsItsColors(t *testing.T) {
	data := twoColorPNG(t, 32)
	for _, w := range []Control{
		Button("").SetIconPNG(data).SetTooltip("Paint"),
		ToolStrip(ToolButton("").SetIconPNG(data).SetTooltip("Paint")),
	} {
		for _, scale := range []float32{1, 2} {
			tt := NewTester(t, VBox(0).Add(w), 0, 0)
			tt.SetScale(scale)
			b := tt.Find(ByRole(ui.RoleButton).Label("Paint")).Bounds()
			cx, cy := b.X+b.W/2, b.Y+b.H/2
			img := tt.Image()
			left := img.RGBAAt(int((cx-3)*scale), int(cy*scale))
			right := img.RGBAAt(int((cx+3)*scale), int(cy*scale))
			if !near(left, style.RGB(255, 0, 0)) || !near(right, style.RGB(0, 0, 255)) {
				t.Errorf("scale %v: left of the icon %v, right %v: want red and blue", scale, left, right)
			}
		}
	}
}
