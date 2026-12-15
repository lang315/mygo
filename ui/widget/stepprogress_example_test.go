package widget_test

import "github.com/egoist/mygo/ui/widget"

// A StepProgressBar alone, showing where a long task is.
func ExampleStepProgressBar() {
	bar := widget.StepProgressBar("Download", "Install", "Configure")
	bar.SetStep(1)
	bar.SetVertical(true)
}
