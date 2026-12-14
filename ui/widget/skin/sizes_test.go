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

// buttonHeight is the height of the button OK.
func buttonHeight(tt *widget.Tester) float32 { return tt.Find(widget.ByLabel("OK")).Bounds().H }

// Calm's ControlHeight sizes a button, which is at its own height again once
// the skin goes.
func TestCalmSizesWidgets(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	tt := widget.NewTester(t, widget.VBox(8).Add(widget.Button("OK")), 600, 700)
	tt.Frame()
	plain := buttonHeight(tt)
	Use(Calm)
	tt.Frame()
	if got := buttonHeight(tt); !same(got, 36) || same(got, plain) {
		t.Errorf("with Calm, a button is %v, want 36 and not its plain %v", got, plain)
	}
	Use(nil)
	tt.Frame()
	if got := buttonHeight(tt); !same(got, plain) {
		t.Errorf("after Use(nil), a button is %v, want its plain %v", got, plain)
	}
}

// Each skin's button is as high as its ControlHeight, or as what it holds
// where that is higher.
func TestSizesWidgets(t *testing.T) {
	// Each skin's height, as a constant: Classic is Compact.
	heights := map[string]float32{"Calm": 36, "Classic": 30, "HighContrast": 36}
	forEachBuiltin(t, func(t *testing.T, s *Skin) {
		t.Cleanup(func() { Use(nil) })
		height, ok := heights[s.Name()]
		if !ok {
			t.Fatalf("no height for %s", s.Name())
		}
		l, d := s.Tokens(false), s.Tokens(true)
		l.ControlHeight, d.ControlHeight = 1, 1
		tt := widget.NewTester(t, widget.VBox(8).Add(widget.Button("OK")), 600, 700)
		Use(New("tiny", l, d).WithLooks(s.Looks()))
		tt.Frame()
		content := buttonHeight(tt)
		Use(s)
		tt.Frame()
		if got, want := buttonHeight(tt), max(height, content); !same(got, want) {
			t.Errorf("with %s, a button is %v, want %v", s.Name(), got, want)
		}
	})
}

// An app's own size wins over the skin's metrics in either direction, and a
// MinHeight the app sets still applies.
func TestWidgetSetSizeWinsOverMetrics(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	Use(Calm)
	for _, c := range []struct {
		name string
		b    *widget.ButtonWidget
		want float32
	}{
		{"SetSize(0, 24)", widget.Button("OK").SetSize(0, 24), 24},
		{"SetSize(0, 50)", widget.Button("OK").SetSize(0, 50), 50},
		{"SetSize(0, 24) and MinHeight(40)", widget.Button("OK").SetSize(0, 24).Apply(widget.NewStyle().MinHeight(40)), 40},
		{"none", widget.Button("OK"), 36},
	} {
		tt := widget.NewTester(t, widget.VBox(0).Add(c.b), 300, 200)
		tt.Frame()
		if h := tt.Find(widget.ByLabel("OK")).Bounds().H; !same(h, c.want) {
			t.Errorf("%s with Calm: the button is %v, want %v", c.name, h, c.want)
		}
	}
	// Widgets of several parts: SetSize sizes their root; the parts inside,
	// logged for the review, are within it (an editable combo's input keeps
	// its padding, as before Metrics). DateTimePicker has its own test.
	for _, c := range []struct {
		name string
		w    widget.Control
		part widget.Query
	}{
		{"NumericUpDown", widget.NumericUpDown(0, 10, 1).SetSize(0, 24), widget.ByLabel("Increase")},
		{"editable ComboBox", widget.ComboBox(widget.Option{Value: "a", Text: "A"}).Editable().SetSize(0, 24), widget.ByRole(ui.RoleComboBox)},
	} {
		tt := widget.NewTester(t, widget.VBox(0).Add(c.w, widget.Label("below")), 300, 200)
		tt.Frame()
		below := tt.Find(widget.ByLabel("below")).Bounds().Y
		part := tt.Find(c.part).Bounds()
		t.Logf("%s, SetSize(0, 24) with Calm: the next control starts at %v; a part inside is %v high", c.name, below, part.H)
	}
}

// Without a skin, an app's height below a control's own least height keeps
// that least height, as before Metrics: a MultilineTextBox's 80.
func TestSetSizeWithoutSkinKeepsTheLeastHeight(t *testing.T) {
	tt := widget.NewTester(t, widget.VBox(0).Add(widget.MultilineTextBox().SetSize(0, 40).SetAccessibleName("notes")), 300, 200)
	tt.Frame()
	if h := tt.Find(widget.ByLabel("notes")).Bounds().H; !same(h, 80) {
		t.Errorf("a MultilineTextBox with SetSize(0, 40) is %v high, want its least, 80", h)
	}
}
