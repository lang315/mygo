//go:build widget_unported

package widget

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/ui"
)

// Review Focus 4: a built form with actions allocates nothing in a frame, in
// each layout. A link allocates once a frame wherever it is (ui.Link's own,
// before P2h): in a form, the same as in a box.
func TestActionAllocatesNothingInAFrame(t *testing.T) {
	// Widget ids past 255, as in an app: Go boxes a smaller integer with no
	// allocation, a larger one with one.
	for range 300 {
		Label("")
	}
	button := func() Control { return Button("+") }
	for name, lay := range map[string]func(*FieldsWidget) *FieldsWidget{
		"grid":     func(f *FieldsWidget) *FieldsWidget { return f },
		"stacked":  func(f *FieldsWidget) *FieldsWidget { return f.Stacked() },
		"settings": func(f *FieldsWidget) *FieldsWidget { return f.SettingsRows() },
	} {
		for _, act := range []func() Control{nil, button} {
			frame := builtFrame(actionForm(lay, act))
			if n := allocrun.Least(30, frame); n != 0 {
				t.Errorf("%s, action %v: %v allocations in a frame, want 0", name, act != nil, n)
			}
			if n := allocrun.Least(20, frame); n >= 1 {
				t.Errorf("%s, action %v: AllocsPerRun %v, want 0", name, act != nil, n)
			}
		}
	}
	links := VBox(0)
	for range 20 {
		links.Add(LinkLabel("Help", "https://example.com"))
	}
	inBox := allocrun.Least(30, builtFrame(links))
	inForm := allocrun.Least(30, builtFrame(actionForm(fieldsKinds["grid"], func() Control { return LinkLabel("Help", "https://example.com") })))
	t.Logf("20 links: %v allocations a frame in a box, %v in a form", inBox, inForm)
	if inForm != inBox {
		t.Errorf("20 links: %v allocations a frame in a form, %v in a box", inForm, inBox)
	}
}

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
