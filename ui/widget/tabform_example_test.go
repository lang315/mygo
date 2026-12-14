//go:build widget_unported

package widget_test

import (
	"fmt"

	"github.com/egoist/mygo/ui/widget"
)

// The tabbed form of docs/ui/widget/tabform.md: documents as tabs in the
// title bar, a "+" that opens a new one, and an x on each tab.
func ExampleForm_SetTitleTabs() {
	tabs := widget.TabControl().AddPage("Document 1", widget.MultilineTextBox()).SetClosable(true)
	n := 1
	tabs.SetNewPageButton(func() {
		n++
		tabs.AddPage(fmt.Sprintf("Document %d", n), widget.MultilineTextBox())
	})
	tabs.OnPageClosing(func(page widget.Control) bool { return true }) // ask to save here
	f := widget.NewForm("Editor", 900, 600).SetTitleTabs(tabs)
	f.Show()
}
