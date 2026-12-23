package widget

import (
	"cmp"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
)

// sizeCompare compares a fdoc's size with a bound: a negative size is a row
// with no value.
func sizeCompare(d *fdoc, bound string) (int, bool) {
	n, err := strconv.Atoi(bound)
	if err != nil || d.size < 0 {
		return 0, false
	}
	return d.size - n, true
}

func rangeGrid(rows ...fdoc) *DataGridViewWidget[fdoc, int] {
	return fdocGrid(rows...).RangeFilter("Size", sizeCompare)
}

func TestRangeFilterKeepsFromTo(t *testing.T) {
	g := rangeGrid()
	tt := tester(t, g)
	g.SetColumnFilter("Size", ColumnFilter{From: "20", To: "30"})
	fshows(t, tt, "Hannah", "bob")
	if f := g.ColumnFilter("Size"); f.From != "20" || f.To != "30" {
		t.Fatalf("ColumnFilter(Size) = %+v", f)
	}
	g.SetColumnFilter("Size", ColumnFilter{From: "20"})
	fshows(t, tt, "Hannah", "bob", "ANDY")
	g.SetColumnFilter("Size", ColumnFilter{To: "20"})
	fshows(t, tt, "ann", "Hannah")
	g.ClearFilters()
	fshows(t, tt, "ann", "Hannah", "bob", "ANDY")
}

// A bound that is no value filters nothing, and a row with no value is left
// out while a bound is set.
func TestRangeFilterBoundThatIsNoValue(t *testing.T) {
	rows := append(fdocs(), fdoc{5, "cid", "Doc", -1})
	g := rangeGrid(rows...)
	tt := tester(t, g)
	g.SetColumnFilter("Size", ColumnFilter{From: "abc"})
	fshows(t, tt, "ann", "Hannah", "bob", "ANDY", "cid")
	g.SetColumnFilter("Size", ColumnFilter{From: "abc", To: "20"})
	fshows(t, tt, "ann", "Hannah")
	g.SetColumnFilter("Size", ColumnFilter{From: "0"})
	fshows(t, tt, "ann", "Hannah", "bob", "ANDY")
}

// Whether a bound is a value is asked of the rows the grid has as they come
// and go, not of those it had when the filter was set.
func TestRangeFilterAsksTheRowsThatCome(t *testing.T) {
	g := rangeGrid().SetColumnFilter("Size", ColumnFilter{From: "20"})
	g.SetRows(nil)
	tt := tester(t, g)
	g.AddRows([]fdoc{{5, "cid", "Doc", -1}})
	fshows(t, tt, "cid")
	g.AddRows([]fdoc{{1, "ann", "Doc", 10}, {3, "bob", "Doc", 30}})
	fshows(t, tt, "bob")
	g.DeleteRows(1, 3)
	fshows(t, tt, "cid")
}

// From and To on a column without RangeFilter filter nothing, and show as no
// filter.
func TestRangeFieldsWithoutRangeFilter(t *testing.T) {
	g := rangeGrid().SetFilterDropDowns(true).SetFilterPanel(true)
	g.SetColumnFilter("Kind", ColumnFilter{From: "20", To: "30"})
	tt := NewTester(t, g, 800, 600)
	fshows(t, tt.Tester, "ann", "Hannah", "bob", "ANDY")
	if tt.Has(ByRole(ui.RoleButton).Label("Clear filters")) {
		t.Fatal("the filter panel shows for a filter that filters nothing")
	}
	if tt.Find(ByRole(ui.RoleButton).Label("Filter Kind")).Checked() {
		t.Fatal("the funnel is filled for a filter that filters nothing")
	}
}

func TestRangeFilterPanelText(t *testing.T) {
	g := fdocGrid().RangeFilter("Size", sizeCompare).SetFilterPanel(true)
	tt := tester(t, g)
	for _, c := range []struct {
		f    ColumnFilter
		want string
	}{
		{ColumnFilter{From: "10", To: "20"}, "Size from 10 to 20"},
		{ColumnFilter{From: "10"}, "Size from 10"},
		{ColumnFilter{To: "20"}, "Size to 20"},
		{ColumnFilter{Contains: "1", To: "20"}, `Size contains "1" and Size to 20`},
	} {
		g.SetColumnFilter("Size", c.f)
		tt.Frame()
		if !tt.HasText(c.want) {
			t.Fatalf("no %q in %q", c.want, tt.Texts())
		}
	}
}

// boundInvalid reports whether the drop-down's field shows an error.
func boundInvalid(t *testing.T, tt *Tester, label string) bool {
	t.Helper()
	n, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("no field %q", label)
	}
	return n.Invalid
}

// The app's compare reads the bounds, here decimals written as in Vietnamese,
// "1,5", of sizes in tenths.
func TestRangeFilterDropDown(t *testing.T) {
	cols := fdocCols()
	cols[2].Filterable = true
	var fired atomic.Int32
	g := DataGridView(func(d *fdoc) int { return d.id }, cols...).SetRows(fdocs()).Expand().
		RangeFilter("Size", func(d *fdoc, bound string) (int, bool) {
			v, err := strconv.ParseFloat(strings.Replace(bound, ",", ".", 1), 64)
			return cmp.Compare(float64(d.size)/10, v), err == nil
		}).
		SetFilterDropDowns(true).OnFilterChange(func() { fired.Add(1) })
	tt := NewTester(t, g, 800, 600)
	tt.Find(ByRole(ui.RoleButton).Label("Filter Size")).Click()
	if tt.Has(ByRole(ui.RoleTextField).Label("Contains")) {
		t.Fatal("a column with a RangeFilter has a Contains field in its drop-down")
	}
	typeIn := func(label, s string) {
		t.Helper()
		fclickNode(tt, tt.Find(ByRole(ui.RoleTextField).Label(label)))
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(s)
		tt.Settle()
	}
	typeIn("From", "1,5")
	fshows(t, tt.Tester, "Hannah", "bob", "ANDY")
	typeIn("To", "3,0")
	fshows(t, tt.Tester, "Hannah", "bob")
	if f := g.ColumnFilter("Size"); f.From != "1,5" || f.To != "3,0" {
		t.Fatalf("ColumnFilter(Size) = %+v", f)
	}
	if fired.Load() == 0 {
		t.Fatal("typing a bound did not run OnFilterChange")
	}
	if boundInvalid(t, tt, "From") || boundInvalid(t, tt, "To") {
		t.Fatal("a good bound shows an error")
	}
	typeIn("To", "x")
	fshows(t, tt.Tester, "Hannah", "bob", "ANDY")
	if boundInvalid(t, tt, "From") || !boundInvalid(t, tt, "To") {
		t.Fatal("want the error on To alone")
	}
	tt.Find(ByRole(ui.RoleButton).Label("Clear")).Click()
	fshows(t, tt.Tester, "ann", "Hannah", "bob", "ANDY")
	for _, label := range []string{"From", "To"} {
		if v := tt.Find(ByRole(ui.RoleTextField).Label(label)).Value(); v != "" || boundInvalid(t, tt, label) {
			t.Fatalf("%s holds %q or shows an error after Clear", label, v)
		}
	}
}
