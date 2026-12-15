package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The Edit menu's Select All chooses every row, as its key, and its Copy copies
// nothing once SetClipboardCopy turned it off.
func TestGridTakesTheEditMenusCommands(t *testing.T) {
	tt, g := placeGrid(t, nil)
	g.SetClipboardCopy(false)
	settlePosts(t, tt)
	pickRow(t, tt, 0, "n005")
	tt.SetClipboard("before")
	tt.Command("copy")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "before" {
		t.Errorf("copied %q with the copy off", got)
	}
	tt.Command("selectAll")
	settlePosts(t, tt)
	if n := g.CountSelected(); n != 60 {
		t.Errorf("Select All chose %d rows, want 60", n)
	}
}
