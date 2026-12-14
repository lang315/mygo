package ui

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
	"unsafe"
)

// What Lend returns is the order shown, and stays as it was through every
// change of the view, sorted, filtered, grouped or appended to, until it is
// given back; the view then writes the next orders there, making no more.
func TestTableViewLend(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	v := NewTableView(map[string]func(a, b *int) int{"n": func(a, b *int) int { return cmp.Compare(*a, *b) }})
	rows := make([]int, 200, 2000)
	for i := range rows {
		rows[i] = r.IntN(1000)
	}
	type loan struct{ rows, was []int }
	var loans []loan
	sort := []SortOrder{{Column: "n"}}
	for step := range 400 {
		switch r.IntN(8) {
		case 0:
			v.SetFilter(func(n *int) bool { return *n%3 != step%3 })
		case 1:
			v.SetFilter(nil)
		case 2:
			sort = []SortOrder{{Column: "n", Descending: step%2 == 0}}
		case 3:
			rows = append(rows, r.IntN(1000))
		case 4:
			v.Changed(r.IntN(len(rows))) // and no change: the order it had
		default:
			for range 5 {
				i := r.IntN(len(rows))
				rows[i] = r.IntN(1000)
				v.Changed(i)
			}
		}
		v.Sync(rows, sort...)
		got := v.Lend()
		if want := v.AppendRows(nil, 0, v.Len()); !slices.Equal(got, want) {
			t.Fatalf("step %d: lent %v, shown %v", step, got, want)
		}
		loans = append(loans, loan{got, slices.Clone(got)})
		for _, l := range loans {
			if !slices.Equal(l.rows, l.was) {
				t.Fatalf("step %d: a slice lent was written", step)
			}
		}
		if len(loans) > 3 {
			old := loans[0]
			loans = loans[1:]
			if !slices.ContainsFunc(loans, func(l loan) bool { return unsafe.SliceData(l.rows) == unsafe.SliceData(old.rows) }) {
				v.GiveBack(old.rows)
			}
		}
	}
}

// Orders lent and given back in turn take no more memory.
func TestTableViewLendReuses(t *testing.T) {
	v := NewTableView(map[string]func(a, b *int) int{"n": func(a, b *int) int { return cmp.Compare(*a, *b) }})
	rows := make([]int, 10_000)
	for i := range rows {
		rows[i] = i
	}
	var held [2][]int
	n := 0
	turn := func() {
		n++
		rows[0] = n * 7 % 10_000 // it moves
		v.Changed(0)
		v.Sync(rows, SortOrder{Column: "n"})
		v.GiveBack(held[1])
		held = [2][]int{v.Lend(), held[0]}
	}
	for range 10 {
		turn()
	}
	seen := map[*int]bool{}
	for range 20 {
		turn()
		seen[unsafe.SliceData(held[0])] = true
	}
	if len(seen) != 3 {
		t.Errorf("%d slices for 20 orders, want 3 in turn", len(seen))
	}
}
