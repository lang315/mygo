package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Going back with Cmd+Shift takes out the rows the extension chose in the
// controls built on a list or a grid, which keep the choice in their own
// Selection: nothing they do between two keys makes the list forget it.
func TestCmdShiftKeysGoingBackTakesOutTheRowsInAListBox(t *testing.T) {
	lb := fruitBox().Multi()
	tt := tester(t, lb)
	click(t, tt, "Banana")
	if err := clickWith(tt, ui.Cmd, "Apple"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyDown)
	tt.Frame()
	tt.Key(ui.Cmd|ui.Shift, ui.KeyDown)
	tt.Frame()
	if got := lb.Selected(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Fatalf("Cmd+Shift+Down twice from Apple chose %v", got)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyUp)
	tt.Frame()
	if got := lb.Selected(); !slices.Equal(got, []string{"a", "b"}) {
		t.Fatalf("Cmd+Shift+Up chose %v, want Cherry out and Banana, chosen before, kept", got)
	}
}
