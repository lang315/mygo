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

// From a router's page that has the focus, Tab goes into the page as it
// goes through it: to the rows of a table with TabRowsFirst.
func TestTableTabRowsFirstFromAPage(t *testing.T) {
	r := NewRouter("/")
	r.Transition = PageNone
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			switch {
			case rt.Match("/"):
				Link("Grid", "/grid")
			case rt.Match("/grid"):
				rt.Title("Grid")
				Table([]int{1, 2}, func(i int) int { return i }, []TableColumn{{Title: "Name"}}, func(i, _ int) { Textf("%d", i) }).
					HeaderCell(func(Element, int) { Button("filter") }).TabRowsFirst()
			}
		})
	}, 400, 300)
	tt.Frame()
	tt.Key(0, KeyTab)
	tt.Key(0, KeyEnter)
	if f := tt.e.focused; f == 0 || tt.e.ext[f] == nil || tt.e.ext[f].label != "Grid" {
		t.Fatal("the focus is not on the new page")
	}
	tt.Key(0, KeyTab)
	if n := focusedName(tt); n != "" {
		t.Fatalf("Tab from the page went to %q, not the rows", n)
	}
}
