package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A text input asks for 200 of text where its container does not give it a
// width, as before ui 1.0, whose inputs ask for none; it still fills a column,
// and gives way where there is less.
func TestTextInputsDefaultWidth(t *testing.T) {
	settings := func(w Control) Control { return Fields().SettingsRows().Row("Name", w) }
	inBox := func(w Control) Control { return HBox(0).Add(w) }
	column := func(w Control) Control { return VBox(0).Add(w) }
	for _, c := range []struct {
		name string
		w    Control
		in   func(Control) Control
		role ui.AccessRole
		room int
		want float32
	}{
		{"TextBox in an HBox", TextBox(), inBox, ui.RoleTextField, 600, 222},
		{"TextBox in SettingsRows", TextBox(), settings, ui.RoleTextField, 600, 222},
		{"TextBox with suggestions", TextBox().SetSuggestions("a"), inBox, ui.RoleComboBox, 600, 222},
		{"TextBox in a column", TextBox(), column, ui.RoleTextField, 600, 600},
		{"TextBox in a narrow HBox", TextBox(), inBox, ui.RoleTextField, 120, 120},
		{"TextBox with a style", TextBox().Apply(NewStyle().Width(20)), inBox, ui.RoleTextField, 600, 22},
		{"MultilineTextBox in SettingsRows", MultilineTextBox(), settings, ui.RoleTextField, 600, 222},
		{"MultilineTextBox in a narrow HBox", MultilineTextBox(), inBox, ui.RoleTextField, 120, 120},
		{"editable ComboBox", ComboBox(Option{"a", "A"}).Editable(), inBox, ui.RoleComboBox, 600, 224},
		{"TokenEdit", TokenEdit(), inBox, ui.RoleTextField, 600, 200},
	} {
		tt := NewTester(t, c.in(c.w), c.room, 200)
		if b := tt.Find(ByRole(c.role)).Bounds(); !approx(b.W, c.want) {
			t.Errorf("%s: %v wide in %d, want %v", c.name, b.W, c.room, c.want)
		}
	}
}
