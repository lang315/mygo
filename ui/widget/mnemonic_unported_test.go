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

func TestCheckBoxAndRadioMnemonics(t *testing.T) {
	withMac(t, false)
	changed := make(chan struct{}, 4)
	cb := CheckBox("&Remember").OnChange(func() { changed <- struct{}{} })
	r1, r2 := RadioButton("&One"), RadioButton("T&wo")
	f := NewForm("m", 400, 300)
	f.SetContent(VBox(4).Add(cb, r1, r2))
	tt := TestForm(t, f)
	tt.Settle()
	if !tt.Has(ByLabel("Remember")) || !tt.Has(ByLabel("Two")) {
		t.Fatalf("labels %q", tt.Texts())
	}
	tt.Key(ui.Alt, ui.KeyR)
	tt.Settle()
	received(t, changed)
	if !cb.Checked() {
		t.Error("Alt+R did not check the box")
	}
	tt.Key(ui.Alt, ui.KeyW)
	tt.Settle()
	<-posted()
	tt.Settle()
	if !r2.Checked() || r1.Checked() {
		t.Errorf("Alt+W: radio one %v two %v", r1.Checked(), r2.Checked())
	}
}

func TestLabelMnemonicFocusesTheNextControlThatTakesTheFocus(t *testing.T) {
	withMac(t, false)
	f := NewForm("m", 400, 200)
	f.SetContent(VBox(4).Add(Label("&Name").SetUseMnemonic(true), Label("a plain label"), TextBox(), TextBox()))
	tt := TestForm(t, f)
	tt.Settle()
	if !tt.Has(ByLabel("Name")) || tt.Has(ByLabel("&Name")) {
		t.Fatalf("labels %q", tt.Texts())
	}
	tt.Key(ui.Alt, ui.KeyN)
	tt.Settle()
	<-posted()
	tt.Settle()
	if !tt.Find(ByRole(ui.RoleTextField).Nth(0)).Focused() || tt.Find(ByRole(ui.RoleTextField).Nth(1)).Focused() {
		t.Error("Alt+N did not focus the text box after the label")
	}
}

func TestLabelMnemonicSkipsADisabledControl(t *testing.T) {
	withMac(t, false)
	f := NewForm("m", 400, 200)
	off := TextBox()
	off.SetDisabled(true)
	f.SetContent(VBox(4).Add(Label("&Name").SetUseMnemonic(true), off, TextBox()))
	tt := TestForm(t, f)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyN)
	tt.Settle()
	<-posted()
	tt.Settle()
	if !tt.Find(ByRole(ui.RoleTextField).Nth(1)).Focused() {
		t.Error("Alt+N did not skip the disabled box")
	}
}

// A label shows its data: ampersands stay unless the label asks for mnemonics.
func TestLabelShowsItsAmpersandsUnlessItUsesMnemonics(t *testing.T) {
	withMac(t, false)
	f := NewForm("m", 400, 200)
	f.SetContent(VBox(4).Add(Label("a=1&b=2"), Label("Tom & Jerry").SetUseMnemonic(true), TextBox()))
	tt := TestForm(t, f)
	tt.Settle()
	for _, s := range []string{"a=1&b=2", "Tom & Jerry"} {
		if !tt.Has(ByLabel(s)) {
			t.Errorf("no %q among %q", s, tt.Texts())
		}
	}
	tt.Key(ui.Alt, ui.KeyB)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyJ)
	tt.Settle()
	if tt.Find(ByRole(ui.RoleTextField)).Focused() {
		t.Error("a label answered a mnemonic it was not meant to have")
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

// Check boxes as targets: a focused text box would take Alt+letter itself on macOS.
func TestSameLabelMnemonicTwiceCyclesTheirControls(t *testing.T) {
	withMac(t, false)
	f := NewForm("m", 400, 200)
	f.SetContent(VBox(4).Add(
		Label("&Name").SetUseMnemonic(true), CheckBox("c"),
		Label("&Number").SetUseMnemonic(true), CheckBox("c")))
	tt := TestForm(t, f)
	tt.Settle()
	altN(tt)
	if !tt.Find(ByRole(ui.RoleCheckBox).Nth(0)).Focused() {
		t.Error("first Alt+N did not focus the first target")
	}
	altN(tt)
	if !tt.Find(ByRole(ui.RoleCheckBox).Nth(1)).Focused() {
		t.Error("second Alt+N did not move to the second target")
	}
	altN(tt)
	if !tt.Find(ByRole(ui.RoleCheckBox).Nth(0)).Focused() {
		t.Error("third Alt+N did not come round")
	}
}

func TestLabelAndButtonSharingAMnemonicCycleTargets(t *testing.T) {
	withMac(t, false)
	f := NewForm("m", 400, 200)
	f.SetContent(VBox(4).Add(
		Label("&Name").SetUseMnemonic(true), CheckBox("c"), Button("&New").OnClick(func() {})))
	tt := TestForm(t, f)
	tt.Settle()
	altN(tt)
	if !tt.Find(ByRole(ui.RoleCheckBox).Nth(0)).Focused() {
		t.Error("first Alt+N did not focus the label's target")
	}
	altN(tt)
	if !tt.Find(ByLabel("New")).Focused() {
		t.Error("second Alt+N did not focus the button")
	}
}
