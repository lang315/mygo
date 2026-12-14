//go:build widget_unported

package widget_test

import "strings"

// The snippets of docs/ui/widget/popupedit.md, which must compile.
func ExamplePopupEdit() {
	cols := widget.CheckBoxGroup(false,
		widget.Option{Value: "name", Text: "Name"},
		widget.Option{Value: "city", Text: "City"},
	)
	var edit *widget.PopupEditWidget
	edit = widget.PopupEdit(cols).SetText("No columns").OnClosed(func() {
		edit.SetText(strings.Join(cols.Values(), ", "))
	})
	_ = edit
}
