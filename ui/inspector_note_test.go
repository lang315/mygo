//go:build !mygo_noinspector

package ui

import (
	"slices"
	"testing"
)

// noted makes a Column noted "*app.Form" holding a Button noted
// "*app.SaverWidget", whose fields say whether it is hovered; shown hides
// the column.
func noted(shown *Signal[bool]) func() {
	return func() {
		c := Current()
		Show(shown.Get, func() {
			Column().InspectNote("*app.Form", nil).Children(func() {
				b := Button("Save")
				if c.Inspecting() {
					b.InspectNote("*app.SaverWidget", func(s InspectorState) []InspectorField {
						hovered := "no"
						if s.Hovered {
							hovered = "yes"
						}
						return []InspectorField{{Name: "Control"}, {Name: "hovered", Value: hovered}, {Name: "old", Value: "1", Struck: true}}
					})
				}
			})
		})
	}
}

func TestInspectorShowsANote(t *testing.T) {
	tt := NewTester(noted(NewSignal(true)), 1000, 600)
	if err := tt.Inspect("Save"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Widget"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"*app.SaverWidget", "from Text, 1 up", "Control", "hovered: no", "old: 1"} {
		if !tt.HasExactText(s) {
			t.Errorf("the Widget tab lacks %q: %q", s, tt.Texts())
		}
	}
	if err := tt.Click("Force hover"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("hovered: yes") || !tt.Checked("Force hover") {
		t.Errorf("forced hover does not reach the note: %q", tt.Texts())
	}
	if err := tt.Inspect("nothing"); err == nil {
		t.Error("inspecting no element gives no error")
	}
}

func TestInspectorWidgetsListTheNoted(t *testing.T) {
	tt := NewTester(noted(NewSignal(true)), 1000, 600)
	if err := tt.Inspect("Save"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Widgets"); err != nil {
		t.Fatal(err)
	}
	texts := tt.Texts()
	form, save := slices.Index(texts, "Form"), slices.Index(texts, "Saver")
	if form < 0 || save < form || tt.HasExactText("<Root>") {
		t.Errorf("the Widgets tab does not list the form, then the button, alone: %q", texts)
	}
	if err := tt.Click("Elements"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasExactText("<Root>") {
		t.Errorf("the Elements tab does not list the elements again: %q", tt.Texts())
	}
}

func TestANoteGoesWithItsElement(t *testing.T) {
	shown := NewSignal(true)
	tt := NewTester(noted(shown), 1000, 600)
	if n := len(*tt.e.notes()); n != 2 {
		t.Fatalf("%d notes, want 2", n)
	}
	handle(func() { shown.Set(false) })
	tt.Frame()
	if n := len(*tt.e.notes()); n != 0 {
		t.Errorf("%d notes left once their elements went", n)
	}
}
