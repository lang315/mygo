package main

import "strings"

import "github.com/egoist/mygo/ui/widget"

// ribbonQAT shows a ribbon with a Quick Access Toolbar, which draws in the
// tour's header bar while this page shows, a gallery of styles, which a
// label previews and shows the pick of, a contextual tab, Format of
// Picture Tools, that a check box shows, and a File tab opening the
// Backstage view.
func ribbonQAT() widget.Control {
	saved := widget.Label("Quick Access: Save, Undo")
	save := widget.ToolButton("Save").SetIcon(lucide(lucideIcons[0]))
	undo := widget.ToolButton("Undo").SetIcon(lucide(lucideIcons[1]))
	var ribbon *widget.RibbonWidget
	ribbon = widget.Ribbon().
		AddTab("Home").AddGroup("Clipboard").
		AddLarge(widget.ToolButton("Paste").SetIcon(lucide(lucideIcons[0]))).
		AddSmall(widget.ToolButton("Cut"), widget.ToolButton("Copy")).
		AddGroup("Styles")
	style := widget.Label("Style: Normal")
	styles := []widget.GalleryItem{{Text: "Normal"}, {Text: "Heading 1"}, {Text: "Heading 2"}, {Text: "Title"}, {Text: "Quote"}, {Text: "Code"}}
	gallery := ribbon.AddGallery(styles, 3)
	gallery.SetAccessibleName("Styles").SetSelected(0)
	gallery.OnHover(func(i int) { // a live preview, back to the style picked at -1
		if i < 0 {
			i = gallery.Selected()
		}
		if i >= 0 {
			style.SetText("Style: " + styles[i].Text)
		}
	})
	gallery.OnSelect(func(i int) { style.SetText("Style: " + styles[i].Text) })
	ribbon.AddContextualTab("Picture Tools", "Format").AddGroup("Arrange").
		AddSmall(widget.ToolButton("Rotate"), widget.ToolButton("Crop")).
		AddQuickAccess(save, undo)
	ribbon.OnQuickAccessChange(func() {
		names := ribbon.QuickAccess()
		var text strings.Builder
		text.WriteString("Quick Access:")
		for i, n := range names {
			if i > 0 {
				text.WriteString(",")
			}
			text.WriteString(" " + n)
		}
		saved.SetText(text.String())
	})
	file := widget.Label("File: not saved")
	ribbon.SetBackstage("File").
		AddPage("Info", widget.Label("tour.txt, 12 KB, edited today")).
		AddCommand("Save", func() { file.SetText("File: saved") }).
		AddSeparator().
		AddPage("Print", widget.VBox(8).Add(widget.Label("Printer: the system's default"), widget.Button("Print")))
	var picture *widget.CheckBoxWidget
	picture = widget.CheckBox("Picture selected").OnChange(func() {
		ribbon.SetCategoryVisible("Picture Tools", picture.Checked())
	})
	return widget.VBox(4).Add(ribbon, widget.HBox(8).Add(picture, saved, style, file))
}
