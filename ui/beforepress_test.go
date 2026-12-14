package ui

import (
	"slices"
	"testing"
)

// What BeforePress runs comes before a press on a row, of any button, and the
// click chooses from what it gave: where the rows went, and what was chosen.
func TestBeforePress(t *testing.T) {
	items := NewSignalFunc([]int{1, 2, 3, 4}, slices.Equal[[]int])
	chosen := NewSet(1)
	runs := 0
	var late func()
	tt := NewTester(func() {
		l := List(items, func(i int) int { return i }, func(i int, r ListRow) {
			r.Element().ContextMenu(func(m *Menu) { m.Item("Open") })
			Text("row " + string(rune('0'+i)))
		}).SelectMany(chosen).RowHeight(20)
		l.BeforePress(func() {
			runs++
			if late != nil {
				late()
				late = nil
			}
		})
	}, 200, 200)
	tt.Frame()
	click := func(y float32, mods Modifiers, want ...int) {
		t.Helper()
		runs = 0
		tt.HoldModifiers(mods)
		tt.Press(Point{X: 50, Y: y}, mods)
		tt.Release(Point{X: 50, Y: y})
		tt.HoldModifiers(0)
		tt.Advance(1e9)
		got := slices.Sorted(slices.Values(chosen.PeekKeys()))
		if runs != 1 || !slices.Equal(got, want) {
			t.Errorf("chose %v after %d runs, want %v after 1", got, runs, want)
		}
	}
	only := func(k int) func() { return func() { chosen.Clear(); chosen.Add(k) } }
	late = only(3)
	click(10, 0, 1) // shown chosen already
	late = only(3)
	click(50, Cmd) // 3, chosen meanwhile, goes out
	late = func() { only(4)(); items.Set([]int{4, 3, 2, 1}) }
	click(10, 0, 1) // the row under the pointer as it was pressed
	late = only(3)
	runs = 0
	tt.RightClickAt(Point{X: 50, Y: 70}) // 1, shown chosen
	if got := chosen.PeekKeys(); runs == 0 || !slices.Equal(got, []int{1}) {
		t.Errorf("a right click chose %v after %d runs, want 1", got, runs)
	}
	tt.Key(0, KeyEscape)
	late = func() { items.Set([]int{4, 3, 2}) }
	click(70, 0, 1) // gone
}
