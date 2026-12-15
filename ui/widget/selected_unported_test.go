//go:build widget_unported

package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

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
