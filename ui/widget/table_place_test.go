package widget

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// placeGrid shows a grid of 60 rows, named n001 on, whose Name cells edit, and
// tells a setter's change from the user's by a frame after each.
func placeGrid(t *testing.T, mod func(g *DataGridViewWidget[acct, int])) (*ui.Tester, *DataGridViewWidget[acct, int]) {
	t.Helper()
	var rows []acct
	for i := range 60 {
		rows = append(rows, acct{i + 1, fmt.Sprintf("n%03d", i+1), i})
	}
	g := DataGridView(acctKey,
		Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 160, Sortable: true},
		Column[acct]{Title: "Score", Text: func(a *acct) string { return fmt.Sprint("s", a.score) }, Width: 100, Sortable: true},
	).EditColumn("Name", CellEditor[acct]{Set: func(a *acct, s string) { a.name = s }}).CheckboxColumn().SetRows(rows).Expand()
	if mod != nil {
		mod(g)
	}
	return tester(t, g), g
}

// settlePosts lets the setters' changes and what they post reach the window.
func settlePosts(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Frame()
	drained(t)
	tt.Frame()
}

// pickRow clicks the Name cell of the row of name s with mods.
func pickRow(t *testing.T, tt *ui.Tester, mods ui.Modifiers, s string) {
	t.Helper()
	r := find(t, tt, s)
	at := point(120, r.Y+r.H/2)
	tt.HoldModifiers(mods)
	tt.Press(at, mods)
	tt.Release(at)
	tt.HoldModifiers(0)
	settlePosts(t, tt)
	tt.Advance(time.Second) // the next click is no double click
}

func wantRowsSelected(t *testing.T, g *DataGridViewWidget[acct, int], want ...int) {
	t.Helper()
	if got := g.Selected(); !slices.Equal(got, want) {
		t.Errorf("selected %v, want %v", got, want)
	}
}

// What makes the grid again leaves the keys, Shift and F2 on the row they were
// on, and Shift with none where none was chosen.
func TestGridMadeAgainKeepsItsRow(t *testing.T) {
	type grid = *DataGridViewWidget[acct, int]
	for _, c := range []struct {
		name string
		set  func(g grid, tt *ui.Tester)
	}{
		{"SetColumnVisible", func(g grid, _ *ui.Tester) { g.SetColumnVisible("Score", false) }},
		{"SetGridLines", func(g grid, _ *ui.Tester) { g.SetGridLines(true) }},
		{"ContextMenu", func(g grid, _ *ui.Tester) { g.ContextMenu(MenuItem{Text: "A"}) }},
		{"SetRowHeight", func(g grid, _ *ui.Tester) { g.SetRowHeight(24) }},
		{"SetGroupBy", func(g grid, _ *ui.Tester) { g.SetGroupBy(func(*acct) string { return "all" }) }},
		{"SetMultiSort", func(g grid, _ *ui.Tester) { g.SetMultiSort(true) }},
		{"SetColumnsMovable", func(g grid, _ *ui.Tester) { g.SetColumnsMovable(false) }},
		{"rows before it", func(g grid, _ *ui.Tester) { g.InsertRows(0, acct{id: 100, name: "new"}).SetGridLines(true) }},
		{"the dark theme", func(_ grid, tt *ui.Tester) { tt.SetDark(true) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt, g := placeGrid(t, nil)
			pickRow(t, tt, 0, "n005")
			c.set(g, tt)
			settlePosts(t, tt)
			tt.Key(ui.Shift, ui.KeyDown)
			settlePosts(t, tt)
			wantRowsSelected(t, g, 5, 6)
			tt.Key(0, ui.KeyDown)
			settlePosts(t, tt)
			wantRowsSelected(t, g, 7)
			c.set(g, tt)
			settlePosts(t, tt)
			tt.Key(0, ui.KeyF2)
			settlePosts(t, tt)
			if k, col, ok := g.EditingCell(); !ok || k != 7 || col != "Name" {
				t.Errorf("F2 edits %v %q %v, want Name of 7", k, col, ok)
			}

			tt, g = placeGrid(t, nil)
			g.SetSelected(4)
			settlePosts(t, tt)
			c.set(g, tt)
			settlePosts(t, tt)
			pickRow(t, tt, ui.Shift, "n008")
			wantRowsSelected(t, g, 8)
		})
	}
}

// Deleting the row the keys are on, edited or not, leaves them on the one that
// took its place, wherever the rows moved meanwhile.
func TestKeysGoOnAfterTheirRowIsDeleted(t *testing.T) {
	type grid = *DataGridViewWidget[acct, int]
	for _, c := range []struct {
		name string
		do   func(g grid, tt *ui.Tester) // n005 is current
		key  ui.Key
		want int
	}{
		{"Down", func(g grid, _ *ui.Tester) { g.DeleteRows(5) }, ui.KeyDown, 7},
		{"Up", func(g grid, _ *ui.Tester) { g.DeleteRows(5) }, ui.KeyUp, 4},
		{"edited, Down", func(g grid, tt *ui.Tester) { tt.Key(0, ui.KeyF2); settlePosts(t, tt); g.DeleteRows(5) }, ui.KeyDown, 7},
		{"sorted before", func(g grid, tt *ui.Tester) { g.Sort("Score", true); settlePosts(t, tt); g.DeleteRows(5) }, ui.KeyDown, 39}, // s4, s39, s38
		{"and the columns changed", func(g grid, _ *ui.Tester) { g.DeleteRows(5).SetGridLines(true) }, ui.KeyDown, 7},
		{"in a group", func(g grid, tt *ui.Tester) {
			g.SetGroupBy(func(a *acct) string { return []string{"even", "odd"}[a.id%2] })
			settlePosts(t, tt)
			g.DeleteRows(5)
		}, ui.KeyDown, 9},
	} {
		for _, frame := range []bool{true, false} { // a frame between gives the same
			t.Run(fmt.Sprint(c.name, frame), func(t *testing.T) {
				tt, g := placeGrid(t, nil)
				pickRow(t, tt, 0, "n005")
				c.do(g, tt)
				if frame {
					settlePosts(t, tt)
				}
				tt.Key(0, c.key)
				settlePosts(t, tt)
				wantRowsSelected(t, g, c.want)
			})
		}
	}
	tt, g := placeGrid(t, nil)
	pickRow(t, tt, 0, "n005")
	g.DeleteRows(5)
	settlePosts(t, tt)
	if k, col, ok := g.CurrentCell(); !ok || k != 6 || col != "Name" {
		t.Errorf("the current cell is %v %q %v after its row was deleted, want Name of 6", k, col, ok)
	}
}

// Shift chooses from the row the user chose last, and the row alone while there
// is none; Cmd+Shift with the keys chooses beside the rows chosen before.
func TestGridExtendsTheChoice(t *testing.T) {
	cs := ui.Cmd | ui.Shift
	tt, g := placeGrid(t, nil)
	g.SetSelected(4)
	settlePosts(t, tt)
	pickRow(t, tt, ui.Shift, "n008")
	wantRowsSelected(t, g, 8)
	pickRow(t, tt, ui.Shift, "n010")
	wantRowsSelected(t, g, 8, 9, 10)

	keys := func(ks ...ui.Key) {
		for _, k := range ks {
			tt.Key(cs, k)
			settlePosts(t, tt)
		}
	}
	tt, g = placeGrid(t, nil)
	pickRow(t, tt, 0, "n003")
	pickRow(t, tt, ui.Cmd, "n007")
	pickRow(t, tt, ui.Cmd, "n005")
	keys(ui.KeyDown, ui.KeyDown, ui.KeyDown)
	wantRowsSelected(t, g, 3, 5, 6, 7, 8)
	keys(ui.KeyUp, ui.KeyUp)
	wantRowsSelected(t, g, 3, 5, 6, 7)
	keys(ui.KeyHome)
	wantRowsSelected(t, g, 1, 2, 3, 4, 5, 7)
	keys(ui.KeyEnd)
	if got := g.Selected(); len(got) != 57 || got[0] != 3 || got[1] != 5 {
		t.Errorf("Cmd+Shift+End chose %v, want 3 and the rows from 5 on", got)
	}
	// Added beside a row the app chose, where the keys land on a row chosen.
	g.SetSelected(6, 59)
	settlePosts(t, tt)
	tt.Key(0, ui.KeyHome)
	for range 4 {
		tt.Key(0, ui.KeyDown)
	}
	keys(ui.KeyDown, ui.KeyDown)
	g.SetSelected(6, 9)
	settlePosts(t, tt)
	keys(ui.KeyUp)
	wantRowsSelected(t, g, 5, 6, 9)
}

// Down in the input of a cell edited moves the keys to the next row, as a
// grid edited in place does: the list takes the keys its cells' inputs
// leave, which it ignores from other inputs its rows hold.
func TestEditedCellDownMovesTheRow(t *testing.T) {
	tt, g := placeGrid(t, nil)
	pickRow(t, tt, 0, "n005")
	tt.Key(0, ui.KeyF2)
	settlePosts(t, tt)
	tt.Key(0, ui.KeyDown)
	settlePosts(t, tt)
	wantRowsSelected(t, g, 6)
}
