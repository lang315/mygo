//go:build widget_unported

package widget

import (
	"math"
	"strconv"
	"testing"
)

// The list controls not ported yet, for the tests of listframe_test.go.
func init() {
	moreListControls = unportedListControls
	id := func(s *string) string { return *s }
	chosenListBox = func() Control {
		return VBox(0).Add(ListBox(id, id).SetItems([]string{"Row 0", "Row 1"}).SetSelected("Row 0").SetSize(300, 120)).Padding(2)
	}
}

func unportedListControls(n int, st Style) map[string]func() Control {
	strs := make([]string, n)
	items := make([]vitem, n)
	nodes := make([]tnode, n)
	for i := range n {
		s := "Row " + strconv.Itoa(i)
		strs[i], items[i], nodes[i] = s, vitem{id: s, name: s}, tnode{s, s}
	}
	id := func(s *string) string { return *s }
	view := func() *ListViewWidget[vitem, string] {
		return ListView(func(v *vitem) string { return v.id },
			Column[vitem]{Title: "Name", Text: func(v *vitem) string { return v.name }, Width: 200}).SetRows(items)
	}
	boxed := func(w Control) Control { return VBox(0).Add(w).Padding(2) }
	return map[string]func() Control{
		"ListBox":            func() Control { return boxed(ListBox(id, id).SetItems(strs).SetSize(300, 120).Apply(st)) },
		"CheckedListBox":     func() Control { return boxed(CheckedListBox(id, id).SetItems(strs).SetSize(300, 120).Apply(st)) },
		"ListView":           func() Control { return boxed(view().SetSize(300, 120).Apply(st)) },
		"ListView LargeIcon": func() Control { return boxed(view().SetView(ViewLargeIcon).SetSize(300, 120).Apply(st)) },
		"ListView List":      func() Control { return boxed(view().SetView(ViewList).SetSize(300, 120).Apply(st)) },
		// The style given to the table a ListView shows its details in.
		"ListView Details()": func() Control {
			lv := view().SetSize(300, 120)
			lv.Details().Apply(st)
			return boxed(lv)
		},
		"TreeView": func() Control { return boxed(newTree().SetRoots(nodes).SetSize(300, 120).Apply(st)) },
	}
}

// A style that sets a border of 0 takes the frame off: the top edge is the
// content background.
func TestListFrameYieldsToOwnStyle(t *testing.T) {
	for _, look := range frameLooks {
		t.Run(look.name, func(t *testing.T) {
			useLook(t, look.skin)
			id := func(s *string) string { return *s }
			tt := tester(t, ListBox(id, id).SetItems([]string{"A", "B", "C"}).SetSize(300, 120).
				Apply(NewStyle().BorderWidth(0)))
			tt.SetDark(look.dark)
			tt.Frame()
			img, box := tt.Image(), listBox(t, tt)
			_, want := lookColors(look.dark)
			if got := devicePx(img, box.X+box.W/2, int(math.Round(float64(box.Y))), 1); !sameColor(got, want) {
				t.Fatalf("top edge is %v, want the content background %v", got, want)
			}
		})
	}
}

// listBoxOf is a ListBox of n rows at 300 by 120, in a box: alone in the
// window it would grow to the window's height.
func listBoxOf(n int) Control { return listControls(n, Style{})["ListBox"]() }

// scrollColumn counts the DIPs of height of the column in DIPs inside the
// right edge of w's list (the pixel that ends there) that differ from the
// content background, with the pointer away from it. A ListBox's thumb ends
// 3 DIPs inside; a table's, whose rows scroll inside its frame, 4.
func scrollColumn(t *testing.T, w Control, dark bool, in float32) int {
	t.Helper()
	tt := tester(t, w)
	tt.SetDark(dark)
	tt.Move(790, 590)
	tt.Frame()
	img, box := tt.Image(), listBox(t, tt)
	_, bg := lookColors(dark)
	x, n := box.X+box.W-in-1, 0
	for y := int(box.Y) + 2; y < int(box.Y+box.H)-2; y++ {
		if !sameColor(devicePx(img, x, y, 1), bg) {
			n++
		}
	}
	return n
}

// A ListBox whose rows overflow shows its scroll bar with the pointer away.
func TestListScrollBarShowsWhenRowsOverflow(t *testing.T) {
	for _, look := range frameLooks {
		t.Run(look.name, func(t *testing.T) {
			useLook(t, look.skin)
			if n := scrollColumn(t, listBoxOf(20), look.dark, 3); n < 20 {
				t.Fatalf("%d DIPs of the scroll bar's column differ from the row background, want at least 20", n)
			}
		})
	}
}

// A ListBox whose rows fit shows no scroll bar.
func TestListScrollBarHiddenWhenRowsFit(t *testing.T) {
	for _, look := range frameLooks {
		t.Run(look.name, func(t *testing.T) {
			useLook(t, look.skin)
			if n := scrollColumn(t, listBoxOf(3), look.dark, 3); n != 0 {
				t.Fatalf("%d DIPs of the scroll bar's column differ from the row background, want none", n)
			}
		})
	}
}
