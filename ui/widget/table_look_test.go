package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A group's header is gray across the grid, as high as a row, whatever gives
// the rows their height, and the totals stay over it.
func TestGroupHeaderIsARowOfTheGrid(t *testing.T) {
	for _, c := range []struct {
		name string
		mod  func(g *DataGridViewWidget[acct, int])
	}{
		{"plain", func(g *DataGridViewWidget[acct, int]) {}},
		{"grid lines", func(g *DataGridViewWidget[acct, int]) { g.SetGridLines(true) }},
		{"low rows", func(g *DataGridViewWidget[acct, int]) { g.SetRowHeight(24) }},
		{"high rows", func(g *DataGridViewWidget[acct, int]) { g.SetRowHeight(40).SetGridLines(true) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt, _ := placeGrid(t, func(g *DataGridViewWidget[acct, int]) {
				g.SetGroupBy(func(a *acct) string { return "All" })
				c.mod(g)
			})
			settlePosts(t, tt)
			head, first, second := nodeNamed(t, tt, ui.RoleRow, "All (60)"), nodeNamed(t, tt, ui.RoleRow, "n001"), nodeNamed(t, tt, ui.RoleRow, "n002")
			if want := second.Y - first.Y; head.H != want || first.Y-head.Y != want {
				t.Errorf("the header is %v, the first row %v, the second %v: want all %v high", head, first, second, want)
			}
			img, y := tt.Image(), int(head.Y+5)
			if left, right, row := img.RGBAAt(int(head.X)+150, y), img.RGBAAt(int(head.X+head.W)-40, y), img.RGBAAt(int(head.X+head.W)-40, int(first.Y+5)); left != right || right == row {
				t.Errorf("the header is %v after its title and %v at its end, where a row is %v", left, right, row)
			}
		})
	}
}

// The header's check box is over those of the rows.
func TestCheckAllIsOverTheRowsBoxes(t *testing.T) {
	tt, _ := placeGrid(t, nil)
	head, row := nodeNamed(t, tt, ui.RoleCheckBox, "Check all"), nodeNamed(t, tt, ui.RoleCheckBox, "Check n001")
	if a, b := head.X+head.W/2, row.X+row.W/2; a != b {
		t.Errorf("the header's box is centered at %v, the rows' at %v", a, b)
	}
}

// With grid lines the last column ends at the grid's edge, and its line with
// it: none is drawn short of it, beside the scroll bar.
func TestGridLinesReachTheEdge(t *testing.T) {
	var rows []acct
	for i := range 60 {
		rows = append(rows, acct{id: i + 1})
	}
	for _, lines := range []bool{true, false} {
		tt := tester(t, DataGridView(acctKey, Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }}).
			SetRows(rows).SetGridLines(lines).Expand())
		cell, grid := nodeNamed(t, tt, ui.RoleColumnHeader, "Name"), nodeNamed(t, tt, ui.RoleTable, "")
		if at := cell.X+cell.W >= grid.X+grid.W-1; at != lines {
			t.Errorf("grid lines %v: the last column is %v in the grid %v", lines, cell, grid)
		}
	}
}

// nodeNamed returns the bounds of the element of role named label that tt shows.
func nodeNamed(t *testing.T, tt *ui.Tester, role ui.AccessRole, label string) ui.Rect {
	t.Helper()
	for _, n := range nodesOf(tt) {
		if n.Role == role && n.Label == label {
			return n.Bounds
		}
	}
	t.Fatalf("no %v %q", role, label)
	return ui.Rect{}
}

// The header of the check boxes' column is no column header of its own:
// "Check all" in it is a check box, and the column headers are those of the
// columns, as on the fork.
func TestCheckAllIsNoColumnHeader(t *testing.T) {
	tt := NewTester(t, fdocGrid().CheckboxColumn(), 800, 600)
	if n, want := len(tt.FindAll(ByRole(ui.RoleColumnHeader))), len(fdocCols()); n != want {
		t.Errorf("%d column headers, want %d", n, want)
	}
	if n := tt.FindAll(ByLabel("Check all")); len(n) != 1 || n[0].Role() != ui.RoleCheckBox {
		for _, n := range n {
			t.Errorf("Check all is a %s", roleName(n.Role()))
		}
	}
}
