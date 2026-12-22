package widget

import (
	"strconv"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The grid made again, by a setter of how it looks or as it moves to another
// box, shows the edit where it was: its draft, its caret and the focus.
func TestTheEditGoesOnAsTheGridIsMadeAgain(t *testing.T) {
	_, grid, ends := editGrid(t)
	one, two := VBox(0), VBox(0)
	one.Add(grid)
	tt := tester(t, HBox(0).Add(one, two))
	grid.BeginEdit(1, "Name")
	settleEdit(tt)
	tt.Type("abc")
	tt.Key(0, ui.KeyLeft) // ab|c
	for _, c := range []struct {
		name string
		do   func()
	}{
		{"grid lines", func() { grid.SetGridLines(true) }},
		{"another box", func() { Change(func() { one.Remove(grid); two.Add(grid) }) }},
	} {
		was := grid.editDraft()
		c.do()
		settleEdit(tt)
		if k, col, ok := grid.EditingCell(); !ok || k != 1 || col != "Name" || grid.editDraft() != was {
			t.Fatalf("%s: EditingCell = %v %q %v draft %q, want 1 Name %q", c.name, k, col, ok, grid.editDraft(), was)
		}
		tt.Type("X")
		tt.Frame()
	}
	tt.Key(0, ui.KeyEnter)
	settleEdit(tt)
	if r := rowOf(t, grid, 1); r.name != "abXXc" {
		t.Fatalf("row %+v, want abXXc: the caret where it was", r)
	}
	if got := endsOf(ends); len(got) != 1 {
		t.Fatalf("ends %v, want one", got)
	}
}

// Every method of editing may be called from any goroutine, while the window
// shows the editor and the rows change under it.
func TestEditingIsSafeFromManyGoroutines(t *testing.T) {
	tt, grid, _ := editGrid(t)
	var wg sync.WaitGroup
	for _, do := range []func(i int){
		func(i int) { grid.BeginEdit(1+i%3, []string{"Name", "Score"}[i%2]) },
		func(i int) { _ = grid.EndEdit() },
		func(i int) { grid.CancelEdit(); grid.SetCurrentCell(1+i%3, "Name") },
		func(i int) {
			grid.UpdateRow(1+i%3, func(a *acct) { a.score = i })
			grid.EditingCell()
			grid.CurrentCell()
		},
		func(i int) { grid.SetRows([]acct{{1, "ann", i}, {2 + i%2, "bob", 1}}); grid.SetReadOnly(i%7 == 0) },
	} {
		wg.Go(func() {
			for i := range 50 {
				do(i)
			}
		})
	}
	for i := range 50 {
		tt.Type(strconv.Itoa(i))
		tt.Key(0, ui.KeyTab)
		tt.Frame()
	}
	wg.Wait()
	settleEdit(tt)
	grid.SetReadOnly(false).SetRows([]acct{{1, "ann", 1}})
	grid.BeginEdit(1, "Name")
	settleEdit(tt)
	tt.Type("last")
	tt.Key(0, ui.KeyEnter)
	settleEdit(tt)
	if r := rowOf(t, grid, 1); r.name != "last" {
		t.Fatalf("row %+v, want last", r)
	}
}
