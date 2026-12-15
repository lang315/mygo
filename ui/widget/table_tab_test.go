package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Tab goes straight to the rows of a grid, past its sortable headers and the
// filters in them, where the keys choose.
func TestTabReachesTheRows(t *testing.T) {
	for _, filters := range []bool{false, true} {
		tt, g := placeGrid(t, func(g *DataGridViewWidget[acct, int]) {
			if filters {
				g.cols[0].Filterable = true
				g.SetFilterDropDowns(true).SetAutoFilterRow(true)
			}
		})
		settlePosts(t, tt)
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyDown)
		settlePosts(t, tt)
		wantRowsSelected(t, g, 1)
		if filters {
			tt.Key(0, ui.KeyTab)
			if !tt.Focused("Filter Name") {
				t.Error("the next Tab does not reach the column's filter")
			}
		}
	}
}
