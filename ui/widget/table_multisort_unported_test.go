//go:build widget_unported

package widget

import (
	"iter"
	"testing"
)

// The row of totals follows a frozen column: its cell stays, and a scrolled
// column's cell starts after it.
func TestFrozenColumnSummaryStays(t *testing.T) {
	tt := tester(t, wideTable(true, func(cols []Column[person]) {
		cols[0].Summary = func(iter.Seq[*person]) string { return "total" }
		cols[2].Summary = func(iter.Seq[*person]) string { return "sum1" }
	}))
	tt.Frame()
	name := find(t, tt, "Name")
	before, after := scrollAcross(t, tt, "total", "sum1")
	if after[0].X != before[0].X {
		t.Errorf("the frozen column's total moved from %v to %v", before[0], after[0])
	}
	if after[1].X >= before[1].X {
		t.Errorf("C1's total did not scroll: %v, then %v", before[1], after[1])
	}
	if after[1].X < name.X+100 {
		t.Errorf("C1's total at %v, under the frozen Name at %v", after[1], name)
	}
}
