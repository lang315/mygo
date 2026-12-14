//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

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
