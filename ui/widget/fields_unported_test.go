//go:build widget_unported

package widget

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The label of a row names its control for assistive technology.
func TestFieldsNameTheirUnportedControls(t *testing.T) {
	for _, stacked := range []bool{false, true} {
		for _, c := range []struct {
			name string
			w    Control
			role ui.AccessRole
		}{
			{"MaskedTextBox", MaskedTextBox("00-00"), ui.RoleTextField},
			{"TrackBar", TrackBar(0, 10), ui.RoleSlider},
			{"DateTimePicker", DateTimePicker().SetValue(time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)), ui.RolePopUpButton},
		} {
			name := c.name
			if stacked {
				name += "/stacked"
			}
			t.Run(name, func(t *testing.T) {
				f := Fields().Row("Subject", c.w)
				if stacked {
					f.Stacked()
				}
				tt := tester(t, f)
				found := false
				for _, n := range tt.AccessAll() {
					if n.Role == c.role && n.Name == "Subject" {
						found = true
					}
				}
				if !found {
					t.Fatalf("no %d node named Subject among %q", c.role, fieldNodes(tt))
				}
			})
		}
	}
}
