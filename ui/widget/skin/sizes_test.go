package skin

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

type sizeRow struct{ ID, Name string }

type sizeItem struct{ ID string }

// widgetSizes measures the heights of the widgets of sizeForm.
func widgetSizes(t *testing.T, tt *widget.Tester) map[string]float32 {
	t.Helper()
	got := map[string]float32{}
	first := func(name string, role ui.AccessRole, label string, any bool) widget.TestNode {
		t.Helper()
		for _, n := range tt.Nodes() {
			if n.Role == role && (any || n.Label == label) {
				return n
			}
		}
		t.Fatalf("no %s (%v %q)", name, role, label)
		return widget.TestNode{}
	}
	got["Button"] = first("Button", ui.RoleButton, "OK", false).Bounds.H
	got["TextBox"] = first("TextBox", ui.RoleTextField, "", true).Bounds.H
	got["ComboBox"] = first("ComboBox", ui.RolePopUpButton, "", false).Bounds.H
	// NumericUpDown's field is no node of its own: its arrows fill it, inside
	// its border of 1.
	up, down := first("Increase", ui.RoleButton, "Increase", false).Bounds, first("Decrease", ui.RoleButton, "Decrease", false).Bounds
	got["NumericUpDown"] = down.Y + down.H - up.Y + 2
	for _, n := range tt.Nodes() {
		if n.Role == ui.RolePopUpButton && n.Label != "" { // the combo box's is unnamed
			got["DateTimePicker date"] = n.Bounds.H
		}
	}
	got["DateTimePicker time"] = first("time", ui.RoleGroup, "", true).Bounds.H
	// Without a label, the check box is its box.
	box := first("CheckBox", ui.RoleCheckBox, "", true).Bounds
	got["CheckBox box"] = box.H // its row stretches across the box: the width is the form's
	got["DataGridView header"] = first("header", ui.RoleColumnHeader, "Name", false).Bounds.H
	got["DataGridView row"] = first("row", ui.RoleRow, "Grace", false).Bounds.H
	got["TreeView row"] = first("tree row", ui.RoleTreeItem, "Leaf", false).Bounds.H
	return got
}

// same reports whether a and b are the same size, to rounding.
func same(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }
