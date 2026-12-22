package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParseMnemonic(t *testing.T) {
	for _, c := range []struct {
		in, display string
		key         rune
		at          int
	}{
		{"&Save", "Save", 's', 0},
		{"Sa&ve", "Save", 'v', 2},
		{"Fish && &Chips", "Fish & Chips", 'c', 7},
		{"Plain", "Plain", 0, -1},
		{"A &&B", "A &B", 0, -1},
		{"Trailing &", "Trailing &", 0, -1},
		{"Tom & Jerry", "Tom & Jerry", 0, -1},
		{"Tom & &Jerry", "Tom & Jerry", 'j', 6},
		{"&Đức", "Đức", 'd', 0},
		{"&Ẩn", "Ẩn", 'a', 0},
		{"&Ước", "Ước", 'u', 0},
		{"&@x", "@x", 0, -1},
		{"&1st", "1st", '1', 0},
	} {
		display, key, at := parseMnemonic(c.in)
		if display != c.display || key != c.key || at != c.at {
			t.Errorf("%q: %q %q %d, want %q %q %d", c.in, display, string(key), at, c.display, string(c.key), c.at)
		}
	}
}

// altN presses Alt+N and lets the focus request through.
func altN(tt *Tester) {
	tt.Key(ui.Alt, ui.KeyN)
	tt.Settle()
	<-posted()
	tt.Settle()
}

func TestAmpersandBeforeAnyWhitespaceIsLiteral(t *testing.T) {
	for _, s := range []string{"A&\u00a0B", "A&\tB", "A&\nB"} {
		if d, k, at := parseMnemonic(s); k != 0 || at != -1 || d != s {
			t.Errorf("parseMnemonic(%q) = %q %q %d", s, d, k, at)
		}
	}
}

func withMac(t *testing.T, on bool) {
	old := macMenus
	macMenus = on
	t.Cleanup(func() { macMenus = old })
}

func TestDoubleAmpersandIsALiteralOne(t *testing.T) {
	withMac(t, false)
	tt := NewTester(t, Button("Fish && Chips"), 300, 100)
	if !tt.Has(ByLabel("Fish & Chips")) {
		t.Errorf("labels %q", tt.Texts())
	}
}

// Without a form building it (widget.View, NewTester) nothing answers, and
// nothing is underlined.
func TestMnemonicsAreDeadAndNotUnderlinedWithoutAForm(t *testing.T) {
	withMac(t, false)
	n := 0
	tt := NewTester(t, Button("&Save").OnClick(func() { n++ }), 300, 100)
	tt.Frame()
	if !tt.Has(ByLabel("Save")) {
		t.Fatalf("labels %q", tt.Texts())
	}
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	if n != 0 {
		t.Errorf("clicked %d times", n)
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
