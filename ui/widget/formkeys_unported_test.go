//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEscapeClosesAnOpenComboBeforeTheCancelButton(t *testing.T) {
	cancels := 0
	cancel := Button("Cancel").OnClick(func() { cancels++ })
	combo := ComboBox(Option{"a", "Apple"}, Option{"b", "Banana"}).SetValue("a")
	f := keysForm(VBox(4).Add(combo, cancel)).SetCancelButton(cancel)
	tt := TestForm(t, f)
	tt.Find(ByLabel("Apple")).Click() // opens the popup
	if !tt.Has(ByLabel("Banana")) {
		t.Fatal("popup not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Settle()
	if cancels != 0 || tt.Has(ByLabel("Banana")) {
		t.Fatalf("cancel clicked %d times; popup still open %v", cancels, tt.Has(ByLabel("Banana")))
	}
}

func TestEnterInANumberOrAnEditableComboClicksTheAcceptButton(t *testing.T) {
	for name, c := range map[string]struct {
		field Control
		role  ui.AccessRole
	}{
		"NumericUpDown":     {NumericUpDown(0, 10, 1), ui.RoleTextField},
		"editable ComboBox": {ComboBox(Option{"a", "Apple"}).Editable(), ui.RoleComboBox},
	} {
		field := c.field
		ok := 0
		okBtn := Button("OK").OnClick(func() { ok++ })
		f := keysForm(VBox(4).Add(field, okBtn)).SetAcceptButton(okBtn)
		tt := TestForm(t, f)
		tt.Find(ByRole(c.role)).Focus().Key(0, ui.KeyEnter)
		if ok != 1 {
			t.Errorf("%s: OK clicked %d times by Enter", name, ok)
		}
	}
}

// A closed ComboBox takes Enter to open its list.
func TestEnterOnAClosedComboBoxOpensItAndDoesNotAccept(t *testing.T) {
	ok := 0
	okBtn := Button("OK").OnClick(func() { ok++ })
	combo := ComboBox(Option{"a", "Apple"}, Option{"b", "Banana"}).SetValue("a")
	f := keysForm(VBox(4).Add(combo, okBtn)).SetAcceptButton(okBtn)
	tt := TestForm(t, f)
	tt.Find(ByLabel("Apple")).Focus().Key(0, ui.KeyEnter)
	if ok != 0 || !tt.Has(ByLabel("Banana")) {
		t.Fatalf("OK clicked %d times; list open %v", ok, tt.Has(ByLabel("Banana")))
	}
}
