package widget

import "github.com/egoist/mygo/style"

// CellFormat is how a grid cell is styled by its row's data.
type CellFormat struct {
	Status Status      // the status family's Subtle fill and Text color; StatusNone for none
	Fill   style.Color // overrides Status's fill; zero keeps it
	Text   style.Color // overrides Status's text; zero keeps it
	Bold   bool
}

// over returns f with the fields it leaves zero taken from under: a column's
// format over its row's.
func (f CellFormat) over(under CellFormat) CellFormat {
	if f.Status == StatusNone {
		f.Status = under.Status
	}
	if f.Fill == (style.Color{}) {
		f.Fill = under.Fill
	}
	if f.Text == (style.Color{}) {
		f.Text = under.Text
	}
	f.Bold = f.Bold || under.Bold
	return f
}
