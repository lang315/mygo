package widget

// The findings of review 3g: each test asserts what the fork does. Those the
// table shares (the colors, the menu below the rows, the groups' headers read,
// Shift-click) run on a plain DataGridView too.

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// lvItems are "Item 00".."Item nn", their kinds k0, k1, k2 by i%3.
func lvItems(n int) []vitem {
	var rows []vitem
	for i := range n {
		rows = append(rows, vitem{fmt.Sprintf("i%02d", i), fmt.Sprintf("Item %02d", i), fmt.Sprintf("k%d", i%3)})
	}
	return rows
}

func lvOf(n int, m ViewMode) *ListViewWidget[vitem, string] {
	return newView().SetRows(lvItems(n)).SetView(m)
}

func dgvOf(n int) *DataGridViewWidget[vitem, string] {
	return DataGridView(func(v *vitem) string { return v.id },
		Column[vitem]{Title: "Name", Text: func(v *vitem) string { return v.name }, Width: 200},
		Column[vitem]{Title: "Kind", Text: func(v *vitem) string { return v.kind }, Width: 100}).SetRows(lvItems(n))
}

// largestOf returns the largest node on screen named name.
func largestOf(tt *ui.Tester, name string) (ui.Rect, bool) {
	var best ui.Rect
	ok := false
	for _, a := range tt.AccessAll() {
		if a.Name != name || a.Bounds.H == 0 {
			continue
		}
		if !ok || a.Bounds.W*a.Bounds.H > best.W*best.H {
			best, ok = a.Bounds, true
		}
	}
	return best, ok
}

// smallestOf returns the smallest node on screen named name: a title's text.
func smallestOf(tt *ui.Tester, name string) (ui.Rect, bool) {
	var best ui.Rect
	ok := false
	for _, a := range tt.AccessAll() {
		if a.Name != name || a.Bounds.H == 0 {
			continue
		}
		if !ok || a.Bounds.W*a.Bounds.H < best.W*best.H {
			best, ok = a.Bounds, true
		}
	}
	return best, ok
}

// clickItem clicks the item named name with mods: its middle, or near the
// left of a row of Details.
func clickItem(t *testing.T, tt *ui.Tester, name string, mods ui.Modifiers) {
	t.Helper()
	b, ok := largestOf(tt, name)
	if !ok {
		t.Fatalf("no item %q", name)
	}
	x, y := b.X+b.W/2, b.Y+b.H/2
	if b.W > 300 {
		x = b.X + 60
	}
	pressAt(tt, mods, x, y)
}

func pixelAt(tt *ui.Tester, x, y float32) string {
	p := tt.Image().RGBAAt(int(x), int(y))
	return fmt.Sprintf("%02x%02x%02x", p.R, p.G, p.B)
}

// itemColor samples the item named name inside its left edge.
func itemColor(tt *ui.Tester, name string) string {
	tt.Frame()
	tt.Frame()
	b, ok := largestOf(tt, name)
	if !ok {
		return "none"
	}
	return pixelAt(tt, b.X+3, b.Y+b.H/2)
}

// firstShown returns the number of the first item wholly on screen.
func firstShown(tt *ui.Tester) int {
	for _, a := range tt.AccessAll() {
		var n int
		if a.Bounds.H > 20 && a.Bounds.Y >= 0 && a.Bounds.Y+a.Bounds.H <= 600 {
			if _, err := fmt.Sscanf(a.Name, "Item %d", &n); err == nil {
				return n
			}
		}
	}
	return -1
}

// 7. Hiding the first column in Details does not change the text of the icons.
func TestListViewIconsShowTheFirstColumnHiddenOrNot(t *testing.T) {
	for _, m := range allModes[1:] {
		lv := lvOf(3, m.mode).CheckBoxes()
		lv.Details().SetColumnVisible("Name", false)
		tt := tester(t, lv)
		tt.Frame()
		if !shows(tt, "Item 01") {
			t.Errorf("%s with Name hidden in Details shows %q; want the Name texts", m.name, tt.Texts())
		}
		if _, ok := largestOf(tt, "Check Item 01"); !ok {
			t.Errorf("%s with Name hidden in Details: no box named Check Item 01", m.name)
		}
		if a, ok := tt.AccessByRole(ui.RoleListItem, "Item 01"); !ok || a.Bounds.H < 20 {
			t.Errorf("%s with Name hidden in Details: no item named Item 01", m.name)
		}
	}
}

// 8. The group headers of the icon views are a line high, their title at the
// left, as the fork's.
func TestListViewIconHeadersAreALineHigh(t *testing.T) {
	for _, m := range allModes[1:] {
		lv := lvOf(6, m.mode).SetGroupBy(kindOf)
		tt := tester(t, lv)
		tt.Frame()
		h, _ := largestOf(tt, "k1 (2)")
		if h.H > 24 {
			t.Errorf("%s: the header k1 (2) is %.0f high", m.name, h.H)
		}
		if b, ok := smallestOf(tt, "k1 (2)"); !ok || b.X > 40 {
			t.Errorf("%s: the title k1 (2) starts at %.0f; want it at the left", m.name, b.X)
		}
	}
}

// 3. Under the calm skin the chosen row of Details, or of a DataGridView, is
// the theme's gray while the list has no focus, the skin's color with it, dark
// in the dark theme, as the fork's.
func TestCalmTableChosenRowFollowsTheFocusAndTheTheme(t *testing.T) {
	useCalm(t, true)
	t.Cleanup(func() { useCalm(t, false) })
	for _, view := range []struct {
		name string
		make func() Control
	}{
		{"ListView", func() Control { return lvOf(10, ViewDetails).SetSelected("i02") }},
		{"DataGridView", func() Control { return dgvOf(10).SetSelected("i02") }},
	} {
		other := TextBox().SetAccessibleName("other")
		tt := tester(t, VBox(4).Add(other, view.make()))
		never := itemColor(tt, "Item 02")
		clickItem(t, tt, "Item 02", 0)
		focused := itemColor(tt, "Item 02")
		tt.SetDark(true)
		dark := itemColor(tt, "Item 02")
		o, _ := largestOf(tt, "other")
		clickPoint(tt, o.X+5, o.Y+o.H/2)
		darkOther := itemColor(tt, "Item 02")
		tt.SetDark(false)
		if never != "dfe3e9" || focused != "d6e5f8" || dark != "252f3c" || darkOther != "343a42" {
			t.Errorf("%s: chosen never focused %s, focused %s, dark %s, dark unfocused %s; want the fork's dfe3e9, d6e5f8, 252f3c, 343a42",
				view.name, never, focused, dark, darkOther)
		}
	}
}

// 4. Under the calm skin the icon views choose in the skin's color, as
// Details does with the focus, and keep it without, as the fork's.
func TestCalmListViewIconsChooseInTheSkinsColor(t *testing.T) {
	useCalm(t, true)
	t.Cleanup(func() { useCalm(t, false) })
	for _, m := range allModes[1:] {
		other := TextBox().SetAccessibleName("other")
		lv := lvOf(10, m.mode).SetSelected("i02")
		tt := tester(t, VBox(4).Add(other, lv))
		never := itemColor(tt, "Item 02")
		clickItem(t, tt, "Item 02", 0)
		focused := itemColor(tt, "Item 02")
		tt.SetDark(true)
		dark := itemColor(tt, "Item 02")
		tt.SetDark(false)
		if never != "d6e5f8" || focused != "d6e5f8" || dark != "252f3c" {
			t.Errorf("%s: chosen never focused %s, focused %s, dark %s; want the skin's d6e5f8, d6e5f8, 252f3c", m.name, never, focused, dark)
		}
	}
}

// 10. With the window inactive, a list that had the focus keeps its chosen
// rows in the focused color, as the fork's: gray is for a list without the
// focus alone.
func TestInactiveWindowKeepsTheChoicesColor(t *testing.T) {
	type list struct {
		name   string
		make   func() Control
		chosen string
	}
	lists := []list{
		{"DataGridView", func() Control { return dgvOf(10) }, "Item 02"},
		{"ListBox", func() Control {
			return newListBox().SetItems([]litem{{"a", "Item 01"}, {"b", "Item 02"}})
		}, "Item 02"},
		{"CheckedListBox", func() Control {
			return newChecked().SetItems([]litem{{"a", "Item 01"}, {"b", "Item 02"}})
		}, "Item 02"},
		{"TreeView", func() Control { return fiveRoots(false) }, "Root 2"},
		{"TreeView columns", func() Control { return fiveRoots(true) }, "Root 2"},
	}
	for _, m := range allModes {
		lists = append(lists, list{"ListView " + m.name, func() Control { return lvOf(10, m.mode) }, "Item 02"})
	}
	for _, calm := range []bool{false, true} {
		useCalm(t, calm)
		for _, l := range lists {
			tt := tester(t, l.make())
			clickItem(t, tt, l.chosen, 0)
			active := itemColor(tt, l.chosen)
			tt.SetFocused(false)
			if got := itemColor(tt, l.chosen); got != active {
				t.Errorf("calm=%v %s: the window inactive, the chosen row is %s; want %s, as with the window active", calm, l.name, got, active)
			}
			tt.SetFocused(true)
			if got := itemColor(tt, l.chosen); got != active {
				t.Errorf("calm=%v %s: the window active again, the chosen row is %s; want %s", calm, l.name, got, active)
			}
		}
	}
	useCalm(t, false)
}

// 9. Shift-click replaces the choice with the rows from the pivot (the last
// Cmd-clicked) to the row clicked: on macOS too, where Finder keeps the rest.
func TestShiftClickChoosesFromThePivotAlone(t *testing.T) {
	views := []struct {
		name string
		make func() (Control, func() []string)
	}{{"DataGridView", func() (Control, func() []string) { g := dgvOf(20); return g, g.Selected }}}
	for _, m := range allModes {
		views = append(views, struct {
			name string
			make func() (Control, func() []string)
		}{"ListView " + m.name, func() (Control, func() []string) { lv := lvOf(20, m.mode); return lv, lv.Selected }})
	}
	for _, v := range views {
		c, chosen := v.make()
		tt := tester(t, c)
		clickItem(t, tt, "Item 01", 0)
		clickItem(t, tt, "Item 05", ui.Cmd)
		tt.Advance(2e9)
		clickItem(t, tt, "Item 08", ui.Shift)
		if got := fmt.Sprint(chosen()); got != "[i05 i06 i07 i08]" {
			t.Errorf("%s: click 01, Cmd-click 05, Shift-click 08: chose %s; want [i05 i06 i07 i08]", v.name, got)
		}
	}
}

// 6. With groups, assistive technology reads the first group's header before
// its rows.
func TestGroupsFirstHeaderIsReadFirst(t *testing.T) {
	for _, v := range []struct {
		name string
		c    Control
	}{{"ListView", lvOf(12, ViewDetails).SetGroupBy(kindOf)}, {"DataGridView", dgvOf(12).SetGroupBy(kindOf)}} {
		tt := tester(t, v.c)
		tt.Frame()
		var names []string
		for _, a := range tt.AccessAll() {
			if a.PosInSet > 0 && a.Bounds.H > 0 {
				names = append(names, a.Name)
			}
		}
		if len(names) == 0 || names[0] != "k0 (4)" {
			t.Errorf("%s: the rows in the order read: %q; want k0 (4) first", v.name, names)
		}
	}
}

// 5. A right-click below the rows opens the menu of the rows chosen.
func TestRightClickBelowTheRowsOpensTheChoicesMenu(t *testing.T) {
	type view struct {
		name string
		make func(menu func([]string) []MenuItem) Control
	}
	views := []view{{"DataGridView", func(menu func([]string) []MenuItem) Control { return dgvOf(5).ContextMenuFunc(menu) }}}
	for _, m := range allModes {
		views = append(views, view{"ListView " + m.name, func(menu func([]string) []MenuItem) Control {
			return lvOf(5, m.mode).ContextMenuFunc(menu)
		}})
	}
	for _, v := range views {
		called := 0
		tt := tester(t, v.make(func(ks []string) []MenuItem {
			called++
			return []MenuItem{{Text: fmt.Sprint("For ", ks)}}
		}))
		clickItem(t, tt, "Item 01", 0)
		tt.Advance(2e9)
		tt.RightClickAt(point(700, 500))
		tt.Frame()
		<-posted()
		tt.Frame()
		if called != 1 || fmt.Sprint(tt.Menu()) != "[For [i01]]" {
			t.Errorf("%s: right-click below the rows: menu %q, ContextMenuFunc ran %d times; want For [i01]", v.name, tt.Menu(), called)
		}
	}
}

// 1. A view scrolled, then another view, then back: the first view is where
// it was.
func TestListViewEachViewKeepsItsScroll(t *testing.T) {
	for _, from := range allModes {
		for _, to := range allModes {
			if from == to {
				continue
			}
			lv := lvOf(200, from.mode)
			tt := tester(t, lv)
			for range 5 {
				tt.Scroll(point(400, 300), 0, 200)
				tt.Frame()
			}
			was := firstShown(tt)
			lv.SetView(to.mode)
			tt.Frame()
			tt.Frame()
			lv.SetView(from.mode)
			tt.Frame()
			tt.Frame()
			if got := firstShown(tt); got < was*3/4 {
				t.Errorf("%s scrolled to %d, then %s and back: shows %d first", from.name, was, to.name, got)
			}
		}
	}
}

// 1. The icon views share one place: a view opens at the items the other
// showed first, or at the end if they are near it, as the fork's (LargeIcon
// at the end shows 161..199; SmallIcon then 136..199, List 161..176).
func TestListViewIconViewsOpenWhereTheOtherWas(t *testing.T) {
	last := func(tt *ui.Tester) bool { b, ok := largestOf(tt, "Item 199"); return ok && b.Y+b.H <= 600 }
	for _, from := range allModes[1:] {
		for _, to := range allModes[1:] {
			if from == to {
				continue
			}
			for _, end := range []bool{false, true} {
				lv := lvOf(200, from.mode)
				tt := tester(t, lv)
				clickItem(t, tt, "Item 03", 0)
				if end {
					tt.Key(0, ui.KeyEnd)
				} else {
					for range 5 {
						tt.Scroll(point(400, 300), 0, 200)
					}
				}
				tt.Frame()
				was := firstShown(tt)
				lv.SetView(to.mode)
				tt.Frame()
				tt.Frame()
				got := firstShown(tt)
				if got > was || got < was-14 && !(end && last(tt)) {
					t.Errorf("%s showing %d first (at the end %v), then %s: shows %d first", from.name, was, end, to.name, got)
				}
			}
		}
	}
}

// 2. SetView or SetGroupBy from a goroutine, then at once Down: Down moves by
// a row of the view that shows, as it does a frame later.
func TestListViewKeyRightAfterARemakingSetter(t *testing.T) {
	cases := []struct {
		name   string
		start  ViewMode
		setter func(lv *ListViewWidget[vitem, string])
	}{
		{"Details, SetView(LargeIcon)", ViewDetails, func(lv *ListViewWidget[vitem, string]) { lv.SetView(ViewLargeIcon) }},
		{"Details, SetView(SmallIcon)", ViewDetails, func(lv *ListViewWidget[vitem, string]) { lv.SetView(ViewSmallIcon) }},
		{"LargeIcon, SetView(SmallIcon)", ViewLargeIcon, func(lv *ListViewWidget[vitem, string]) { lv.SetView(ViewSmallIcon) }},
		{"List, SetView(LargeIcon)", ViewList, func(lv *ListViewWidget[vitem, string]) { lv.SetView(ViewLargeIcon) }},
		{"LargeIcon, SetGroupBy", ViewLargeIcon, func(lv *ListViewWidget[vitem, string]) { lv.SetGroupBy(kindOf) }},
		{"SmallIcon, SetGroupBy", ViewSmallIcon, func(lv *ListViewWidget[vitem, string]) { lv.SetGroupBy(kindOf) }},
	}
	for _, c := range cases {
		run := func(frame bool) string {
			lv := lvOf(40, c.start)
			tt := tester(t, lv)
			clickItem(t, tt, "Item 03", 0)
			runAway(func() { c.setter(lv) })
			if frame {
				tt.Frame()
				tt.Frame()
			}
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			return fmt.Sprint(lv.Selected())
		}
		if want, got := run(true), run(false); got != want {
			t.Errorf("%s from a goroutine, then Down at once: chose %v; a frame later Down chooses %v", c.name, got, want)
		}
	}
}
