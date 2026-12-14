package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// With TabRowsFirst Tab goes from outside to the rows, then to what HeaderCell
// added, and on; Shift+Tab back the same way. A header that sorts is no stop,
// and still takes the focus from assistive technology and sorts by Enter.
// Without it, the headers come first, as ui has them.
func TestTableTabRowsFirst(t *testing.T) {
	for _, first := range []bool{true, false} {
		sort := NewSignal(SortOrder{})
		tt := NewTester(func() {
			Button("before")
			tb := Table([]int{1, 2}, func(i int) int { return i }, []TableColumn{{Title: "Name", Sortable: true}, {Title: "Kind"}}, func(i, _ int) { Textf("%d", i) }).Sort(sort)
			tb.HeaderCell(func(_ Element, col int) {
				if col == 1 {
					Button("filter")
				}
			})
			if first {
				tb.TabRowsFirst()
			}
			Button("after")
		}, 400, 300)
		tt.Frame()
		at := func() string {
			for _, n := range tt.AccessAll() {
				if n.Focused {
					return n.Name
				}
			}
			return "none"
		}
		tabs := func(mods Modifiers, n int) (out []string) {
			for range n {
				tt.Key(mods, KeyTab)
				out = append(out, at())
			}
			return out
		}
		want := []string{"before", "", "filter", "after"}
		if !first {
			want = []string{"before", "Name", "filter", "", "after"}
		}
		if got := tabs(0, len(want)); !slices.Equal(got, want) {
			t.Errorf("rows first %v: Tab goes through %q, want %q", first, got, want)
		}
		back := slices.Clone(want[:len(want)-1])
		slices.Reverse(back)
		if got := tabs(Shift, len(back)); !slices.Equal(got, back) {
			t.Errorf("rows first %v: Shift+Tab goes through %q, want %q", first, got, back)
		}
		accessAct(t, tt, "Name", platform.AccessFocus)
		tt.Key(0, KeyEnter)
		if at() != "Name" || sort.Peek().Column != "Name" {
			t.Errorf("rows first %v: focused by assistive technology and Enter: at %q, sorted by %q", first, at(), sort.Peek().Column)
		}
	}
}
