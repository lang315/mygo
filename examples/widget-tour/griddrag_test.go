package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// dragText drags the text from onto the text to, letting go just above its
// bottom edge.
func dragText(t *testing.T, tt *widget.Tester, from, to string) {
	t.Helper()
	a, ok := tt.Tester.Find(from)
	b, ok2 := tt.Tester.Find(to)
	if !ok || !ok2 {
		t.Fatalf("no %q or %q in %q", from, to, tt.Texts())
	}
	p0, p1 := a.Center(), ui.Point{X: b.X + b.W/2, Y: b.Y + b.H - 1}
	tt.Press(p0, 0)
	for i := 1; i <= 4; i++ {
		f := float32(i) / 4
		tt.MoveTo(ui.Point{X: p0.X + (p1.X-p0.X)*f, Y: p0.Y + (p1.Y-p0.Y)*f})
	}
	tt.Release(p1)
	settle(tt)
	settle(tt)
}

// The table's rows reorder with Reorder rows on, and drag out onto the bin
// with Drag rows out on.
func TestTourTableDragsRows(t *testing.T) {
	tt := tourTableTab(t)
	if err := tt.Click("Reorder rows"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	dragText(t, tt, "acct000000", "acct000002")
	texts := tt.Texts()
	at := func(s string) int { return slices.Index(texts, s) }
	if a, b, c := at("acct000001"), at("acct000002"), at("acct000000"); !(a >= 0 && a < b && b < c) {
		t.Fatalf("want acct000001, acct000002, acct000000 in that order: %q", texts)
	}
	if !tt.HasText("Rows moved") {
		t.Fatalf("OnRowsReordered not shown; texts %q", tt.Texts())
	}
	if err := tt.Click("Drag rows out"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	dragText(t, tt, "acct000001", "Drop rows here")
	if !tt.HasText("Dropped 1 rows") {
		t.Fatalf("the bin got no rows; texts %q", tt.Texts())
	}
}
