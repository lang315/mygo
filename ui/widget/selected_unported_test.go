//go:build widget_unported

package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// CheckBox, RadioButton, Toggle and a toggle ToolButton show Selected while
// checked or on, and not before or after.
func TestSelectedVariantControls(t *testing.T) {
	type ctl struct {
		name string
		w    Control
		set  func(bool)
	}
	cb := CheckBox("check").Apply(selectedStyle())
	rb := RadioButton("radio").Apply(selectedStyle())
	tg := Toggle("toggle").Apply(selectedStyle())
	tb := ToolButton("tool").SetToggle(true).Apply(selectedStyle())
	for _, c := range []ctl{
		{"CheckBox", cb, func(v bool) { cb.SetChecked(v) }},
		{"RadioButton", rb, func(v bool) { rb.SetChecked(v) }},
		{"Toggle", tg, func(v bool) { tg.SetActive(v) }},
		{"ToolButton", tb, func(v bool) { tb.SetChecked(v) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt := tester(t, c.w)
			if paints(tt, selGreen) {
				t.Errorf("unchecked paints the Selected green")
			}
			c.set(true)
			tt.Frame()
			if !paints(tt, selGreen) {
				t.Errorf("checked paints %d green pixels, want the Selected background", pixelsOf(tt, selGreen))
			}
			c.set(false)
			tt.Frame()
			if paints(tt, selGreen) {
				t.Errorf("unchecked again paints the Selected green")
			}
		})
	}
}

// A checked tool button made a plain one again is no longer selected.
func TestSelectedLeavesAToolButtonNoLongerAToggle(t *testing.T) {
	tb := ToolButton("tool").SetToggle(true).SetChecked(true).Apply(selectedStyle())
	tt := tester(t, tb)
	if !paints(tt, selGreen) {
		t.Fatalf("a checked toggle paints %d green pixels, want the Selected background", pixelsOf(tt, selGreen))
	}
	tb.SetToggle(false)
	tt.Frame()
	if n := pixelsOf(tt, selGreen); n > 0 {
		t.Errorf("no longer a toggle, it paints %d pixels of the Selected green", n)
	}
}

// The inspector names the Selected variant, in the state and in the layer a
// value came from.
func TestInspectorNamesSelected(t *testing.T) {
	layers := []styleLayer{{"Own methods", NewStyle().Selected(NewStyle().Background(Fixed(selGreen)))}}
	fs := inEffect(ui.LightTheme(), layers, frameState{selected: true})
	if len(fs) < 2 || fs[0].Name != "In effect (selected)" || fs[1].Value != "#00ff00   selected: Own methods" {
		t.Fatalf("fields %+v", fs)
	}
}

// The inspector shows a checked control's state as selected.
func TestInspectorSeesSelected(t *testing.T) {
	cb := CheckBox("seen").SetChecked(true).Apply(selectedStyle())
	tt := NewTester(t, cb, 600, 400)
	if err := tt.Inspect("seen"); err != nil {
		t.Fatal(err)
	}
	tt.Click("Widget")
	if !slices.Contains(tt.Texts(), "In effect (selected)") {
		t.Fatalf("the inspector shows %q, no \"In effect (selected)\"", tt.Texts())
	}
}

// The inspector names the roles a skin decides.
func TestInspectorNamesSkinRoles(t *testing.T) {
	for c, want := range map[Color]string{
		RoleChrome: "role chrome", RoleBorderStrong: "role border-strong", RoleControlBorder: "role control-border",
		RoleButtonBorder: "role button-border", RoleRowHover: "role row-hover", RoleRowSelected: "role row-selected",
		RoleInfo: "role info", RoleStatus: "role status", RoleStatusText: "role status-text", RoleStatusBorder: "role status-border",
	} {
		if got := c.inspectText(); got != want {
			t.Errorf("%+v reads %q, want %q", c, got, want)
		}
	}
}
