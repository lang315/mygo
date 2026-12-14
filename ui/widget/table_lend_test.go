package widget

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
)

// scoreGrid is a grid of 60 rows sorted by their score.
func scoreGrid() *DataGridViewWidget[acct, int] {
	var rows []acct
	for i := range 60 {
		rows = append(rows, acct{i + 1, fmt.Sprintf("n%03d", i+1), i * 37 % 100})
	}
	return DataGridView(acctKey, Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }},
		Column[acct]{Title: "Score", Text: func(a *acct) string { return fmt.Sprint(a.score) }, Sortable: true, Filterable: true,
			Compare: func(a, b *acct) int { return cmp.Compare(a.score, b.score) }},
	).SetRows(rows).Sort("Score", false).Expand()
}

// A grid that two windows show, one drawing more often than the other: the
// lines each has stay those it took until it takes the next, whatever the
// other took, the program changed and read, and the groups and filters did.
func TestWindowsKeepTheLinesTheyTook(t *testing.T) {
	r := rand.New(rand.NewPCG(3, 4))
	g := scoreGrid()
	tester(t, g)
	a := g.frame
	tb := tester(t, g)
	b := g.frame
	if a == b {
		t.Fatal("one frame for two windows")
	}
	type lines struct{ now, was []int }
	var of [2]lines
	for step := range 300 {
		switch r.IntN(10) {
		case 0:
			g.SetGroupBy(func(a *acct) string { return fmt.Sprint(a.score % 3) })
		case 1, 2:
			g.SetGroupBy(nil)
		case 3:
			g.SetColumnFilter("Score", ColumnFilter{Contains: fmt.Sprint(step % 10)})
		case 4:
			g.ClearFilters()
		case 5:
			g.AddRow(acct{100 + step, fmt.Sprint("new", step), r.IntN(100)})
		default:
			g.UpdateRow(1+r.IntN(60), func(a *acct) { a.score = r.IntN(100) })
		}
		g.Selected() // the view syncs for a reader too
		for i, f := range []*gridFrame[acct, int]{a, b} {
			if i == 0 || r.IntN(4) == 0 {
				locked(func() { g.sync(); f.take() })
				of[i] = lines{f.order, slices.Clone(f.order)}
				if n := g.view.Places(); len(f.order) != n {
					t.Fatalf("step %d: window %d took %d lines of %d", step, i, len(f.order), n)
				}
			}
			if !slices.Equal(of[i].now, of[i].was) {
				t.Fatalf("step %d: the lines of window %d changed under it", step, i)
			}
		}
	}
	tb.Frame()
}

// The window reads its lines while the program changes the rows and reads them:
// for the race detector.
func TestLinesAreReadWhileTheProgramSorts(t *testing.T) {
	g := scoreGrid()
	tt := tester(t, g)
	var wg sync.WaitGroup
	for w := range 2 {
		wg.Go(func() {
			for i := range 300 {
				g.UpdateRow(1+(i*7+w)%60, func(a *acct) { a.score = (a.score*31 + i) % 100 })
				g.Selected()
			}
		})
	}
	for i := range 100 {
		tt.Key(ui.Modifiers(0), []ui.Key{ui.KeyDown, ui.KeyEnd, ui.KeyHome}[i%3])
	}
	wg.Wait()
	settle(t, tt)
	var got []int
	for _, i := range g.frame.order {
		got = append(got, g.frame.rows[i].score)
	}
	if !slices.IsSorted(got) {
		t.Errorf("the lines shown are not sorted: %v", got)
	}
}
