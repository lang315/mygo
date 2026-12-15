package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Space checks the rows chosen in a grid of check boxes, all of them while one
// is not, and runs OnCheck, whatever the app gives OnKey for it; with a modifier
// the key is the app's.
func TestSpaceIsTheCheckBoxes(t *testing.T) {
	var apps, checks int // on the event goroutine
	tt, g := placeGrid(t, func(g *DataGridViewWidget[acct, int]) {
		g.OnKey(ui.KeySpace, 0, func() { apps++ }).OnKey(ui.KeySpace, ui.Shift, func() { apps += 10 }).
			OnCheck(func(int, bool) { checks++ })
	})
	pickRow(t, tt, 0, "n003")
	pickRow(t, tt, ui.Shift, "n006")
	g.SetChecked([]int{3, 4}, true)
	settlePosts(t, tt)
	tt.Key(0, ui.KeySpace)
	settlePosts(t, tt)
	if got := g.Checked(); !slices.Equal(got, []int{3, 4, 5, 6}) || checks != 2 || apps != 0 {
		t.Errorf("checked %v with %d OnCheck and %d of the app's, want 3 to 6, 2 and 0", got, checks, apps)
	}
	tt.Key(ui.Shift, ui.KeySpace)
	settlePosts(t, tt)
	if apps != 10 {
		t.Errorf("Shift+Space ran the app's %d, want 10", apps)
	}
}
