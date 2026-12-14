//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A ListView shows a table's rows but is a list of items, not a grid: a
// column with a Set does not make it edit.
func TestListViewDoesNotEditEditableColumns(t *testing.T) {
	lv := ListView(func(v *vitem) string { return v.id },
		Column[vitem]{Title: "Name", Text: func(v *vitem) string { return v.name }, Width: 200},
		Column[vitem]{Title: "Kind", Text: func(v *vitem) string { return v.kind }, Width: 100}).
		SetRows(fruits)
	lv.t.EditColumn("Name", CellEditor[vitem]{Set: func(v *vitem, s string) { v.name = s }}) // the table under the view
	tt := tester(t, lv)
	tt.Click("Apple")
	tt.Key(0, ui.KeyF2)
	tt.Frame()
	if lv.t.IsEditing() {
		t.Fatal("F2 edited a cell of a ListView")
	}
	if lv.t.list.CurrentCell || lv.t.list.EditCell != nil {
		t.Error("a ListView's table was wired for editing")
	}
	if lv.t.BeginEdit("a", "Name") {
		t.Error("BeginEdit accepted a cell of a ListView")
	}
}
