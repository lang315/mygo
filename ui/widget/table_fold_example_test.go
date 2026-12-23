package widget_test

import "github.com/egoist/mygo/ui/widget"

// The snippet of the folding groups in docs/ui/widget.md, which must compile.
func ExampleDataGridViewWidget_SetGroupsCollapsible() {
	type Profile struct {
		ID     int
		Status string
	}
	grid := widget.DataGridView(func(p *Profile) int { return p.ID },
		widget.Column[Profile]{Title: "Status", Text: func(p *Profile) string { return p.Status }})

	grid.SetGroupBy(func(p *Profile) string { return p.Status }).
		SetGroupsCollapsible(true).
		SetCollapsedGroups("idle") // folded until the user opens it
}
