package widget_test

import "github.com/egoist/mygo/ui/widget"

// The snippets of docs/ui/widget/textbox-suggestions.md, which must compile.
func ExampleTextBoxWidget_SetSuggestions() {
	city := widget.TextBox().SetSuggestions("Hanoi", "Hue", "Da Nang")
	recent := widget.TextBox().SetMRU(10) // remembers the last 10 entries
	_, _ = city, recent
}
