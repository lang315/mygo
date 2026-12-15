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

func TestRowVersionTreeView(t *testing.T) {
	tv := fileTree()
	tt := tester(t, tv)
	// A, A1, A2 and B show, and B1 once B is open.
	tv.Expand("A", "B")
	tt.Frame()
	rows := tv.state.Rows()
	version := func() []uint64 {
		v := make([]uint64, rows)
		for i := range v {
			v[i] = tv.state.RowVersion(tv.state.Item(i))
		}
		return v
	}
	before := version()
	tv.UpdateNode("A1", func(n *tnode) { n.name = "Alpha uno" })
	tt.Frame()
	after := version()
	if got := changed(before, after); len(got) != 1 || tv.state.Item(got[0]).k != "A1" {
		t.Errorf("UpdateNode(A1): the rows %v changed their version", got)
	}
	before = after
	tv.SetImage(func(*tnode) *ui.Bitmap { return nil })
	tt.Frame()
	after = version()
	if got := changed(before, after); len(got) != rows {
		t.Errorf("SetImage: %d of %d rows changed their version", len(got), rows)
	}
}

// versionsOf returns RowVersion of rows 0 to n-1 of a built control's list.
func versionsOf(s *ui.ListState, n int) []uint64 {
	v := make([]uint64, n)
	for i := range v {
		v[i] = s.RowVersion(i)
	}
	return v
}
