//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// SetAccessibleName names the control itself, not a box around it, plain
// and in a Fields row, whose label it wins over; a group of controls, and a
// container, is named as a group. An icon-only button's name wins over its
// tooltip.
func TestSetAccessibleNameOnEveryControlUnported(t *testing.T) {
	key := func(r *namedRow) int { return r.id }
	text := func(r *namedRow) string { return "x" }
	ab := []Option{{"a", "A"}, {"b", "B"}}
	for _, c := range []struct {
		name string
		role ui.AccessRole
		make func() Control
	}{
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
