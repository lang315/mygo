package widget

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A key in a grid acts on the rows and values a setter just gave it, before the
// window drew them: neither the setter's rows nor the key is lost. No frame runs
// between the two.
func TestGridKeysStartFromWhatASetterJustSet(t *testing.T) {
	ann, bob, cat, dan := acct{1, "ann", 1}, acct{2, "bob", 2}, acct{3, "cat", 3}, acct{4, "dan", 4}
	type grid = *DataGridViewWidget[acct, int]
	selected := func(g grid, _ *ui.Tester, _ []int) any { return g.Selected() }
	checked := func(g grid, _ *ui.Tester, _ []int) any { return g.Checked() }
	active := func(_ grid, _ *ui.Tester, got []int) any { return got }
	key := func(ks ...ui.Key) func(*ui.Tester) {
		return func(tt *ui.Tester) {
			for _, k := range ks {
				tt.Key(0, k)
			}
		}
	}
	for _, c := range []struct {
		name string
		set  func(g grid)
		do   func(tt *ui.Tester)
		got  func(g grid, tt *ui.Tester, active []int) any
		want any
	}{
		// bob is chosen, and current.
		{"Down after rows came before it", func(g grid) { g.SetRows([]acct{dan, cat, ann, bob, {5, "eve", 5}}) }, key(ui.KeyDown), selected, []int{5}},
		{"Up after rows came before it", func(g grid) { g.SetRows([]acct{dan, cat, ann, bob}) }, key(ui.KeyUp), selected, []int{1}},
		{"Down after fewer rows", func(g grid) { g.SetRows([]acct{bob, dan}) }, key(ui.KeyDown), selected, []int{4}},
		{"Down after the rows below went", func(g grid) { g.DeleteRows(3) }, key(ui.KeyDown), selected, []int{4}},
		{"Down after a sort", func(g grid) { g.Sort("Score", true) }, key(ui.KeyDown), selected, []int{1}},
		{"Down after a search", func(g grid) { g.Search("Name", "b") }, key(ui.KeyDown), selected, []int{2}},
		// The keys move from the row the user was on, as with a frame between.
		{"Down after the choice moved", func(g grid) { g.SetSelected(4) }, key(ui.KeyDown), selected, []int{3}},
		{"Space after the rows moved", func(g grid) { g.SetRows([]acct{dan, cat, ann, bob}) }, key(ui.KeySpace), checked, []int{2}},
		{"Space after it was checked", func(g grid) { g.SetChecked([]int{2}, true) }, key(ui.KeySpace), checked, []int(nil)},
		{"Space after its row went", func(g grid) { g.DeleteRows(2) }, key(ui.KeySpace), checked, []int(nil)},
		{"Enter after the rows moved", func(g grid) { g.SetRows([]acct{dan, cat, ann, bob}) }, key(ui.KeyEnter), active, []int{2}},
		{"Enter after its row went", func(g grid) { g.SetRows([]acct{dan}) }, key(ui.KeyEnter), active, []int(nil)},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, frame := range []bool{true, false} { // a frame between gives the same
				var got []int
				g := testTable(ann, bob, cat, dan).CheckboxColumn().OnActivate(func(k int) { got = append(got, k) })
				tt := tester(t, g)
				if err := tt.Click("bob"); err != nil {
					t.Fatal(err)
				}
				drained(t)
				c.set(g)
				if frame {
					tt.Frame()
				}
				c.do(tt)
				drained(t)
				if v := c.got(g, tt, got); fmt.Sprint(v) != fmt.Sprint(c.want) {
					t.Errorf("with a frame between %v: got %v, want %v", frame, v, c.want)
				}
				tt.Frame()
				if v := c.got(g, tt, got); fmt.Sprint(v) != fmt.Sprint(c.want) {
					t.Errorf("with a frame between %v, after another: %v, want %v", frame, v, c.want)
				}
			}
		})
	}
}

// So does the editing of cells: an edit starts on the row and from the text of
// now, and one open when a setter moves its row commits to it.
func TestEditKeysStartFromWhatASetterJustSet(t *testing.T) {
	ann, bob, cat := acct{1, "ann", 30}, acct{2, "bob", 10}, acct{3, "cat", 20}
	type grid = *DataGridViewWidget[acct, int]
	for _, c := range []struct {
		name  string
		first func(tt *ui.Tester) // before the setter: bob's name is the current cell
		set   func(g grid)
		do    func(tt *ui.Tester)
		want  string // the rows
	}{
		{"F2 after the rows moved", nil, func(g grid) { g.SetRows([]acct{cat, ann, bob}) },
			func(tt *ui.Tester) { tt.Key(0, ui.KeyF2); tt.Type("x"); tt.Key(0, ui.KeyEnter) }, "[{3 cat 20} {1 ann 30} {2 x 10}]"},
		{"F2 and End after the text changed", nil, func(g grid) { g.UpdateRow(2, func(a *acct) { a.name = "bobby" }) },
			func(tt *ui.Tester) { tt.Key(0, ui.KeyF2); tt.Key(0, ui.KeyEnd); tt.Type("x"); tt.Key(0, ui.KeyEnter) }, "[{1 ann 30} {2 bobbyx 10} {3 cat 20}]"},
		{"F2 after its row went", nil, func(g grid) { g.DeleteRows(2) },
			func(tt *ui.Tester) { tt.Key(0, ui.KeyF2); tt.Type("x"); tt.Key(0, ui.KeyEscape) }, "[{1 ann 30} {3 cat 20}]"},
		{"Enter after the rows moved", func(tt *ui.Tester) { tt.Key(0, ui.KeyF2); tt.Type("x") }, func(g grid) { g.SetRows([]acct{cat, ann, bob}) },
			func(tt *ui.Tester) { tt.Key(0, ui.KeyEnter) }, "[{3 cat 20} {1 ann 30} {2 x 10}]"},
		{"Enter after another cell of the row changed", func(tt *ui.Tester) { tt.Key(0, ui.KeyF2); tt.Type("x") }, func(g grid) { g.UpdateRow(2, func(a *acct) { a.score = 99 }) },
			func(tt *ui.Tester) { tt.Key(0, ui.KeyEnter) }, "[{1 ann 30} {2 x 99} {3 cat 20}]"},
		{"Enter after its row went", func(tt *ui.Tester) { tt.Key(0, ui.KeyF2); tt.Type("x") }, func(g grid) { g.DeleteRows(2) },
			func(tt *ui.Tester) { tt.Key(0, ui.KeyEnter) }, "[{1 ann 30} {3 cat 20}]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, frame := range []bool{true, false} {
				tt, g, _ := editGrid(t)
				if err := tt.Click("bob"); err != nil {
					t.Fatal(err)
				}
				if c.first != nil {
					c.first(tt)
				}
				drained(t)
				c.set(g)
				if frame {
					tt.Frame()
				}
				c.do(tt)
				drained(t)
				tt.Frame()
				if got := fmt.Sprint(g.Rows()); got != c.want {
					t.Errorf("with a frame between %v: the rows %v, want %v", frame, got, c.want)
				}
			}
		})
	}
}
