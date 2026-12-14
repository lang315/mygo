//go:build widget_unported

package widget

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/ui"
)

func emptyView() *ListViewWidget[vitem, string] { return newView().SetRows(nil) }

// The rows of TestListEmptyStateAction that wait on ListView.
func TestListEmptyStateActionUnported(t *testing.T) {
	calmOff()
	ran := make(chan string, 8)
	state := func(name string) *EmptyStateWidget {
		return redState().SetAction("Thêm", func() { ran <- name })
	}
	lists := map[string]Control{}
	for _, m := range allModes {
		lists[m.name] = emptyView().SetView(m.mode).SetEmptyState(state(m.name)).Expand()
	}
	for name, l := range lists {
		t.Run(name, func(t *testing.T) {
			tt := tester(t, l)
			if nodeOf(t, tt, ui.RoleButton, "Thêm").Focused {
				t.Fatal("the action has the focus before any key")
			}
			reached := false
			for range 6 {
				tt.Key(0, ui.KeyTab)
				tt.Frame()
				if reached = nodeOf(t, tt, ui.RoleButton, "Thêm").Focused; reached {
					break
				}
			}
			if !reached {
				t.Fatal("Tab does not reach the action")
			}
			click(t, tt, "Thêm")
			if got := received(t, ran); got != name {
				t.Fatalf("clicking the action ran %q's", got)
			}
		})
	}
}

// The rows of TestListEmptyStateHidden that wait on ListView.
func TestListEmptyStateHiddenUnported(t *testing.T) {
	calmOff()
	lists := map[string]func(*EmptyStateWidget) Control{
		"Details": func(e *EmptyStateWidget) Control { return emptyView().SetEmptyState(e).Expand() },
		"LargeIcon": func(e *EmptyStateWidget) Control {
			return emptyView().SetView(ViewLargeIcon).SetEmptyState(e).Expand()
		},
	}
	for name, mk := range lists {
		t.Run(name, func(t *testing.T) {
			e := redState()
			tt := tester(t, mk(e))
			e.SetVisible(false)
			tt.Frame()
			if tt.HasText(listEmptyTitle) {
				t.Fatal("a hidden empty state shows")
			}
			e.SetVisible(true)
			tt.Frame()
			if !tt.HasText(listEmptyTitle) {
				t.Fatalf("the empty state shown again shows %q", tt.Texts())
			}
		})
	}
}

func TestListsWithoutEmptyStateBuildAsBeforeUnported(t *testing.T) {
	calmOff()
	lv := newView().SetView(ViewLargeIcon)
	if lv.overlay != nil || lv.t.withEmpty != nil {
		t.Fatal("a list without SetEmptyState has a hook")
	}
}

// The rows of TestListBoxEmptyStateClippedAtTextScale that wait on ListView.
func TestListBoxEmptyStateClippedAtTextScaleUnported(t *testing.T) {
	calmOff()
	state := func() *EmptyStateWidget {
		return EmptyState(listEmptyTitle, "Thêm một mục để bắt đầu, rồi chọn nó trong danh sách.").SetAction("Thêm", func() {})
	}
	lists := map[string]Control{
		"ListView LargeIcon": emptyView().SetView(ViewLargeIcon).SetSize(300, 100).SetEmptyState(state()),
	}
	for name, l := range lists {
		t.Run(name, func(t *testing.T) {
			tt := tester(t, VBox(0).Add(l).Padding(12)) // 48 DIPs of page around it
			tt.SetPreferences(ui.Preferences{TextScale: 1.5})
			tt.Frame()
			box, img, bg := listBox(t, tt), tt.Image(), page(tt)
			for _, y := range []int{int(box.Y) - 40, int(box.Y) - 2, int(box.Y+box.H) + 2, int(box.Y+box.H) + 40} {
				for x := int(box.X); x < int(box.X+box.W); x++ {
					if img.RGBAAt(x, y) != bg {
						t.Fatalf("at (%d, %d), outside the list %v, a pixel %v is drawn: the state is not clipped", x, y, box, img.RGBAAt(x, y))
					}
				}
			}
		})
	}
}

// The rows of TestListEmptyStateFromGoroutines that wait on ListView.
func TestListEmptyStateFromGoroutinesUnported(t *testing.T) {
	calmOff()
	lb := newListBox().Expand()
	lv := emptyView().SetView(ViewLargeIcon)
	tt := tester(t, VBox(0).Add(lb, lv))
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 40 {
			var a, b *EmptyStateWidget // one state a list: a widget shows in one place
			if i%2 == 0 {
				a, b = redState(), redState()
			}
			lb.SetEmptyState(a)
			lv.SetEmptyState(b)
		}
	}()
	go func() {
		defer wg.Done()
		for i := range 40 {
			k := fmt.Sprint(i)
			lb.AddItem(litem{k, k})
			lv.AddRow(vitem{id: k, name: k})
			lb.RemoveItems(k)
			lv.DeleteRows(k)
		}
	}()
	for range 40 {
		tt.Frame()
	}
	wg.Wait()
	lb.SetEmptyState(redState())
	tt.Frame()
	if !tt.HasText(listEmptyTitle) {
		t.Fatalf("after the goroutines, the empty list box shows %q", tt.Texts())
	}
}

// The rows of TestListEmptyStateFrameAllocs that wait on ListView.
func TestListEmptyStateFrameAllocsUnported(t *testing.T) {
	calmOff()
	mk := func(c Control) *ui.Tester {
		tt := ui.NewTester(content(c), 800, 600)
		for range 10 {
			tt.Frame()
		}
		return tt
	}
	for name, pair := range map[string][2]Control{
		"LargeIcon": {emptyView().SetView(ViewLargeIcon), emptyView().SetView(ViewLargeIcon).SetEmptyState(redState())},
	} {
		plain, with := mk(pair[0]), mk(pair[1])
		p, w := allocrun.Least(30, plain.Frame), allocrun.Least(30, with.Frame)
		t.Logf("%s: %v allocations a frame without the state, %v with", name, p, w)
		if w > p {
			t.Errorf("%s: a frame at rest with the empty state allocates %v, without %v", name, w, p)
		}
	}
}

// Case 5: in Details the state sits under the header row, as the grid's: its
// top is the header's bottom + 1, and the headers stay.
func TestListViewDetailsEmptyStateUnderTheHeaders(t *testing.T) {
	calmOff()
	lv := emptyView().SetEmptyState(redState()).SetSize(400, 300)
	tt := tester(t, VBox(0).Add(lv).Padding(20))
	if !tt.HasText(listEmptyTitle) || !tt.HasText("Name") || !tt.HasText("Kind") {
		t.Fatalf("an empty Details view shows %q, want the headers and the empty state", tt.Texts())
	}
	head := nodeOf(t, tt, ui.RoleColumnHeader, "Name").Bounds
	if red := redBox(t, tt); !approx(red.Y, head.Y+head.H+1) {
		t.Errorf("the empty state's top is %v, the header's bottom %v: want it 1 under", red.Y, head.Y+head.H)
	}
}

// Case 6: in an icon view the state covers the whole item area, from the
// list's top.
func TestListViewIconEmptyStateCoversTheGrid(t *testing.T) {
	calmOff()
	for _, m := range allModes[1:] {
		t.Run(m.name, func(t *testing.T) {
			lv := emptyView().SetView(m.mode).SetEmptyState(redState()).SetSize(400, 300)
			tt := tester(t, VBox(0).Add(lv).Padding(20))
			if red, grid := redBox(t, tt), listBox(t, tt); !sameBox(red, grid) {
				t.Errorf("the empty state's box is %v, the grid's %v: want the same within 1 DIP", red, grid)
			}
		})
	}
}

// Case 7: switched from Details to each icon view and back with no rows, the
// state shows in each, once.
func TestListViewEmptyStateAcrossViews(t *testing.T) {
	calmOff()
	lv := emptyView().SetEmptyState(redState()).Expand()
	tt := tester(t, lv)
	for _, m := range append(allModes, allModes[0]) {
		lv.SetView(m.mode)
		tt.Frame()
		if n := titles(tt); n != 1 {
			t.Errorf("%s: the empty state's title shows %d times, want once (%q)", m.name, n, tt.Texts())
		}
	}
}

// Case 8: rows take the state away in every view; deleting them all brings it
// back, and nil removes it.
func TestListViewEmptyStateGoesWithRows(t *testing.T) {
	calmOff()
	for _, m := range allModes {
		t.Run(m.name, func(t *testing.T) {
			lv := newView().SetView(m.mode).SetEmptyState(redState()).Expand()
			tt := tester(t, lv)
			if tt.HasText(listEmptyTitle) {
				t.Fatal("the empty state shows over rows")
			}
			click(t, tt, "Banana")
			lv.DeleteRows("a", "b", "c", "d")
			tt.Frame()
			if !tt.HasText(listEmptyTitle) {
				t.Fatalf("a list view whose rows were all deleted shows %q, want its empty state", tt.Texts())
			}
			// The view's element stays where it is, rows or not: it keeps the
			// focus as the state comes and goes.
			if !focusInList(tt) {
				t.Error("the view lost the focus as its empty state came")
			}
			lv.SetRows(fruits)
			tt.Frame()
			if !focusInList(tt) {
				t.Error("the view lost the focus as its empty state went")
			}
			lv.Clear()
			tt.Frame()
			lv.SetEmptyState(nil)
			tt.Frame()
			if tt.HasText(listEmptyTitle) {
				t.Fatal("SetEmptyState(nil) still draws it")
			}
		})
	}
}

// Review Focus 3: a ListView with groups and no rows draws no group header
// under the state, in every view.
func TestListViewGroupsEmptyState(t *testing.T) {
	calmOff()
	for _, m := range allModes {
		t.Run(m.name, func(t *testing.T) {
			lv := newView().SetGroupBy(func(v *vitem) string { return v.kind }).SetView(m.mode).SetEmptyState(redState()).Expand()
			tt := tester(t, lv)
			lv.Clear()
			tt.Frame()
			if !tt.HasText(listEmptyTitle) {
				t.Fatalf("an empty grouped view shows %q, want its empty state", tt.Texts())
			}
			for _, s := range tt.Texts() {
				if strings.Contains(s, "(") {
					t.Errorf("a group header %q shows with no rows", s)
				}
			}
		})
	}
}

// Finding 2: a ListView's icon grid keeps its box after SetEmptyState(nil), as
// a ListBox does: the grid does not move, and keeps the focus.
func TestListViewEmptyStateNilKeepsTheGridsBox(t *testing.T) {
	calmOff()
	for _, m := range allModes[1:] {
		t.Run(m.name, func(t *testing.T) {
			lv := newView().SetView(m.mode).SetEmptyState(redState()).Expand()
			tt := tester(t, lv)
			click(t, tt, "Banana")
			lv.SetEmptyState(nil)
			tt.Frame()
			if !focusInList(tt) {
				t.Fatal("the view lost the focus at SetEmptyState(nil): its grid moved out of its box")
			}
		})
	}
}
