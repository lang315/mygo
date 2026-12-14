//go:build widget_unported

package widget_test

import "github.com/egoist/mygo/ui/widget"

// The Backstage view of docs/ui/widget/ribbon.md: a File tab whose view
// holds the Info and Print pages and the Save and Exit commands.
func ExampleRibbonWidget_SetBackstage() {
	ribbon := widget.Ribbon().AddTab("Home").AddGroup("Clipboard")
	file := ribbon.SetBackstage("File")
	file.AddPage("Info", widget.Label("Document.txt, 12 KB")).
		AddCommand("Save", func() { println("save") }).
		AddSeparator().
		AddPage("Print", widget.Button("Print")).
		AddCommand("Exit", func() { println("exit") })
	file.OnClosed(func() { println("back to the document") })
}
