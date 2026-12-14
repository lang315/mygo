package ui

import "testing"

func TestTableFitColumns(t *testing.T) {
	var tb *TableElement[string, string]
	layout := NewSignalFunc(TableLayout{}, TableLayout.Equal)
	changes := 0
	tt := NewTester(func() {
		cols := []TableColumn{{Title: "A", Width: 30}, {ID: "b", Title: "B", Width: 30}}
		tb = Table([]string{"a long text, wider than its column"}, func(s string) string { return s }, cols, func(s string, _ int) { Text(s) })
		tb.Columns(layout).OnChange(func() { changes++ })
		tb.FitColumns("b", "none") // before its rows are made
	}, 600, 200)
	tt.Frame()
	w := layout.Peek().Widths
	if w["b"] < 150 || w["A"] != 0 || changes != 1 {
		t.Fatalf("fitted %v with %d changes, want b alone, wide", w, changes)
	}
	tb.FitColumns("b")
	tt.Frame()
	if changes != 1 {
		t.Errorf("fitting a column that fits ran OnChange")
	}
	tb.FitColumns("A")
	tt.Frame()
	if got := layout.Peek().Widths["A"]; got != w["b"] || changes != 2 {
		t.Errorf("A fitted to %v with %d changes, b to %v", got, changes, w["b"])
	}
}
