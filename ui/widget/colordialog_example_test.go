package widget_test

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget"
)

func apply(style.Color) {}

// The snippet of docs/ui/widget/colordialog.md, which must compile.
func ExampleColorDialog() {
	var form *widget.Form
	cd := widget.ColorDialog().SetTitle("Tint").SetColor(style.Hex("#2563eb"))
	if cd.ShowDialog(form) {
		apply(cd.Color())
	}
}
