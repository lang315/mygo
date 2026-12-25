package main

import (
	"cmp"
	"errors"
	"iter"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/widget"
)

// order is a line of an order: its Total is Qty x Price.
type order struct {
	id       int
	item     string
	category string
	qty      int
	price    float64
}

func (o *order) total() float64 { return float64(o.qty) * o.price }

// number formats v as the sheet shows it, to the cent.
func number(v float64) string { return strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64) }

// parseNumber reads a number as the user types it: a comma works as the
// decimal mark. NaN and infinity are no numbers here.
func parseNumber(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
	if err == nil && (math.IsNaN(v) || math.IsInf(v, 0)) {
		err = strconv.ErrSyntax
	}
	return v, err
}

func parseQty(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err == nil && n < 0 {
		err = strconv.ErrRange
	}
	return n, err
}

func parsePrice(s string) (float64, error) {
	v, err := parseNumber(s)
	if err == nil && v < 0 {
		err = strconv.ErrRange
	}
	return v, err
}

// notBlank refuses an empty text, naming the column.
func notBlank(name string) func(*order, string) error {
	return func(_ *order, s string) error {
		if strings.TrimSpace(s) == "" {
			return errors.New(name + " cannot be empty")
		}
		return nil
	}
}

// sheetTotal is the Total column's GroupSummary: the sum of a group's totals.
func sheetTotal(rows iter.Seq[*order]) string {
	sum := 0.0
	for o := range rows {
		sum += o.total()
	}
	return number(sum)
}

// sheet is a DataGridView used as a spreadsheet: type in a cell, paste from
// Excel, drag the corner to fill, take it back with Undo, filter a number
// from one value to another, fold the groups.
func sheet() widget.Control {
	page, _ := sheetPage()
	return page
}

// sheetPage returns the page and its grid, which the tests read.
func sheetPage() (widget.Control, *widget.DataGridViewWidget[order, int]) {
	rows := []order{
		{1, "Cà phê sữa đá", "Cà phê", 2, 15000},
		{2, "Cà phê đen", "Cà phê", 1, 12000},
		{3, "Bạc xỉu", "Cà phê", 2, 18000},
		{4, "Trà đào cam sả", "Trà", 5, 25000},
		{5, "Trà vải", "Trà", 6, 28000},
		{6, "Trà tắc", "Trà", 3, 20000},
		{7, "Trà sữa trân châu", "Trà", 4, 32000},
		{8, "Bánh mì thịt", "Bánh", 2, 20000},
		{9, "Bánh flan", "Bánh", 0, 15000},
		{10, "Bánh bao", "Bánh", 7, 12000},
		{11, "Sinh tố bơ", "Sinh tố", 3, 35000},
		{12, "Sinh tố xoài", "Sinh tố", 1, 30000},
		{13, "Nước cam ép", "Sinh tố", 2, 28000},
		{14, "Nước mía", "Sinh tố", 8, 10000},
	}
	// compare reads a bound as the user typed it and compares a row's number with it.
	compare := func(value func(*order) float64) func(*order, string) (int, bool) {
		return func(o *order, bound string) (int, bool) {
			v, err := parseNumber(bound)
			return cmp.Compare(value(o), v), err == nil
		}
	}
	grid := widget.DataGridView(func(o *order) int { return o.id },
		widget.Column[order]{Title: "ID", Text: func(o *order) string { return strconv.Itoa(o.id) }, Width: 60, Align: widget.End},
		widget.Column[order]{Title: "Item", Text: func(o *order) string { return o.item }, Width: 200, Filterable: true},
		widget.Column[order]{Title: "Category", Text: func(o *order) string { return o.category }, Width: 120, Filterable: true},
		widget.Column[order]{Title: "Qty", Text: func(o *order) string { return strconv.Itoa(o.qty) }, Width: 90, Align: widget.End, Filterable: true},
		widget.Column[order]{Title: "Price", Text: func(o *order) string { return number(o.price) }, Width: 110, Align: widget.End, Filterable: true},
		widget.Column[order]{Title: "Total", Text: func(o *order) string { return number(o.total()) }, Width: 120, Align: widget.End,
			GroupSummary: sheetTotal},
	).SetRows(rows).
		SelectCells().PasteCells().SetFillHandle(true).SetUndoLimit(100).
		SetFilterDropDowns(true).
		RangeFilter("Qty", compare(func(o *order) float64 { return float64(o.qty) })).
		RangeFilter("Price", compare(func(o *order) float64 { return o.price })).
		SetGroupsCollapsible(true).
		EditColumn("Item", widget.CellEditor[order]{
			Set: func(o *order, s string) { o.item = s }, Validate: notBlank("Item")}).
		EditColumn("Category", widget.CellEditor[order]{
			Set: func(o *order, s string) { o.category = s }, Validate: notBlank("Category")}).
		EditColumn("Qty", widget.CellEditor[order]{
			Set: func(o *order, s string) { o.qty, _ = parseQty(s) },
			Validate: func(_ *order, s string) error {
				if _, err := parseQty(s); err != nil {
					return errors.New("Qty must be a whole number, 0 or more")
				}
				return nil
			}}).
		EditColumn("Price", widget.CellEditor[order]{
			Set: func(o *order, s string) { o.price, _ = parsePrice(s) },
			Validate: func(_ *order, s string) error {
				if _, err := parsePrice(s); err != nil {
					return errors.New("Price must be a number, 0 or more")
				}
				return nil
			}}).
		Expand()
	undo := widget.Button("Undo").OnClick(func() { grid.Undo() })
	redo := widget.Button("Redo").OnClick(func() { grid.Redo() })
	var groups *widget.ToggleWidget
	groups = widget.Toggle("Group by category").OnChange(func() {
		if groups.Active() {
			grid.SetGroupBy(func(o *order) string { return o.category })
		} else {
			grid.SetGroupBy(nil)
		}
	})
	hint := widget.Label("Try: type with Telex, paste from Excel, drag the corner to fill, Ctrl/Cmd+Z, click a group to fold").Muted()
	return widget.VBox(8).Add(widget.HBox(8).Add(undo, redo, groups), hint).Pack(grid, true, true).Expand(), grid
}
