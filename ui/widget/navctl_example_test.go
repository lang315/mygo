//go:build widget_unported

package widget_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// The snippets of docs/ui/widget/coloredit.md, which must compile.
func ExampleColorEdit() {
	var tint *widget.ColorEditWidget
	tint = widget.ColorEdit().SetColor(ui.Hex("#3b82f6")).OnChange(func() { _ = tint.Color() })
}
