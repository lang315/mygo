package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A bar's titles take neither Tab nor a press of the pointer, as a system's
// bar, and the first of two with one key has it.
func TestMenuBarTitlesAndTab(t *testing.T) {
	withMac(t, false)
	a := newBarApp(t)
	a.box.Focus()
	a.tt.Settle()
	for range 3 { // round, and on to the button: a Mac's text box types Alt and a letter
		a.tt.Key(0, ui.KeyTab)
		a.tt.Settle()
		if !a.noTitleFocused() {
			t.Error("Tab went to a title")
		}
	}
	a.bar.SetMenus(MenuItem{Text: "&One", Children: []MenuItem{{Text: "1"}}}, MenuItem{Text: "&Other", Children: []MenuItem{{Text: "2"}}})
	a.tt.Settle()
	a.tt.Key(ui.Alt, ui.KeyO)
	a.tt.Settle()
	if !a.shows("1") || a.shows("2") {
		t.Errorf("Alt+O showed %q, want the first title's menu", a.tt.Texts())
	}
}

// A Shortcut of the form comes before the letters of its bar, and before F10.
func TestAFormsShortcutBeatsTheMenuBar(t *testing.T) {
	withMac(t, false)
	a := newBarApp(t)
	ran := 0
	a.form.Shortcut(ui.Alt, ui.KeyF, func() { ran++ }).Shortcut(0, ui.KeyF10, func() { ran++ })
	a.tt.Settle()
	a.tt.Key(ui.Alt, ui.KeyF)
	a.tt.Key(0, ui.KeyF10)
	a.tt.Settle()
	if ran != 2 || a.shows("Open") || a.inMode() >= 0 {
		t.Errorf("the form's shortcuts ran %d times; menu open %v, mode %d", ran, a.shows("Open"), a.inMode())
	}
}

// F10 goes to the first bar that can be used, and none is asked once they are
// gone.
func TestF10GoesToTheFirstMenuBarThatShows(t *testing.T) {
	withMac(t, false)
	bar := func(s string) *MenuBarWidget { return MenuBar(MenuItem{Text: s, Children: []MenuItem{{Text: "x"}}}) }
	one, two, three := bar("One"), bar("Two"), bar("Three")
	box := VBox(4).Add(one)
	off := VBox(0).Add(two).SetDisabled(true)
	f := NewForm("bars", 600, 300).SetContent(VBox(4).Add(box, off, three, field("")))
	tt := TestForm(t, f)
	to := func(want string) {
		t.Helper()
		tt.KeyTaken(0, ui.KeyF10)
		tt.Settle()
		for _, n := range tt.FindAll(ByRole(ui.RoleMenuItem)) {
			if n.Focused() != (n.Label() == want) {
				t.Errorf("want F10 to go to %q: %q focused %v", want, n.Label(), n.Focused())
			}
		}
		tt.KeyTaken(0, ui.KeyF10)
		tt.Settle()
	}
	to("One")
	box.Remove(one)
	tt.Settle()
	to("Three")
	off.SetDisabled(false)
	tt.Settle()
	to("Two")
	f.SetContent(field(""))
	tt.Settle()
	if tt.KeyTaken(0, ui.KeyF10) {
		t.Error("F10 taken with no bar")
	}
}

// Keys typed faster than the window draws go where they would have: the mode is
// on as F10 is pressed.
func TestMenuBarF10AndKeysAtOnce(t *testing.T) {
	withMac(t, false)
	a := barMode(t)
	a.tt.KeysAtOnce(ui.KeyF10, ui.KeyRight, ui.KeyLeft, ui.KeyEnter)
	a.tt.Settle()
	a.tt.Key(0, ui.KeyEnter)
	a.tt.Settle()
	if got := a.got(); !slices.Equal(got, []string{"Open"}) || !a.boxFocused() {
		t.Errorf("ran %q, the text box focused %v", got, a.boxFocused())
	}
}

// The bar gone in its mode gives the focus back, also once a menu shows.
func TestTheMenuBarGoneInItsModeGivesTheFocusBack(t *testing.T) {
	withMac(t, false)
	for _, menu := range []bool{false, true} {
		for what, change := range map[string]func(a *barApp){
			"removed": func(a *barApp) { a.form.root.(*BoxWidget).Remove(a.bar) },
			"changed": func(a *barApp) { a.bar.SetMenus(MenuItem{Text: "New", Children: []MenuItem{{Text: "x"}}}) },
		} {
			a := barMode(t)
			a.tt.KeyTaken(0, ui.KeyF10)
			if menu {
				a.tt.Key(0, ui.KeyDown)
			}
			a.tt.Settle()
			if a.inMode() != 0 || a.shows("Open") != menu {
				t.Fatalf("mode %d, menu open %v", a.inMode(), a.shows("Open"))
			}
			change(a)
			a.tt.Settle()
			if a.inMode() >= 0 || !a.boxFocused() || a.shows("Open") {
				t.Errorf("%s, menu %v: mode %d, text box focused %v, menu open %v", what, menu, a.inMode(), a.boxFocused(), a.shows("Open"))
			}
		}
	}
}
