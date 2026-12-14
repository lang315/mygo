package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRowVersionListBox(t *testing.T) {
	lb := fruitBox()
	tt := tester(t, lb)
	before := itemVersions(lb, 4)
	lb.UpdateItem("b", func(i *litem) { i.name = "Blueberry" })
	tt.Frame()
	after := itemVersions(lb, 4)
	wantChanged(t, "UpdateItem(b)", before, after, 1)
	before = after
	lb.AddItems([]litem{{"c", "Cherry!"}})
	tt.Frame()
	after = itemVersions(lb, 4)
	wantChanged(t, "AddItems of an existing key", before, after, 2)
	before = after
	lb.SetImage(func(*litem) *ui.Bitmap { return nil })
	tt.Frame()
	after = itemVersions(lb, 4)
	wantChanged(t, "SetImage", before, after, 0, 1, 2, 3)
	before = after
	lb.SetItems(fruit)
	tt.Frame()
	after = itemVersions(lb, 4)
	wantChanged(t, "SetItems", before, after, 0, 1, 2, 3)
}

// A check box shows whether the item is checked: checking one changes its row.
func TestRowVersionCheckedListBox(t *testing.T) {
	lb := newChecked().SetItems(fruit)
	tt := tester(t, lb)
	before := itemVersions(lb, 4)
	lb.SetChecked([]string{"c"}, true)
	tt.Frame()
	after := itemVersions(lb, 4)
	wantChanged(t, "SetChecked(c)", before, after, 2)
}

// itemVersions returns the versions of what the window shows of items 0 to n-1
// of lb: of their rows, what those are made of, and whether they are checked.
func itemVersions(lb *ListBoxWidget[litem, string], n int) []uint64 {
	v := make([]uint64, n)
	for i := range v {
		ln := lb.frame.lines[lb.frame.keyOf(i)]
		place := 0
		if ln.checked != nil && ln.checked.Peek() {
			place = 1
		}
		v[i] = versionOf(ln.ver, uint64(lb.made), place)
	}
	return v
}
