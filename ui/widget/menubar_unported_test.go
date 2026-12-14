//go:build widget_unported

package widget

import (
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The rows of the menu bar's tests about Alt alone (ui.KeyMenuBar), which
// 1.0's ui does not tell yet.

// Alt alone, which Windows hands the content as KeyMenuBar, takes the
// keyboard to the bar as F10 does, and leaves it again.
func TestMenuBarAltAloneTakesTheKeyboardToTheBar(t *testing.T) {
	withMac(t, false)
	a := barMode(t)
	if !a.tt.KeyTaken(0, ui.KeyMenuBar) {
		t.Fatal("Alt alone was not taken with a menu bar")
	}
	a.tt.Settle()
	if !a.title("File").Focused() || a.inMode() != 0 {
		t.Fatalf("Alt alone: File focused %v, mode %d", a.title("File").Focused(), a.inMode())
	}
	if !a.tt.KeyTaken(0, ui.KeyMenuBar) {
		t.Error("Alt alone in the mode was not taken")
	}
	a.tt.Settle()
	if a.inMode() >= 0 || !a.boxFocused() {
		t.Errorf("Alt alone again: mode %d, text box focused %v", a.inMode(), a.boxFocused())
	}
}

// Alt alone, a letter and Enter typed faster than the window draws (no
// frame between them, as on Windows) choose the item: the letter and Enter
// wait for the frame that takes the keyboard to the bar.
func TestMenuBarModeTakesKeysTypedAhead(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("no holding of menu bar keys on macOS, where a MenuBar has no keyboard mode")
	}
	withMac(t, false)
	a := barMode(t)
	a.tt.KeysAtOnce(ui.KeyMenuBar, ui.KeyF, ui.KeyEnter)
	a.tt.Settle()
	if got := a.got(); !slices.Equal(got, []string{"Open"}) {
		t.Errorf("Alt, F, Enter at once ran %q, want Open", got)
	}
	if v := a.tt.Find(ByRole(ui.RoleTextField)).Value(); v != "" {
		t.Errorf("the text box got %q", v)
	}
	if !a.boxFocused() {
		t.Error("the focus did not go back to the text box")
	}
	// Alt and Escape at once leave the mode; the X after reaches the box.
	a.tt.KeysAtOnce(ui.KeyMenuBar, ui.KeyEscape)
	a.tt.Settle()
	if a.inMode() >= 0 || !a.boxFocused() {
		t.Errorf("Alt, Escape at once: mode %d, text box focused %v", a.inMode(), a.boxFocused())
	}
}

// Alt alone or F10 while a menu opened in the mode shows close it and leave
// the mode, rather than going to the system, which would start the window
// menu's loop over the menu.
func TestMenuBarModeKeyClosesAMenuOpenedInItUnported(t *testing.T) {
	withMac(t, false)
	for _, key := range []ui.Key{ui.KeyMenuBar} {
		a := barMode(t)
		a.tt.KeyTaken(0, ui.KeyF10)
		a.tt.Settle()
		a.tt.Key(0, ui.KeyDown)
		a.tt.Settle()
		if !a.shows("Open") {
			t.Fatalf("Down did not open File: %q", a.tt.Texts())
		}
		if !a.tt.KeyTaken(0, key) && (key == ui.KeyMenuBar || runtime.GOOS == "windows") {
			t.Errorf("key %d with the menu open was not taken", key)
		}
		a.tt.Settle()
		if a.shows("Open") || a.inMode() >= 0 || !a.boxFocused() {
			t.Errorf("key %d: menu open %v, mode %d, text box focused %v", key, a.shows("Open"), a.inMode(), a.boxFocused())
		}
	}
}

// Alt alone or F10 over a menu opened by a click or by Alt and its letter,
// not in the mode, close it, rather than going to the system.
func TestMenuBarKeyClosesAMenuOpenedOutsideTheModeUnported(t *testing.T) {
	withMac(t, false)
	for name, open := range map[string]func(a *barApp){
		"click":      func(a *barApp) { a.title("File").Click() },
		"Alt+letter": func(a *barApp) { a.tt.Key(ui.Alt, ui.KeyF); a.tt.Settle() },
	} {
		for _, key := range []ui.Key{ui.KeyMenuBar} {
			a := newBarApp(t)
			open(a)
			if !a.shows("Open") {
				t.Fatalf("%s did not open File: %q", name, a.tt.Texts())
			}
			if !a.tt.KeyTaken(0, key) && (key == ui.KeyMenuBar || runtime.GOOS == "windows") {
				t.Errorf("%s, key %d: not taken with the menu open", name, key)
			}
			a.tt.Settle()
			if a.shows("Open") || a.inMode() >= 0 {
				t.Errorf("%s, key %d: menu open %v, mode %d", name, key, a.shows("Open"), a.inMode())
			}
		}
	}
}

// Without a MenuBar, with a bar of the system's, or on macOS, the form asks
// for neither F10 nor Alt alone: on Windows they go on to the system.
func TestTheMenuKeysAreNotAskedForWithoutAMenuBarUnported(t *testing.T) {
	withMac(t, false)
	f := NewForm("plain", 400, 200)
	f.SetContent(VBox(4).Add(TextBox(), Button("&Save")))
	tt := TestForm(t, f)
	tt.Settle()
	if tt.KeyTaken(0, ui.KeyMenuBar) {
		t.Error("a form without a menu bar took Alt alone")
	}
	both := NewForm("both", 400, 200)
	both.SetMenuBar(MenuItem{Text: "&Window", Children: []MenuItem{{Text: "Close"}}})
	both.SetContent(VBox(4).Add(MenuBar(MenuItem{Text: "&File", Children: []MenuItem{{Text: "Open"}}}), TextBox()))
	tt = TestForm(t, both)
	tt.Settle()
	if tt.KeyTaken(0, ui.KeyMenuBar) {
		t.Error("a form with a bar of the system's took Alt alone")
	}
	tt.KeyTaken(0, ui.KeyF10)
	tt.Settle()
	if tt.Find(ByRole(ui.RoleMenuItem).Label("File")).Focused() {
		t.Error("F10 took the keyboard to the MenuBar with a bar of the system's")
	}
	withMac(t, true)
	a := newBarApp(t)
	if a.tt.KeyTaken(0, ui.KeyMenuBar) {
		t.Error("a menu bar took Alt alone on macOS")
	}
}
