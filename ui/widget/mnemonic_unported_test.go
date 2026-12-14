//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFieldsLabelMnemonicFocusesItsControl(t *testing.T) {
	withMac(t, false)
	// A fresh form for each key: a focused text box takes Alt+letter itself on
	// the macOS this may run on, where mnemonics are off anyway.
	for _, c := range []struct {
		key  ui.Key
		want int
	}{{ui.KeyN, 0}, {ui.KeyM, 1}} {
		f := NewForm("m", 400, 200)
		f.SetContent(Fields().Row("&Name", TextBox()).Row("E&mail", TextBox()))
		tt := TestForm(t, f)
		tt.Settle()
		tt.Key(ui.Alt, c.key)
		tt.Settle()
		if !tt.Find(ByRole(ui.RoleTextField).Nth(c.want)).Focused() {
			t.Errorf("Alt+key %v did not focus text box %d", c.key, c.want)
		}
	}
}

func TestStackedFieldsLabelMnemonicFocusesItsControl(t *testing.T) {
	withMac(t, false)
	f := NewForm("m", 400, 200)
	f.SetContent(Fields().Stacked().Row("&Name", TextBox()).Row("E&mail", TextBox()))
	tt := TestForm(t, f)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyM)
	tt.Settle()
	if !tt.Find(ByRole(ui.RoleTextField).Nth(1)).Focused() {
		t.Error("Alt+M did not focus the Email box")
	}
}

func TestFieldsMnemonicIsOffOnMac(t *testing.T) {
	withMac(t, true)
	f := NewForm("m", 400, 200)
	f.SetContent(Fields().Row("&Name", TextBox()).Row("E&mail", TextBox()))
	tt := TestForm(t, f)
	tt.Settle()
	if !tt.Has(ByLabel("Name")) {
		t.Fatalf("labels %q", tt.Texts())
	}
	tt.Key(ui.Alt, ui.KeyM)
	tt.Settle()
	if tt.Find(ByRole(ui.RoleTextField).Nth(1)).Focused() {
		t.Error("Alt+M focused a control on macOS")
	}
}

// A literal ampersand in a Fields label is not read as a mnemonic twice.
func TestFieldsLabelWithALiteralAmpersandShowsIt(t *testing.T) {
	withMac(t, false)
	f := NewForm("m", 400, 200)
	f.SetContent(Fields().Row("R&&D", TextBox()))
	tt := TestForm(t, f)
	tt.Settle()
	if !tt.Has(ByLabel("R&D")) {
		t.Errorf("labels %q", tt.Texts())
	}
}

func TestLabelMnemonicFocusesTheFieldInsideAControl(t *testing.T) {
	withMac(t, false)
	for name, c := range map[string]Control{
		"NumericUpDown":  NumericUpDown(0, 10, 1),
		"DateTimePicker": DateTimePicker(),
		"ComboBox":       ComboBox(),
	} {
		f := NewForm("m", 400, 200)
		f.SetContent(VBox(4).Add(Label("&Name").SetUseMnemonic(true), c, TextBox()))
		tt := TestForm(t, f)
		tt.Settle()
		altN(tt)
		if fields := tt.FindAll(ByRole(ui.RoleTextField)); fields[len(fields)-1].Focused() {
			t.Errorf("%s: Alt+N skipped the control", name)
		}
	}
}
