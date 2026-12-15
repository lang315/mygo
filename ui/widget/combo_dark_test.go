package widget

import "testing"

// A drop-down takes the dark theme's surface as the window turns dark while it
// shows, by itself and as the search of a grid's bottom panel.
func TestComboBoxFollowsTheTheme(t *testing.T) {
	show := func(dark bool) (c [2]any) {
		tt := tester(t, ComboBox(Option{"a", "A"}).SetValue("a"))
		grid, _ := placeGrid(t, func(g *DataGridViewWidget[acct, int]) { g.cols[0].Filterable = true; g.BottomPanel() })
		for _, tt := range []interface{ SetDark(bool) }{tt, grid} {
			if !dark {
				tt.SetDark(true) // and back
			}
			tt.SetDark(dark)
		}
		settlePosts(t, tt)
		settlePosts(t, grid)
		c[0] = tt.Image().RGBAAt(60, 6)
		at := find(t, grid, "Search")
		c[1] = grid.Image().RGBAAt(int(at.X)-280, int(at.Y)+6)
		return c
	}
	light, dark := show(false), show(true)
	if light[0] == dark[0] || light[1] == dark[1] || dark[0] != dark[1] {
		t.Errorf("a combo, alone and in the panel, is %v in light and %v in dark", light, dark)
	}
}
