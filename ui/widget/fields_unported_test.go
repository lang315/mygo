//go:build widget_unported

package widget

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Review Focus 3: a list in a wide row of a card fills the card's inside,
// not past its padding.
func TestWideListFillsTheCard(t *testing.T) {
	f := Fields().SettingsRows().Row("A", Switch()).Row("Members", ListBox(skinRowKey, skinRowName).SetItems(skinRows)).Wide()
	tt := NewTester(t, f, 400, 400)
	if b := wideList(tt); !approx(b.X, cardLeft) || !approx(b.X+b.W, cardRight) {
		t.Errorf("the list %v, want from %v to %v", b, cardLeft, cardRight)
	}
	lv := ListView(skinRowKey, Column[skinRow]{Title: "Name", Text: skinRowName}).SetRows(skinRows)
	g := Fields().SettingsRows().Row("A", Switch()).Row("People", lv).Wide()
	tg := NewTester(t, g, 400, 400)
	if b := nodeOf(t, tg.Tester, ui.RoleTable, "People").Bounds; !approx(b.X, cardLeft) || !approx(b.X+b.W, cardRight) {
		t.Errorf("the list view %v, want from %v to %v", b, cardLeft, cardRight)
	}
}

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
