//go:build widget_unported

package widget

import (
	"testing"
)

// The totals are of the rows the column filters and the search keep, as the
// groups are.
func TestGroupSummaryOfFilteredRows(t *testing.T) {
	var n gsCalls
	g := gsGrid(gsSumCols(&n)...)
	tt := profTester(g)
	g.SetColumnFilter("Name", ColumnFilter{Values: []string{"a.txt", "b.xls", "d.png", "f.txt"}})
	tt.Frame()
	wantTotal(t, tt, "Doc (2)", "Size", "40")
	wantTotal(t, tt, "Sheet (1)", "Size", "5")
	g.ClearFilters().Search("Name", "xls")
	tt.Frame()
	wantTotal(t, tt, "Sheet (2)", "Size", "12")
	if shows(tt, "Doc (3)") || shows(tt, "60") {
		t.Fatal("the search's hidden group shows")
	}
}

// Under a column filter, a row changed in place moves out of its group and
// into another, both totals following; one the filter then hides leaves.
func TestGroupSummaryUpdateRowUnderFilter(t *testing.T) {
	var n gsCalls
	g := gsGrid(gsSumCols(&n)...)
	tt := profTester(g)
	g.SetColumnFilter("Name", ColumnFilter{Values: []string{"a.txt", "b.xls", "c.txt", "e.xls"}})
	tt.Frame()
	wantTotal(t, tt, "Doc (2)", "Size", "30")
	wantTotal(t, tt, "Sheet (2)", "Size", "12")
	g.UpdateRow(1, func(r *gsRow) { r.Kind = "Sheet" }) // a.txt, 10
	tt.Frame()
	wantTotal(t, tt, "Doc (1)", "Size", "20")
	wantTotal(t, tt, "Sheet (3)", "Size", "22")
	g.UpdateRow(3, func(r *gsRow) { r.Name = "c.doc" }) // the filter hides it: Doc empties
	tt.Frame()
	if shows(tt, "Doc (1)") || shows(tt, "Doc (0)") {
		t.Fatalf("the emptied Doc group still shows: %q", tt.Texts())
	}
	wantTotal(t, tt, "Sheet (3)", "Size", "22")
}

// A column the chooser hides takes its totals away; the others stay under
// their headers in the next frame.
func TestGroupSummaryColumnChooserHides(t *testing.T) {
	var n gsCalls
	tt := menuTester(t, gsGrid(gsSumCols(&n)...).SetColumnChooser(true))
	if err := tt.RightClick("Name"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Kind"); err != nil {
		t.Fatal(err)
	}
	drained(t)
	tt.Frame()
	if shows(tt, "Kind") || shows(tt, "3 files") {
		t.Fatalf("Kind or its total still shows: %q", tt.Texts())
	}
	wantTotal(t, tt, "Doc (3)", "Size", "60")
	wantAligned(t, tt, "60", "10", true)
}

// BestFit narrows Kind: Size moves left, its total with it, in one frame.
func TestGroupSummaryBestFit(t *testing.T) {
	var n gsCalls
	g := gsGrid(gsSumCols(&n)...)
	tt := profTester(g)
	before := colHead(t, tt, "Kind")
	g.BestFit("Kind")
	tt.Frame()
	if after := colHead(t, tt, "Kind"); after.W == before.W {
		t.Fatalf("BestFit left Kind %v wide", after.W)
	}
	wantTotal(t, tt, "Doc (3)", "Size", "60")
	wantTotal(t, tt, "Doc (3)", "Kind", "3 files")
	wantAligned(t, tt, "60", "10", true)
	wantAligned(t, tt, "3 files", "Doc", false)
	wantSettledG(t, tt, g.groupSums, "after BestFit")
}

// A ListView's Details groups show the totals too, as its grid's.
func TestGroupSummaryListViewDetails(t *testing.T) {
	var n gsCalls
	lv := ListView(func(r *gsRow) int { return r.ID }, gsSumCols(&n)...).SetRows(gsRows()).
		SetGroupBy(func(r *gsRow) string { return r.Kind })
	tt := profTester(lv)
	tt.Frame()
	wantTotal(t, tt, "Doc (3)", "Size", "60")
}
