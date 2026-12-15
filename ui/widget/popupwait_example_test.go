package widget_test

import (
	"github.com/egoist/mygo/ui/widget"
)

// The snippets of docs/ui/widget/progresspanel.md, which must compile.
func ExampleProgressPanel() {
	panel := widget.ProgressPanel("Loading").SetDescription("Reading the customers")
	_ = panel
}

func load() {}

func ExampleForm_ShowWait() {
	w := widget.NewForm("Customers", 800, 600)
	go func() {
		w.ShowWait("Loading", "Reading the customers")
		defer w.CloseWait()
		load()
	}()
}
