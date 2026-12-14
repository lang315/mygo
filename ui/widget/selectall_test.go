//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// In the dark appearance, whose Field differs from the window's, a
// DomainUpDown is filled with the Field and a button with the Surface (the
// inputs of ui are checked in package ui).
func TestInputsAreFilledWithFieldAndButtonsWithSurface(t *testing.T) {
	th := ui.DarkTheme()
	for _, c := range []struct {
		name  string
		w     Control
		label string
		want  ui.Color
	}{
		{"DomainUpDown", DomainUpDown("Mon", "Tue").SetSelectedItem("Tue"), "Tue", th.Field},
		{"Button", Button("Press"), "Press", th.Surface},
	} {
		tt := tester(t, c.w)
		tt.SetDark(true)
		tt.Frame()
		if got := pixelLeft(t, tt, c.label); !near(got, c.want) {
			t.Errorf("%s is filled %v, want %v", c.name, got, c.want)
		}
	}
}
