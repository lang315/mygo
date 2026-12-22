package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A row's description describes what its label names: a group of several
// controls as one, not the first of them, and a single control itself.
func TestDescribeDescribesTheRowsGroup(t *testing.T) {
	o := []Option{{"x", "One"}, {"y", "Two"}}
	for _, c := range []struct {
		name string
		w    func() Control
		role ui.AccessRole
		own  string // the name of the described control, without the row's
	}{
		{"CheckBoxGroup", func() Control { return CheckBoxGroup(false, o...) }, ui.RoleGroup, ""},
		{"TagSelect", func() Control { return TagSelect(o...) }, ui.RoleGroup, ""},
		{"RangeSpin", func() Control { return RangeSpin(0, 5, 0, 5, 1, "to", "px") }, ui.RoleGroup, ""},
		{"two boxes", func() Control { return HBox(4).Add(TextBox(), TextBox()) }, ui.RoleGroup, ""},
		{"RadioGroup", func() Control { return RadioGroup(false, o...) }, ui.RoleRadioGroup, ""},
		{"NumericUpDown", func() Control { return NumericUpDown(0, 5, 1) }, ui.RoleTextField, ""},
		{"CheckBox", func() Control { return CheckBox("Own") }, ui.RoleCheckBox, "Own"},
		{"ComboBox", func() Control { return ComboBox(o...) }, ui.RolePopUpButton, ""},
	} {
		for _, label := range []string{"Size", ""} {
			f := Fields().Row(label, c.w()).Describe("about it")
			tt := NewTester(t, f, 500, 200)
			want := label
			if c.own != "" {
				want = c.own
			}
			described := func() (n int) {
				for _, a := range tt.AccessAll() {
					if a.Description == "" {
						continue
					}
					n++
					if a.Description != "about it" || a.Role != c.role || a.Name != want {
						t.Errorf("%s, label %q: %v %q is described %q, want %v %q", c.name, label, a.Role, a.Name, a.Description, c.role, want)
					}
				}
				return n
			}
			if n := described(); n != 1 {
				t.Errorf("%s, label %q: %d elements are described, want 1", c.name, label, n)
			}
			f.Describe("")
			tt.Settle()
			if n := described(); n != 0 {
				t.Errorf("%s, label %q: %d elements are described once the description goes", c.name, label, n)
			}
		}
	}
}
