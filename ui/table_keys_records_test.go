package ui

import (
	"fmt"
	"slices"
	"testing"
)

// A grid of records: after the row the keys move from is deleted they go on
// from the one in its place, Shift chooses a row alone while none was chosen by
// the user, and Cmd+Shift chooses beside the rows chosen.
func TestRecordKeys(t *testing.T) {
	const rows = 20
	cs := Cmd | Shift
	type press struct {
		mods Modifiers
		key  Key
	}
	down, up, end := press{0, KeyDown}, press{0, KeyUp}, press{0, KeyEnd}
	type table struct {
		tt    *Tester
		items *Signal[[]int]
		set   *Set[int]
	}
	// gone deletes rows as an app does: from the items and from those chosen.
	gone := func(ks ...int) func(tb table) {
		return func(tb table) {
			tb.items.Set(slices.DeleteFunc(slices.Clone(tb.items.Peek()), func(i int) bool { return slices.Contains(ks, i) }))
			for _, k := range ks {
				tb.set.Delete(k)
			}
		}
	}
	for _, c := range []struct {
		name  string
		click string // "" for none
		do    []any  // a press, or a func of the table
		want  []int
	}{
		{"deleted, Down", "5", []any{gone(5), down}, []int{7}},
		{"deleted, Up", "5", []any{gone(5), up}, []int{4}},
		{"deleted, Shift+Down", "5", []any{gone(5), press{Shift, KeyDown}}, []int{7}},
		{"the last deleted, Up", "1", []any{end, gone(rows), up}, []int{rows - 1}},
		{"the last deleted, Down", "1", []any{end, gone(rows), down}, []int{rows - 1}},
		{"the last deleted, then another, Up", "1", []any{end, gone(rows), gone(rows - 1), up}, []int{rows - 2}},
		{"hidden, Down", "5", []any{func(tb table) { tb.items.Set([]int{1, 2, 3}) }, down}, []int{1}},
		{"extended from none", "", []any{func(tb table) { tb.set.Replace(4) }, press{Shift, KeyDown}}, []int{1}},
		{"beside, on and back", "7", []any{func(tb table) { tb.set.Add(3); tb.set.Add(9) },
			press{cs, KeyDown}, press{cs, KeyDown}, press{cs, KeyDown}, press{cs, KeyUp}, press{cs, KeyUp}}, []int{3, 7, 8, 9}},
		{"beside, over the pivot", "7", []any{press{cs, KeyEnd}, press{cs, KeyHome}}, []int{1, 2, 3, 4, 5, 6, 7}},
		{"beside after Shift takes back its rows", "5", []any{press{Shift, KeyDown}, press{Shift, KeyDown}, press{cs, KeyUp}}, []int{5, 6}},
		{"beside after the app chose", "5", []any{press{cs, KeyDown}, press{cs, KeyDown},
			func(tb table) { tb.set.Replace(6, 9) }, press{cs, KeyUp}}, []int{5, 6, 9}},
		{"beside from none", "", []any{press{cs, KeyDown}}, []int{1}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tb := table{items: NewSignalFunc(ints(rows + 1)[1:], nil), set: NewSet[int]()}
			tb.tt = NewTester(func() {
				Table(tb.items, self, []TableColumn{{Title: "Name"}}, func(i, _ int) { Text(fmt.Sprint(i)) }).
					SelectMany(tb.set).RecordKeys()
			}, 300, 400)
			tb.tt.Key(0, KeyTab)
			if c.click != "" {
				if err := tb.tt.Click(c.click); err != nil {
					t.Fatal(err)
				}
			}
			for _, do := range c.do {
				switch do := do.(type) {
				case press:
					tb.tt.Key(do.mods, do.key)
				case func(table):
					do(tb)
				}
				tb.tt.Frame()
			}
			got := tb.set.PeekKeys()
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("chose %v, want %v", got, c.want)
			}
		})
	}
}
