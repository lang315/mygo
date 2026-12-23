package widget_test

import (
	"errors"
	"strconv"

	"github.com/egoist/mygo/ui/widget"
)

// A grid the user works in as in a spreadsheet: blocks of cells to copy, paste
// and fill, and Ctrl+Z to take it back.
func ExampleDataGridViewWidget_PasteCells() {
	type line struct {
		ID, Qty int
		Name    string
	}
	grid := widget.DataGridView(func(l *line) int { return l.ID },
		widget.Column[line]{Title: "Name", Text: func(l *line) string { return l.Name }},
		widget.Column[line]{Title: "Qty", Text: func(l *line) string { return strconv.Itoa(l.Qty) }},
	).
		EditColumn("Name", widget.CellEditor[line]{Set: func(l *line, s string) { l.Name = s }}).
		EditColumn("Qty", widget.CellEditor[line]{
			Validate: func(l *line, s string) error {
				if _, err := strconv.Atoi(s); err != nil {
					return errors.New("Qty must be a number")
				}
				return nil
			},
			Set: func(l *line, s string) { l.Qty, _ = strconv.Atoi(s) }}).
		PasteCells().SetFillHandle(true).SetUndoLimit(100)
	widget.NewForm("Lines", 640, 480).SetContent(grid)
}
