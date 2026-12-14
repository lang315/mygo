//go:build widget_unported

package skin

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// A theme of the app's with fields of its own for the roles: 1.0's theme has
// no such fields.
func TestSkinRolesThemeFields(t *testing.T) {
	tt := showSkin(t, roleLabels(), 300, 400, roleColorSentinel(), false, 1)
	Use(nil)
	th := ui.LightTheme()
	th.ControlBorder = style.Color{}
	th.ButtonBorder, th.RowHover, th.RowSelected = style.Hex("#c10011"), style.Hex("#c20012"), style.Hex("#c30013")
	ui.SetDefaultThemes(th, nil)
	t.Cleanup(func() { ui.SetDefaultThemes(nil, nil) })
	tt.Frame()
	want := map[string]style.Color{
		"chrome": style.Hex("#f4f4f5"), "border-strong": style.Hex("#d9d9de"),
		"control-border": style.Hex("#d9d9de"), // no ControlBorder: Border
		"button-border":  style.Hex("#c10011"), "row-hover": style.Hex("#c20012"), "row-selected": style.Hex("#c30013"),
		"info": style.Hex("#2563eb"),
	}
	for _, r := range skinRoles {
		if got := backgroundOf(t, tt, r.name); got != want[r.name] {
			t.Errorf("%s paints %v, want %v", r.name, got, want[r.name])
		}
	}
	// ButtonBorder unset, ControlBorder unset: Border.
	th.ButtonBorder = style.Color{}
	ui.SetDefaultThemes(th, nil)
	tt.Frame()
	if got := backgroundOf(t, tt, "button-border"); got != style.Hex("#d9d9de") {
		t.Errorf("button-border with neither border set paints %v, want Border #d9d9de", got)
	}
}
