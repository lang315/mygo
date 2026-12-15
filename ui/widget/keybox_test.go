package widget

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/internal/allocrun"
)

type kbRow struct {
	id   int
	sid  string
	name string
}

func kbRows(n int) []kbRow {
	rs := make([]kbRow, n)
	for i := range rs {
		rs[i] = kbRow{1000 + i, fmt.Sprintf("id%06d", i), fmt.Sprintf("row %d", i)}
	}
	return rs
}

// ui asks a list for the key of every row in view in every frame, and a key of
// 256 or more or a string boxed as an any is allocated each time: ui takes it as
// what it is, so asking again allocates nothing, and the key is the same.
func TestListBoxAndGridKeysAreBoxedOnce(t *testing.T) {
	rs := kbRows(2000)
	type asker struct {
		name string
		ask  func(row int) bool // whether the key is that of the row
	}
	lb := ListBox(func(r *kbRow) int { return r.id }, func(r *kbRow) string { return r.name }).SetItems(rs)
	ls := ListBox(func(r *kbRow) string { return r.sid }, func(r *kbRow) string { return r.name }).SetItems(rs)
	src := NewRowSource(func(r *kbRow) int { return r.id }).SetRows(rs)
	dg := DataGridViewOf(src, Column[kbRow]{Title: "Name", Text: func(r *kbRow) string { return r.name }})
	for _, w := range []Control{lb, ls, dg} {
		tester(t, w)
	}
	for _, a := range []asker{
		{"ListBox with int keys", func(row int) bool { return lb.frame.keyOf(row).k == rs[row].id }},
		{"ListBox with string keys", func(row int) bool { return ls.frame.keyOf(row).k == rs[row].sid }},
		{"DataGridView with int keys", func(row int) bool { return dg.frame.keyOf(row).k == rs[row].id }},
	} {
		t.Run(a.name, func(t *testing.T) {
			rows := func(f func(row int)) {
				for row := 5; row < 25; row++ {
					f(row)
				}
			}
			rows(func(row int) { a.ask(row) }) // boxed once
			if n := allocrun.Least(10, func() { rows(func(row int) { a.ask(row) }) }); n != 0 {
				t.Errorf("asking for the keys of 20 rows in view again allocated %v times, want 0", n)
			}
			rows(func(row int) {
				if !a.ask(row) {
					t.Errorf("row %d has another key", row)
				}
			})
		})
	}
}
