package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestButtonMnemonicShowsTheLabelWithoutTheAmpersandAndAltKeyClicks(t *testing.T) {
	withMac(t, false)
	clicks := make(chan struct{}, 4)
	b := Button("&Save").OnClick(func() { clicks <- struct{}{} })
	f := NewForm("m", 400, 200)
	f.SetContent(VBox(4).Add(b, Button("Other")))
	tt := TestForm(t, f)
	tt.Settle()
	if !tt.Has(ByLabel("Save")) || tt.Has(ByLabel("&Save")) {
		t.Fatalf("labels %q", tt.Texts())
	}
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	received(t, clicks)
	b.SetDisabled(true)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	select {
	case <-clicks:
		t.Error("a disabled button was clicked by its mnemonic")
	default:
	}
}

// On macOS the native menu bar owns Alt+key: the label loses the ampersand and
// nothing else happens.
func TestMnemonicsAreOffOnMac(t *testing.T) {
	withMac(t, true)
	clicks := make(chan struct{}, 4)
	f := NewForm("m", 400, 200)
	f.SetContent(VBox(4).Add(Button("&Save").OnClick(func() { clicks <- struct{}{} })))
	tt := TestForm(t, f)
	tt.Settle()
	if !tt.Has(ByLabel("Save")) {
		t.Fatalf("labels %q", tt.Texts())
	}
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	select {
	case <-clicks:
		t.Error("Alt+S clicked on macOS")
	default:
	}
}

func TestAccentedMnemonicsAnswerToTheirBaseLetter(t *testing.T) {
	withMac(t, false)
	var d, a, u int
	f := NewForm("m", 400, 300)
	f.SetContent(VBox(4).Add(Button("&Đóng").OnClick(func() { d++ }), Button("&Ẩn").OnClick(func() { a++ }), Button("&Ước").OnClick(func() { u++ })))
	tt := TestForm(t, f)
	tt.Settle()
	for _, k := range []ui.Key{ui.KeyD, ui.KeyA, ui.KeyU} {
		tt.Key(ui.Alt, k)
		tt.Settle()
	}
	<-posted()
	if d != 1 || a != 1 || u != 1 {
		t.Errorf("Đóng %d Ẩn %d Ước %d, want 1 each", d, a, u)
	}
}

func TestMnemonicOfAButtonInADisabledContainerDoesNothing(t *testing.T) {
	withMac(t, false)
	n := 0
	f := NewForm("m", 400, 200)
	panel := VBox(4).Add(Button("&Save").OnClick(func() { n++ }))
	f.SetContent(VBox(4).Add(panel))
	tt := TestForm(t, f)
	panel.SetDisabled(true)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	<-posted()
	if n != 0 {
		t.Errorf("a button in a disabled panel was clicked %d times", n)
	}
}

func TestFormShortcutBeatsAMnemonic(t *testing.T) {
	withMac(t, false)
	btn, sc := 0, 0
	f := NewForm("m", 400, 200)
	f.SetContent(Button("&Save").OnClick(func() { btn++ }))
	f.Shortcut(ui.Alt, ui.KeyS, func() { sc++ })
	tt := TestForm(t, f)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	<-posted()
	if sc != 1 || btn != 0 {
		t.Errorf("shortcut %d button %d, want the shortcut alone", sc, btn)
	}
}

func TestSameMnemonicTwiceMovesTheFocusAndClicksNothing(t *testing.T) {
	withMac(t, false)
	a, b := 0, 0
	f := NewForm("m", 400, 200)
	f.SetContent(VBox(4).Add(Button("&Save").OnClick(func() { a++ }), Button("&Search").OnClick(func() { b++ })))
	tt := TestForm(t, f)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	<-posted()
	tt.Settle()
	if !tt.Find(ByLabel("Save")).Focused() {
		t.Error("the first Alt+S did not focus the first button")
	}
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	<-posted()
	tt.Settle()
	if !tt.Find(ByLabel("Search")).Focused() || a+b != 0 {
		t.Errorf("second Alt+S: search focused %v, clicks %d %d", tt.Find(ByLabel("Search")).Focused(), a, b)
	}
}

func TestAltShiftAnswersLikeAlt(t *testing.T) {
	withMac(t, false)
	n := 0
	f := NewForm("m", 400, 200)
	f.SetContent(Button("&Save").OnClick(func() { n++ }))
	tt := TestForm(t, f)
	tt.Settle()
	tt.Key(ui.Alt|ui.Shift, ui.KeyS)
	tt.Settle()
	<-posted()
	if n != 1 {
		t.Errorf("Alt+Shift+S clicked %d times", n)
	}
}

// The menu bar's access keys come before the controls': Alt+F opens the File
// menu, the button "&File" is not clicked, and a key the bar does not use is
// still the control's.
func TestMenuBarAccessKeysBeatControlMnemonics(t *testing.T) {
	withMac(t, false)
	for name, setup := range map[string]func(*Form){
		"menu bar":   func(f *Form) { f.SetMenuBar(MenuItem{Text: "&File"}, MenuItem{Text: "&Edit"}) },
		"menu strip": func(f *Form) { f.MenuStrip(NewMenuStrip(StripItem("&File"), StripItem("&Edit"))) },
	} {
		file, save := 0, 0
		f := NewForm("m", 400, 200)
		f.SetContent(VBox(4).Add(Button("&File").OnClick(func() { file++ }), Button("&Save").OnClick(func() { save++ })))
		setup(f)
		tt := TestForm(t, f)
		tt.Settle()
		tt.Key(ui.Alt, ui.KeyF)
		tt.Settle()
		tt.Key(ui.Alt, ui.KeyS)
		tt.Settle()
		<-posted()
		if file != 0 || save != 1 {
			t.Errorf("%s: File button %d times, Save button %d times; want 0 and 1", name, file, save)
		}
		mu.Lock()
		keys := f.menuBarKeys()
		mu.Unlock()
		if !keys['f'] || !keys['e'] || keys['s'] {
			t.Errorf("%s: menu bar keys %v", name, keys)
		}
	}
}
