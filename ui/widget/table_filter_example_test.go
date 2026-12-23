package widget_test

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/widget"
)

// The snippet of the column filters in docs/ui/widget.md, which must compile.
func ExampleDataGridViewWidget_SetColumnFilter() {
	type Doc struct {
		ID         int
		Name, Kind string
	}
	key := func(d *Doc) int { return d.ID }
	name := widget.Column[Doc]{Title: "Name", Text: func(d *Doc) string { return d.Name }, Sortable: true, Filterable: true}
	kind := widget.Column[Doc]{Title: "Kind", Text: func(d *Doc) string { return d.Kind }, Filterable: true}
	save := func(f widget.ColumnFilter) { fmt.Println(f.Values) }

	var t *widget.DataGridViewWidget[Doc, int]
	t = widget.DataGridView(key, name, kind).
		SetFilterDropDowns(true). // a funnel in each Filterable header
		SetAutoFilterRow(true).   // a field under each Filterable title
		SetFilterPanel(true).     // the filters as text under the table, while any is set
		SetColumnFilter("Kind", widget.ColumnFilter{Values: []string{"Doc", "Sheet"}}).
		OnFilterChange(func() { save(t.ColumnFilter("Kind")) }) // the user's changes only
}

// The snippet of the range filter in docs/ui/widget.md, which must compile.
func ExampleDataGridViewWidget_RangeFilter() {
	type Item struct {
		ID  int
		Qty float64
	}
	key := func(it *Item) int { return it.ID }
	qty := widget.Column[Item]{Title: "Qty", Text: func(it *Item) string { return fmt.Sprint(it.Qty) }, Filterable: true}

	widget.DataGridView(key, qty).
		SetFilterDropDowns(true). // Qty's has From and To
		RangeFilter("Qty", func(it *Item, bound string) (int, bool) {
			v, err := strconv.ParseFloat(strings.Replace(bound, ",", ".", 1), 64) // "1,5" too
			return cmp.Compare(it.Qty, v), err == nil
		}).
		SetColumnFilter("Qty", widget.ColumnFilter{From: "10", To: "20"})
}
