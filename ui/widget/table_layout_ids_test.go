package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The layout OnColumnsChange gives names the grid's columns and the index
// column, and not that of the check boxes, and gives the same columns back.
func TestColumnsLayoutNamesNoCheckColumn(t *testing.T) {
	var got []ui.TableLayout // on the event goroutine
	tt, g := placeGrid(t, func(g *DataGridViewWidget[acct, int]) {
		g.IndexColumnBySource().OnColumnsChange(func(l ui.TableLayout) { got = append(got, l) })
	})
	settlePosts(t, tt)
	name, score := find(t, tt, "Name"), find(t, tt, "Score")
	y := name.Y + name.H/2
	tt.Drag(point(score.X+10, y), point(name.X+5, y))
	settlePosts(t, tt)
	if len(got) == 0 {
		t.Fatal("no layout for a column moved")
	}
	l := got[len(got)-1]
	if want := []string{"#", "Score", "Name"}; !slices.Equal(l.Order, want) {
		t.Errorf("order %q, want %q", l.Order, want)
	}
	if _, ok := l.Widths[checkColumn]; ok {
		t.Errorf("widths %v name the check boxes' column", l.Widths)
	}
	n := len(got)
	g.SetColumnsLayout(l)
	settlePosts(t, tt)
	if find(t, tt, "Score").X >= find(t, tt, "Name").X || len(got) != n {
		t.Errorf("the layout given back put Score at %v, Name at %v, with %d changes more", find(t, tt, "Score"), find(t, tt, "Name"), len(got)-n)
	}
	tt.Advance(time.Second)
	wantStill(t, tt, "a layout given back")
}

// A right click on a header, or on a group's, opens nothing: the rows' menu is
// of a row.
func TestRowMenuIsOfTheRows(t *testing.T) {
	tt, g := placeGrid(t, func(g *DataGridViewWidget[acct, int]) {
		g.ContextMenu(MenuItem{Text: "Open"}).SetGroupBy(func(a *acct) string { return "All" })
	})
	settlePosts(t, tt)
	for _, s := range []string{"Name", "All (60)"} {
		r := find(t, tt, s)
		tt.RightClickAt(point(r.X+r.W/2, r.Y+r.H/2))
		settlePosts(t, tt)
		if m := tt.Menu(); len(m) > 0 {
			t.Errorf("a right click on %q opened %q", s, m)
		}
	}
	r := find(t, tt, "n002")
	tt.RightClickAt(point(r.X+r.W/2, r.Y+r.H/2))
	settlePosts(t, tt)
	if m := tt.Menu(); !slices.Equal(m, []string{"Open"}) {
		t.Errorf("a right click on a row opened %q", m)
	}
	wantRowsSelected(t, g, 2)
}

// A grid that edits nothing has no current cell, whatever it was told of
// editing.
func TestNoCurrentCellWithoutAnEditableColumn(t *testing.T) {
	g := DataGridView(acctKey, Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 160}).
		SetRows([]acct{{1, "n001", 0}, {2, "n002", 1}}).OnCellEndEdit(func(int, string) {}).Expand()
	tt := tester(t, g)
	pickRow(t, tt, 0, "n002")
	if k, col, ok := g.CurrentCell(); ok {
		t.Errorf("the current cell is %d, %q", k, col)
	}
}
