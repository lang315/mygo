// Command groupsum is a small app with a DataGridView whose groups have
// totals and do not fold, or do with the tag gridfold:
// TestGroupTotalsLinkNoFolding builds both and looks for the folding in their
// symbols.
package main

import (
	"iter"
	"log"

	"github.com/egoist/mygo/ui/widget"
)

type row struct {
	id   int
	name string
}

// fold makes the grid's groups fold, with the tag gridfold.
var fold = func(*widget.DataGridViewWidget[row, int]) {}

func main() {
	err := widget.Run("groupsum", func(w *widget.Form) {
		grid := widget.DataGridView(func(r *row) int { return r.id },
			widget.Column[row]{Title: "Name", Text: func(r *row) string { return r.name },
				GroupSummary: func(iter.Seq[*row]) string { return "total" }},
		).SetGroupBy(func(r *row) string { return r.name }).SetRows([]row{{1, "a"}})
		fold(grid)
		w.SetContent(grid)
	})
	if err != nil {
		log.Fatal(err)
	}
}
