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
