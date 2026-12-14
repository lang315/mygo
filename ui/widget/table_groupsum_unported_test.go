//go:build widget_unported

package widget

import (
	"testing"
)

// A ListView's Details groups show the totals too, as its grid's.
func TestGroupSummaryListViewDetails(t *testing.T) {
	var n gsCalls
	lv := ListView(func(r *gsRow) int { return r.ID }, gsSumCols(&n)...).SetRows(gsRows()).
		SetGroupBy(func(r *gsRow) string { return r.Kind })
	tt := profTester(lv)
	tt.Frame()
	wantTotal(t, tt, "Doc (3)", "Size", "60")
}
