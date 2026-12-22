package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Under a skin each control and each button or box that is a part of one is as
// high as the skin's ControlHeight, and a check box, a radio button and a
// switch are of its sizes, as on the fork.
func TestControlsTakeTheSkinsSizes(t *testing.T) {
	t.Cleanup(calmOff)
	useCalm(t, true)
	ab := []Option{{"a", "a"}, {"b", "b"}}
	for _, k := range []struct {
		name string
		w    Control
		role ui.AccessRole
		h    float32
	}{
		{"TextBox", TextBox(), ui.RoleTextField, 36},
		{"Toggle", Toggle("T"), ui.RoleToggleButton, 36},
		{"MenuButton", MenuButton("M"), ui.RoleMenuButton, 36},
		{"TagSelect", TagSelect(ab...), ui.RoleToggleButton, 36},
		{"SideButtons' box", NumericUpDown(0, 9, 1).SideButtons(), ui.RoleTextField, 36},
		{"SideButtons' buttons", NumericUpDown(0, 9, 1).SideButtons(), ui.RoleButton, 36},
		{"Switch", Switch(), ui.RoleSwitch, 22},
	} {
		tt := NewTester(t, VBox(0).Add(k.w), 400, 300)
		for _, n := range tt.FindAll(ByRole(k.role)) {
			if h := n.Bounds().H; !about(h, k.h) {
				t.Errorf("%s is %v high, want %v", k.name, h, k.h)
			}
		}
		if len(tt.FindAll(ByRole(k.role))) == 0 {
			t.Errorf("%s: no %s", k.name, roleName(k.role))
		}
	}
	for name, w := range map[string]Control{"NumericUpDown": NumericUpDown(0, 9, 1), "TokenEdit": TokenEdit()} {
		tt := NewTester(t, VBox(0).Add(VBox(0).Add(w).SetAccessibleName("box")), 400, 300)
		if h := tt.Find(ByLabel("box")).Bounds().H; !about(h, 36) {
			t.Errorf("%s is %v high, want 36", name, h)
		}
	}
	// The height a program gives wins over the skin's, and over ui's least.
	for _, w := range []Control{TextBox().SetSize(90, 20), NumericUpDown(0, 9, 1).SetSize(90, 20)} {
		tt := NewTester(t, VBox(0).Add(VBox(0).Add(w).SetAccessibleName("box")), 400, 300)
		if h := tt.Find(ByLabel("box")).Bounds().H; !about(h, 20) {
			t.Errorf("SetSize(90, 20): %v high", h)
		}
	}
}

// The box of a check box and a radio button is the skin's CheckSize: the
// control, without a label whose text the skin sizes too (and each system's
// fonts measure apart), is that much narrower than with ui's 16.
func TestCheckBoxTakesTheSkinsCheckSize(t *testing.T) {
	at := func(w Control) float32 {
		r, _ := tester(t, HBox(0).Add(w)).Find("mark")
		return r.W
	}
	for name, w := range map[string]func() Control{
		"CheckBox":    func() Control { return CheckBox("").SetAccessibleName("mark") },
		"RadioButton": func() Control { return RadioButton("").SetAccessibleName("mark") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(calmOff)
			bare := at(w())
			useCalm(t, true)
			if got := bare - at(w()); !about(got, 1) {
				t.Errorf("Calm's %s is %v narrower than without a skin, want 16 - 15", name, got)
			}
		})
	}
}

func about(a, b float32) bool { return a > b-0.01 && a < b+0.01 }

// A number box is one named element with its two arrows, no group around it, a
// link in a row of Fields keeps its text as its name, and SetAccessibleName
// names what takes the focus or tells the value.
func TestNamesOfOneElement(t *testing.T) {
	for _, k := range []struct {
		name, label string
		w           Control
		role        ui.AccessRole
	}{
		{"NumericUpDown", "N", NumericUpDown(0, 9, 1).SetAccessibleName("N"), ui.RoleTextField},
		{"NumericUpDown in a row", "Row", Fields().Row("Row", NumericUpDown(0, 9, 1)), ui.RoleTextField},
		{"NumericUpDown with its name in a row", "N", Fields().Row("Row", NumericUpDown(0, 9, 1).SetAccessibleName("N")), ui.RoleTextField},
		{"LinkLabel in a row", "here", Fields().Row("Row", LinkLabel("here", "https://example.com")), ui.RoleLink},
		{"TokenEdit", "N", TokenEdit().SetAccessibleName("N"), ui.RoleTextField},
		{"ProgressBar", "N", ProgressBar().SetAccessibleName("N"), ui.RoleProgress},
	} {
		tt := NewTester(t, VBox(0).Add(k.w), 400, 300)
		if n := tt.FindAll(ByRole(k.role).Label(k.label)); len(n) != 1 {
			t.Errorf("%s: %d elements %s %q, want 1", k.name, len(n), roleName(k.role), k.label)
		}
		if n := tt.FindAll(ByRole(ui.RoleGroup)); len(n) != 0 {
			t.Errorf("%s: a group %q", k.name, n[0].Label())
		}
	}
}
