package widget

import (
	"maps"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// changed returns which of two versions differ.
func changed(before, after []uint64) (rows []int) {
	for i := range before {
		if before[i] != after[i] {
			rows = append(rows, i)
		}
	}
	return rows
}

// wantChanged fails unless exactly the rows want changed their version.
func wantChanged(t *testing.T, what string, before, after []uint64, want ...int) {
	t.Helper()
	if got := changed(before, after); !slices.Equal(got, want) {
		t.Errorf("%s: the rows %v changed their version, want %v", what, got, want)
	}
}

// Every way to change what a row shows changes the versions of the rows it
// changes, and of no other: a table keeps the others, built as they were.
func TestRowVersionRowSource(t *testing.T) {
	src := NewRowSource(acctKey)
	src.SetRows([]acct{{1, "ann", 1}, {2, "bob", 2}, {3, "cat", 3}})
	v1, v2, v3 := src.Version(1), src.Version(2), src.Version(3)
	if v1 == 0 || v1 == v2 || v2 == v3 {
		t.Fatalf("versions %d %d %d: each row has its own", v1, v2, v3)
	}
	src.UpdateRow(2, func(a *acct) { a.name = "zed" })
	if src.Version(1) != v1 || src.Version(3) != v3 || src.Version(2) == v2 {
		t.Errorf("UpdateRow(2): versions %d %d %d, were %d %d %d", src.Version(1), src.Version(2), src.Version(3), v1, v2, v3)
	}
	v2 = src.Version(2)
	src.AddRows([]acct{{3, "cat!", 3}, {4, "dan", 4}})
	if src.Version(1) != v1 || src.Version(2) != v2 || src.Version(3) == v3 || src.Version(4) == 0 {
		t.Errorf("AddRows (3 again, 4 new): versions %d %d %d %d", src.Version(1), src.Version(2), src.Version(3), src.Version(4))
	}
	v3 = src.Version(3)
	src.DeleteRows(1)
	if src.Version(1) != 0 || src.Version(2) != v2 {
		t.Errorf("DeleteRows(1): versions %d %d, want 0 and %d", src.Version(1), src.Version(2), v2)
	}
	src.SetRows([]acct{{2, "bob", 2}, {3, "cat", 3}})
	if src.Version(2) == v2 || src.Version(3) == v3 {
		t.Errorf("SetRows: the rows kept their versions %d %d", src.Version(2), src.Version(3))
	}
}

func TestRowVersionDataGridView(t *testing.T) {
	tb := testTable(acct{1, "ann", 1}, acct{2, "bob", 2}, acct{3, "cat", 3})
	tt := tester(t, tb)
	versions := func() []uint64 {
		mu.Lock()
		defer mu.Unlock()
		v := make([]uint64, 3)
		for i := range v {
			v[i] = tb.frame.lines[lineKey[int]{k: i + 1}].ver
		}
		return v
	}
	before := versions()
	if slices.Contains(before, 0) {
		t.Fatalf("versions %v: a row of data has one", before)
	}
	tb.UpdateRow(2, func(a *acct) { a.name = "zed" })
	tt.Frame()
	after := versions()
	wantChanged(t, "UpdateRow(2)", before, after, 1)
	before = after
	tb.AddRow(acct{3, "cat!", 3})
	tt.Frame()
	after = versions()
	wantChanged(t, "AddRow of an existing key", before, after, 2)
	// Another column makes every row again.
	lines := maps.Clone(tb.frame.lines)
	tb.IndexColumn()
	tt.Frame()
	for k, ln := range tb.frame.lines {
		if lines[k] == ln {
			t.Errorf("IndexColumn: the row %v is the one made before it", k)
		}
	}
	if len(tb.frame.lines) != 3 {
		t.Errorf("IndexColumn: %d rows made, want 3", len(tb.frame.lines))
	}
}

func TestRowVersionTreeView(t *testing.T) {
	tv := fileTree()
	tt := tester(t, tv)
	// A, A1, A2 and B show, and B1 once B is open.
	tv.Expand("A", "B")
	tt.Frame()
	shown := treeShown(tv)
	rows := len(shown)
	version := func() []uint64 {
		v := make([]uint64, rows)
		for i := range v {
			v[i] = treeVersion(tv, shown[i])
		}
		return v
	}
	before := version()
	tv.UpdateNode("A1", func(n *tnode) { n.name = "Alpha uno" })
	tt.Frame()
	after := version()
	if got := changed(before, after); len(got) != 1 || shown[got[0]].k != "A1" {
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

func TestRowVersionListView(t *testing.T) {
	lv := newView()
	tt := tester(t, lv)
	versions := func() []uint64 {
		mu.Lock()
		defer mu.Unlock()
		v := make([]uint64, 4)
		for i, k := range []string{"a", "b", "c", "d"} {
			v[i] = lv.t.frame.lines[lineKey[string]{k: k}].ver
		}
		return v
	}
	before := versions()
	lv.UpdateRow("c", func(v *vitem) { v.name = "Cherries" })
	tt.Frame()
	after := versions()
	wantChanged(t, "UpdateRow(c)", before, after, 2)
	before = after
	lv.SetImage(func(*vitem) *ui.Bitmap { return nil })
	tt.Frame()
	after = versions()
	wantChanged(t, "SetImage", before, after, 0, 1, 2, 3)
}
