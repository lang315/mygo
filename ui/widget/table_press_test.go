package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// A click that comes after a setter and before the window showed what it set
// starts from that: the row of a plain click is the one chosen, whatever the
// window showed, and Cmd, Shift and the check boxes go on from the setter's
// rows.
func TestClickRightAfterASetter(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(g *DataGridViewWidget[acct, int])
		mods ui.Modifiers
		row  string
		want []int
	}{
		{"the row shown chosen", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3) }, 0, "n001", []int{1}},
		{"the row chosen since", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3) }, 0, "n003", []int{3}},
		{"another", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3) }, 0, "n005", []int{5}},
		{"Cmd on the row shown chosen", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3) }, ui.Cmd, "n001", []int{1, 3}},
		{"Cmd on the row chosen since", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3, 4) }, ui.Cmd, "n003", []int{4}},
		{"Shift", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3) }, ui.Shift, "n005", []int{1, 2, 3, 4, 5}},
		{"rows before it deleted", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(4).DeleteRows(2, 3) }, 0, "n001", []int{1}},
		{"the grid made again", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3).SetGridLines(true) }, ui.Cmd, "n001", []int{1, 3}},
		{"the grid made again", func(g *DataGridViewWidget[acct, int]) { g.SetSelected(3).SetGridLines(true) }, 0, "n001", []int{1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt, g := placeGrid(t, nil)
			pickRow(t, tt, 0, "n001")
			r := find(t, tt, c.row)
			at := point(120, r.Y+r.H/2)
			c.set(g)
			tt.Press(at, c.mods) // no frame since the setter
			tt.Release(at)
			settlePosts(t, tt)
			wantRowsSelected(t, g, c.want...)
			tt.Key(0, ui.KeyDown) // the keys go on from the row clicked
			settlePosts(t, tt)
			if len(g.Selected()) != 1 {
				t.Errorf("Down chose %v", g.Selected())
			}
		})
	}
	t.Run("the menu's row", func(t *testing.T) {
		tt, g := placeGrid(t, func(g *DataGridViewWidget[acct, int]) { g.ContextMenu(MenuItem{Text: "Open"}) })
		pickRow(t, tt, 0, "n001")
		r := find(t, tt, "n001")
		g.SetSelected(3)
		tt.RightClickAt(point(r.X+r.W/2, r.Y+r.H/2))
		settlePosts(t, tt)
		wantRowsSelected(t, g, 1)
	})
	t.Run("a check box", func(t *testing.T) {
		tt, g := placeGrid(t, nil)
		g.SetChecked([]int{2, 3}, true)
		if err := tt.Click("Check n002"); err != nil { // of now, as a CheckBox's click: checked, so off
			t.Fatal(err)
		}
		settlePosts(t, tt)
		if got := g.Checked(); !slices.Equal(got, []int{3}) {
			t.Errorf("checked %v, want [3]", got)
		}
		tt.Advance(time.Second)
	})
	t.Run("the header's check box", func(t *testing.T) {
		tt, g := placeGrid(t, nil)
		all := make([]int, 60)
		for i := range all {
			all[i] = i + 1
		}
		g.SetChecked(all, true)
		if err := tt.Click("Check all"); err != nil {
			t.Fatal(err)
		}
		settlePosts(t, tt)
		if n := len(g.Checked()); n != 0 {
			t.Errorf("%d checked, want none: all were", n)
		}
	})
}
