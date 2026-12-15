//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRowVersionListView(t *testing.T) {
	lv := newView()
	tt := tester(t, lv)
	before := versionsOf(&lv.Details().list, 4)
	lv.UpdateRow("c", func(v *vitem) { v.name = "Cherries" })
	tt.Frame()
	after := versionsOf(&lv.Details().list, 4)
	wantChanged(t, "UpdateRow(c)", before, after, 2)
	before = after
	lv.SetImage(func(*vitem) *ui.Bitmap { return nil })
	tt.Frame()
	after = versionsOf(&lv.Details().list, 4)
	wantChanged(t, "SetImage", before, after, 0, 1, 2, 3)
}

// versionsOf returns RowVersion of rows 0 to n-1 of a built control's list.
func versionsOf(s *ui.ListState, n int) []uint64 {
	v := make([]uint64, n)
	for i := range v {
		v[i] = s.RowVersion(i)
	}
	return v
}
