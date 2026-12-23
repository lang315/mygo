package widget

import (
	"errors"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

var errRefused = errors.New("refused")

func TestFillSeries(t *testing.T) {
	for _, c := range []struct {
		name string
		from []string
		down bool
		want []string
	}{
		{"a text repeats", []string{"Hà Nội"}, true, []string{"Hà Nội", "Hà Nội", "Hà Nội"}},
		{"a number alone repeats", []string{"7"}, true, []string{"7", "7", "7"}},
		{"a text's number counts", []string{"Mục 9"}, true, []string{"Mục 10", "Mục 11", "Mục 12"}},
		{"in its width", []string{"HD008"}, true, []string{"HD009", "HD010", "HD011"}},
		{"up", []string{"HD008"}, false, []string{"HD007", "HD006", "HD005"}},
		{"a step", []string{"10", "20"}, true, []string{"30", "40", "50"}},
		{"a step up", []string{"10", "20"}, false, []string{"0", "-10", "-20"}},
		{"decimals", []string{"1.5", "2"}, true, []string{"2.5", "3.0", "3.5"}},
		{"with a comma", []string{"0,1", "0,2"}, true, []string{"0,3", "0,4", "0,5"}},
		{"texts with a step", []string{"Q1", "Q3"}, true, []string{"Q5", "Q7", "Q9"}},
		{"no even step", []string{"1", "2", "4"}, true, []string{"1", "2", "4"}},
		{"no even step, up", []string{"1", "2", "4"}, false, []string{"4", "2", "1"}},
		{"mixed", []string{"a", "1"}, true, []string{"a", "1", "a"}},
		{"a date is no count", []string{"23/12/2026"}, true, []string{"23/12/2026", "23/12/2026", "23/12/2026"}},
		{"nor a grouped number", []string{"1.234.567"}, true, []string{"1.234.567", "1.234.567", "1.234.567"}},
		{"too long to count", []string{"A99999999999999999999"}, true, []string{"A99999999999999999999", "A99999999999999999999", "A99999999999999999999"}},
		{"empty", []string{""}, true, []string{"", "", ""}},
	} {
		if got := fillSeries(c.from, 3, c.down); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q goes on as %q, want %q", c.name, c.from, got, c.want)
		}
	}
}

// dragFill drags the fill handle of the cell showing from to the row showing to.
func dragFill(t *testing.T, tt *ui.Tester, from, to string) {
	t.Helper()
	at := find(t, tt, from).Center()
	var p ui.Point
	for _, n := range nodesOf(tt) {
		if b := n.Bounds; n.Role == ui.RoleCell && at.X >= b.X && at.X < b.X+b.W && at.Y >= b.Y && at.Y < b.Y+b.H {
			p = point(b.X+b.W-3, b.Y+b.H-3)
		}
	}
	if p == (ui.Point{}) {
		t.Fatalf("no cell around %q", from)
	}
	tt.Press(p, 0)
	end := find(t, tt, to).Center()
	tt.MoveTo(end)
	tt.Release(end)
	settleTable(tt)
}

func TestFillHandleWritesAndIsOneStepOfUndo(t *testing.T) {
	tt, grid, _ := editGrid(t)
	grid.SetFillHandle(true).SetUndoLimit(5)
	settleTable(tt)
	click(t, tt, "ann")
	if err := clickWith(tt, ui.Shift, "30"); err != nil {
		t.Fatal(err)
	}
	dragFill(t, tt, "30", "20")
	rowsAre(t, grid, "ann 30", "ann 30", "ann 30")
	blockIs(t, grid, []int{1, 2, 3}, "Name", "Score")
	if !grid.Undo() {
		t.Fatal("Undo reports it did nothing")
	}
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
}

func TestFillHandleIsAllOrNothing(t *testing.T) {
	tt, grid, _ := editGrid(t)
	grid.EditColumn("Name", CellEditor[acct]{
		Validate: func(a *acct, s string) error {
			if a.id == 3 {
				return errRefused
			}
			return nil
		},
		Set: func(a *acct, s string) { a.name = s }}).SetFillHandle(true)
	settleTable(tt)
	click(t, tt, "ann")
	dragFill(t, tt, "ann", "cat")
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
	if !shows(tt, "Nothing was filled: refused") {
		t.Fatalf("no message in %q", tt.Texts())
	}
	grid.CancelEdit()
	grid.SetFillHandle(false)
	settleTable(tt)
	click(t, tt, "bob")
	dragFill(t, tt, "bob", "cat")
	rowsAre(t, grid, "ann 30", "bob 10", "cat 20")
}
