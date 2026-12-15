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
