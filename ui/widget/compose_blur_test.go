package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// What an input method composes in a box (Telex, in the middle of a word) stays
// in it as the user goes elsewhere, as macOS's own fields keep it.
func TestTextBoxKeepsWhatIsComposed(t *testing.T) {
	box := TextBox().SetText("old").SetAccessibleName("f")
	tt := tester(t, VBox(8).Add(box, Button("elsewhere")))
	if err := tt.Focus("f"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Compose("tiế", 3)
	tt.Frame()
	if err := tt.Focus("elsewhere"); err != nil {
		t.Fatal(err)
	}
	settlePosts(t, tt)
	if got := box.Text(); got != "tiế" {
		t.Errorf("the box holds %q, want tiế", got)
	}
}

// A click on another row in the middle of a word writes the word, once, and says
// so before it says that the rows chosen changed.
func TestClickAwayFromAComposingCell(t *testing.T) {
	var got []string // on the event goroutine
	tt, g := placeGrid(t, nil)
	pickRow(t, tt, 0, "n005")
	g.OnSelectionChanged(func() { got = append(got, "selection") }).OnCellEndEdit(func(k int, _ string) {
		r, _ := g.Row(k)
		got = append(got, "end "+r.name)
	})
	settlePosts(t, tt)
	tt.Key(0, ui.KeyF2)
	settlePosts(t, tt)
	tt.Compose("tiế", 3)
	settlePosts(t, tt)
	pickRow(t, tt, 0, "n008")
	if r, _ := g.Row(5); r.name != "tiế" || g.IsEditing() {
		t.Errorf("the cell holds %q, editing %v, want tiế written", r.name, g.IsEditing())
	}
	wantRowsSelected(t, g, 8)
	if len(got) != 2 || got[0] != "end tiế" || got[1] != "selection" {
		t.Errorf("events %q, want the edit's end, then the selection", got)
	}
}
