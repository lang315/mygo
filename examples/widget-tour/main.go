// Widget-tour shows every widget of package ui/widget, by tab.
package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"iter"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/egoist/mygo/ui/widget"
	"github.com/egoist/mygo/ui/widget/export"
	"github.com/egoist/mygo/ui/widget/richtextbox"
)

func main() {
	splash := widget.ShowSplash(tourSplash())
	err := widget.Run("Widget Tour", func(w *widget.Form) {
		splash.SetStatus("Building the tabs")
		appShell(w)
		w.SetContent(tour(w))
		splash.CloseWhenShown(w) // the tour's window shows, then the splash goes
	})
	if err != nil {
		log.Fatal(err)
	}
}

// tourSplash is the splash shown while the tour starts.
func tourSplash() widget.Splash {
	return widget.Splash{Image: searchIcon(), Title: "Widget Tour", Status: "Starting"}
}

// appShell gives the window its header bar, main menu, tool strip and status
// strip.
func appShell(w *widget.Form) {
	w.UseHeaderBar("ui/widget").PackEnd(widget.LinkLabel("Docs", "https://github.com/lang315/mygo/blob/main/docs/ui/widget.md"))
	// The app shell: a main menu, a tool strip above the content and a
	// status strip below it, all changed while the app runs.
	status := widget.StatusLabel("Ready").SetIcon(lucide(lucideIcons[4]))
	done := 0.3
	progress := widget.StatusProgress().SetFraction(done)
	bar := widget.StatusStrip(status, widget.Spring(), progress, widget.Separator(), widget.StatusLabel("ui/widget"))
	closeItem := widget.StripItem("Close").SetShortcut("CmdOrCtrl+W").OnClick(func() { w.Close() })
	showBar := widget.StripCheck("Status bar", true)
	showBar.OnClick(func() { bar.SetVisible(showBar.Checked()) })
	w.MenuStrip(widget.NewMenuStrip(
		widget.StripRole(mygo.RoleAppMenu),
		widget.StripItem("File", closeItem),
		widget.StripRole(mygo.RoleEditMenu),
		widget.StripItem("View", showBar),
	))
	bold := widget.ToolButton("Bold").SetToggle(true)
	bold.OnChange(func() { status.SetText(fmt.Sprintf("Bold: %v", bold.Checked())) })
	w.ToolStrip(widget.ToolStrip(
		widget.ToolButton("Plus").SetIcon(lucide(lucideIcons[0])).SetTooltip("Add one").OnClick(func() {
			done = min(done+0.1, 1) // handlers run one at a time: no lock
			progress.SetFraction(done)
		}),
		bold,
		widget.Separator(),
		widget.DropDownButton("Menu",
			widget.MenuItem{Text: "Disable File > Close", OnClick: func() { closeItem.SetEnabled(!closeItem.Enabled()) }},
			widget.MenuItem{Text: "Say hello", OnClick: func() { status.SetText("Hello") }}),
	))
	w.StatusStrip(bar)
}

func tour(w *widget.Form) widget.Control {
	return widget.TabControl().
		AddPage("Layout", layout()).
		AddPage("Inputs", inputs(w)).
		AddPage("Choices", choices()).
		AddPage("Containers", containers()).
		AddPage("Dialogs", dialogs(w)).
		AddPage("Extras", extras()).
		AddPage("App shell", shell()).
		AddPage("DataGridView", table()).
		AddPage("Spreadsheet", sheet()).
		AddPage("Lists", widget.Sidebar().
			Add("listview", "ListView", listViewTour()).
			Add("treeview", "TreeView", treeView()).
			Add("listbox", "ListBox", listBoxes())).
		AddPage("Components", components()).
		AddPage("Navigation", navigation()).
		Padding(4).Expand()
}

// shell shows the NotifyIcon; the window's menu, tool strip and status strip
// are the ones around this page.
func shell() widget.Control {
	var icon *widget.NotifyIcon
	state := widget.Label("No tray icon").Muted()
	toggle := widget.CheckBox("Tray icon")
	toggle.OnChange(func() {
		switch {
		case toggle.Checked() && icon == nil:
			n, err := widget.NewNotifyIcon()
			if err != nil {
				state.SetText("No tray icon: " + err.Error())
				return
			}
			icon = n
			n.SetIcon(swatch(color.RGBA{37, 99, 235, 255}), false)
			n.SetText("Widget Tour")
			n.SetContextMenu(widget.MenuItem{Text: "Hide the icon", OnClick: func() { toggle.SetChecked(false); n.SetVisible(false); state.SetText("Hidden") }})
			n.OnClick(func() { state.SetText("The icon was clicked") })
			state.SetText("The tray icon is shown; it has a menu, so a click opens it")
		case icon != nil:
			if err := icon.SetVisible(toggle.Checked()); err != nil {
				toggle.SetChecked(false)
				state.SetText("Could not show the icon: " + err.Error())
				return
			}
			state.SetText(map[bool]string{true: "Shown again", false: "Hidden"}[toggle.Checked()])
		}
	})
	picked := widget.Label("Nothing picked from the MenuBar").Muted()
	pick := func(s string) func() { return func() { picked.SetText("Picked " + s) } }
	inPage := widget.MenuBar(
		widget.MenuItem{Text: "&File", Children: []widget.MenuItem{
			{Text: "&New", Shortcut: widget.Shortcut{Mods: ui.Ctrl, Key: ui.KeyN}, OnClick: pick("New")},
			{Text: "Open &recent", Children: []widget.MenuItem{{Text: "notes.txt", OnClick: pick("notes.txt")}}},
			{},
			{Text: "&Delete", Destructive: true, OnClick: pick("Delete")},
		}},
		widget.MenuItem{Text: "&Help", Children: []widget.MenuItem{{Text: "&About", OnClick: pick("About")}}},
	)
	return widget.VBox(8).Add(
		widget.Label("App shell").TextSize(widget.XL).Bold(),
		widget.Label("The menu bar (a MenuStrip), the tool strip above this page and the status strip below it are set on the Form and change while the app runs: try the Plus and Bold buttons, the Menu drop-down and the View menu's Status bar."),
		widget.Separator(),
		toggle, state,
		widget.Separator(),
		widget.Label("A MenuBar is drawn in the content, where it is put, as under a header bar: this one is in the page. Alt and a letter open its menus, except on macOS."),
		inPage, picked,
	)
}

func dialogs(w *widget.Form) widget.Control {
	result := widget.Label("Results show here").Muted()
	show := func(format string, a ...any) { result.SetText(fmt.Sprintf(format, a...)) }
	return widget.VBox(8).Add(
		widget.Label("Dialogs").TextSize(widget.XL).Bold(),
		widget.FlowPanel(8).Add(
			widget.Button("Alert").OnClick(func() {
				widget.Alert(w, widget.Info, "Saved", "The file was saved.")
				show("Alert closed")
			}),
			widget.Button("Confirm").OnClick(func() {
				show("Confirm: %v", widget.Confirm(w, widget.Question, "Delete the file?", "It goes for good."))
			}),
			widget.Button("Input text").OnClick(func() {
				s, ok := widget.InputString(w, widget.Question, "Name", "Your name", "")
				show("InputString: %q %v", s, ok)
			}),
			widget.Button("Input number").OnClick(func() {
				n, ok := widget.InputInt(w, widget.Question, "Threads", "How many?", 1, 64, 1, 8)
				show("InputInt: %d %v", n, ok)
			}),
			widget.Button("Input choice").OnClick(func() {
				v, ok := widget.InputSelect(w, widget.Question, "Proxy", "Choose one",
					widget.Option{Value: "http", Text: "HTTP"}, widget.Option{Value: "socks", Text: "SOCKS5"})
				show("InputSelect: %q %v", v, ok)
			}),
			widget.Button("Custom dialog").OnClick(func() {
				customDialog(w)
				show("Custom dialog closed")
			}),
			widget.Button("Color dialog").OnClick(func() {
				cd := widget.ColorDialog().SetColor(style.Hex("#2563eb"))
				ok := cd.ShowDialog(w)
				show("ColorDialog: %v %v", cd.Color(), ok)
			}),
			widget.Button("Font dialog").OnClick(func() {
				fd := widget.FontDialog().SetFont(ui.Font{Size: 14})
				ok := fd.ShowDialog(w)
				show("FontDialog: %+v %v", fd.Font(), ok)
			}),
			fontEditField(show),
			widget.Button("Open file").OnClick(func() { show("OpenFile: %q", widget.OpenFile(w, "Open a file")) }),
			widget.Button("Save file").OnClick(func() { show("SaveFile: %q", widget.SaveFile(w, "Save", "notes.txt")) }),
			widget.Button("Select folder").OnClick(func() { show("SelectFolder: %q", widget.SelectFolder(w, "Choose a folder", "")) }),
		),
		result,
		widget.Separator(),
		widget.Label("Menus").TextSize(widget.XL).Bold(),
		widget.HBox(8).Add(
			widget.MenuButton("Sort by").SetMenu(
				widget.MenuItem{Text: "Name", OnClick: func() { show("Sort by name") }},
				widget.MenuItem{Text: "Date", Checked: true, OnClick: func() { show("Sort by date") }},
				widget.MenuItem{},
				widget.MenuItem{Text: "More", Children: []widget.MenuItem{{Text: "Size", OnClick: func() { show("Sort by size") }}}},
			),
			widget.Label("Right-click me").Padding(2).Border(1, style.RGB(160, 160, 160)).Radius(1).ContextMenu(
				widget.MenuItem{Text: "Copy", Icon: lucide(lucideIcons[0]), OnClick: func() { widget.Clipboard.SetText("Right-click me"); show("Copied") }},
				widget.MenuItem{Text: "Delete…", Icon: lucide(lucideIcons[2]), OnClick: func() { show("Delete: %v", widget.Confirm(w, widget.Warning, "Delete?", "")) }},
			),
		),
		widget.Separator(),
		popupWait(w),
	)
}

// customDialog runs a dialog of its own, with a dialog over it.
func customDialog(w *widget.Form) { newCustomDialog(w).Run() }

// newCustomDialog builds the dialog customDialog runs.
func newCustomDialog(w *widget.Form) *widget.Dialog {
	var d *widget.Dialog
	// Enter in the name clicks Close (the accept button) and Escape clicks
	// Cancel, as WinForms' AcceptButton and CancelButton.
	closeBtn := widget.Button("Close").Suggested().OnClick(func() { d.Close() })
	cancelBtn := widget.Button("Cancel").OnClick(func() { d.Close() })
	d = widget.NewDialog(w, "New account", "A dialog of your own", 420, 260, widget.VBox(8).Add(
		widget.TextBox().SetPlaceholder("Name"),
		widget.Button("Nested dialog").OnClick(func() {
			widget.Alert(d.Form, widget.Info, "Nested", "A dialog over a dialog.")
		}),
		widget.ButtonBox().Add(cancelBtn, closeBtn),
	))
	d.SetAcceptButton(closeBtn)
	d.SetCancelButton(cancelBtn)
	return d
}

func extras() widget.Control {
	theme := widget.ComboBox(
		widget.Option{Value: "system", Text: "System"},
		widget.Option{Value: "light", Text: "Light"},
		widget.Option{Value: "dark", Text: "Dark"},
	).SetValue("system")
	theme.OnChange(func() { widget.SetTheme(widget.Theme(theme.Value())) }) // values are mygo.ThemeSource's
	screen := widget.Label("")
	icons := widget.HBox(12)
	for _, shapes := range lucideIcons {
		icons.Add(widget.Icon(lucide(shapes), 24))
	}
	return widget.VBox(8).Add(
		widget.HBox(8).Add(widget.Label("Theme").VAlign(widget.Center), theme),
		widget.HBox(8).Add(widget.Button("Screen size").OnClick(func() {
			w, h := widget.ScreenSize()
			screen.SetText(fmt.Sprintf("%v x %v", w, h))
		}), screen.VAlign(widget.Center)),
		icons,
		widget.Button("With an icon").SetIcon(lucide(lucideIcons[0])),
		widget.HBox(8).Add(widget.PictureBox(swatch(color.RGBA{230, 80, 60, 255}), 48, 48), widget.PictureBox(swatch(color.RGBA{60, 120, 230, 255}), 96, 48)),
		widget.Label("").Rich(ui.Span{Text: "Rich text: "}, ui.Span{Text: "bold", Style: style.FontWeight(700)}, ui.Span{Text: ", "}, ui.Span{Text: "italic", Style: style.Italic(true)}),
		widget.HBox(8).Add(widget.Label("Sectioned combo").VAlign(widget.Center), widget.ComboBox().
			AddSection("Fruits", swatch(color.RGBA{230, 160, 40, 255}), widget.Option{Value: "apple", Text: "Apple"}, widget.Option{Value: "pear", Text: "Pear"}).
			AddSection("Vegetables", swatch(color.RGBA{60, 160, 80, 255}), widget.Option{Value: "kale", Text: "Kale"})),
		widget.HBox(8).Add(widget.Label("Combo with a submenu").VAlign(widget.Center), widget.ComboBox(widget.Option{Value: "any", Text: "Any food"}).
			AddSubmenu("Fruits", swatch(color.RGBA{230, 160, 40, 255}), widget.Option{Value: "apple", Text: "Apple"}, widget.Option{Value: "pear", Text: "Pear"}).
			AddSection("Vegetables", swatch(color.RGBA{60, 160, 80, 255}), widget.Option{Value: "kale", Text: "Kale"}).
			SetSectionValue("Vegetables", "vegetables").
			SetValue("any")),
		clockRow(),
		chartRow(),
		richRow(),
		webRow(),
	)
}

// clockRow counts the ticks of a widget.Timer, which a button starts and
// stops.
func clockRow() widget.Control {
	ticks := widget.Label("Ticks: 0")
	n := 0
	timer := widget.Timer(time.Second).OnTick(func() {
		n++
		ticks.SetText(fmt.Sprintf("Ticks: %d", n))
	})
	var toggle *widget.ButtonWidget
	toggle = widget.Button("Start timer").OnClick(func() {
		if timer.Enabled() {
			timer.Stop()
			toggle.SetText("Start timer")
			return
		}
		timer.Start()
		toggle.SetText("Stop timer")
	})
	return widget.HBox(8).Add(toggle, ticks.VAlign(widget.Center))
}

// lucideIcons are the shapes of some Lucide icons (ISC license): plus,
// minus, x, search, play, square.
var lucideIcons = []string{
	`<path d="M5 12h14"/><path d="M12 5v14"/>`,
	`<path d="M5 12h14"/>`,
	`<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`,
	`<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`,
	`<polygon points="6 3 20 12 6 21 6 3"/>`,
	`<rect width="18" height="18" x="3" y="3" rx="2"/>`,
}

func lucide(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

// swatch returns a 16x16 PNG of one color, made at run time so the
// example ships no image files.
func swatch(c color.Color) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			img.Set(x, y, c)
		}
	}
	var b bytes.Buffer
	png.Encode(&b, img)
	return b.Bytes()
}

func layout() widget.Control {
	return widget.VBox(8).Add(
		widget.Label("Boxes").TextSize(widget.XL).Bold(),
		widget.HBox(8).Add(widget.Label("start")).
			Pack(widget.Label("expanded, centered"), true, false).
			PackEnd(widget.Button("end"), false, false),
		widget.Separator(),
		widget.Label("Align(Start)").Align(widget.Start),
		widget.Label("Align(Center)").Align(widget.Center),
		widget.Label("Align(End)").Align(widget.End),
		widget.Label("Muted, italic, mono").Muted().Italic().Mono(),
		widget.Label("Padding(2), border, radius").Padding(2).Border(1, style.RGB(160, 160, 160)).Radius(1).Align(widget.Start),
		widget.ButtonBox().Add(widget.Button("Cancel"), widget.Button("Delete").Destructive(), widget.Button("Save").Suggested()),
		widget.Separator(),
		widget.Label("Fields").TextSize(widget.XL).Bold(),
		widget.Fields().
			Row("Name", widget.TextBox().SetPlaceholder("Ada Lovelace")).
			Row("Email address", widget.TextBox().SetPlaceholder("ada@example.com")).
			Row("Country", widget.ComboBox(widget.Option{Value: "vn", Text: "Vietnam"}, widget.Option{Value: "us", Text: "United States"}).SetValue("vn")),
		widget.Fields().Stacked().
			Row("Notes", widget.TextBox().SetPlaceholder("Stacked: the label sits above its control")),
	)
}

func inputs(w *widget.Form) widget.Control {
	var name *widget.TextBoxWidget
	greeting := widget.Label("Type a name")
	// Bound to a value kept elsewhere: an edit calls set, a program setter does not.
	var stored atomic.Value
	stored.Store("kept elsewhere")
	shown := widget.Label("Stored: kept elsewhere")
	bound := widget.Bind(widget.TextBox(),
		func() string { return stored.Load().(string) },
		func(v string) { stored.Store(v); shown.SetText("Stored: " + v) })
	return widget.VBox(8).Add(
		bound, shown,
		widget.TextBox().SetPlaceholder("Name").AssignTo(&name).OnChange(func() {
			greeting.SetText("Hello, " + name.Text())
		}),
		greeting,
		widget.TextBox().SetPlaceholder("Password").Password(),
		widget.TextBox().SetPlaceholder("At most 8 characters").MaxLength(8),
		widget.TextBox().SetPlaceholder("Search").Icon(searchIcon()),
		maskedRow(),
		buttonEditRow(),
		validationRow(w),
		widget.MultilineTextBox().SetPlaceholder("Notes").SetSize(0, 100),
		widget.CheckBox("Remember me"),
		widget.HBox(8).Add(widget.Switch(), widget.Label("Notifications")),
		widget.Toggle("Bold"),
		widget.Button("Count in the background").SetSuperTip(widget.SuperTip{
			Title:  "Count in the background",
			Body:   "Counts to five on a goroutine, setting the greeting's text from there: the window redraws.",
			Image:  searchIcon(),
			Footer: "Setters are safe from any goroutine.",
		}).OnClick(func() {
			go func() {
				for i := 1; i <= 5; i++ {
					greeting.SetText(fmt.Sprintf("Counted %d", i))
					time.Sleep(300 * time.Millisecond)
				}
			}()
		}),
	)
}

func choices() widget.Control {
	progress := widget.ProgressBar().SetFraction(0.3).SetText("30%")
	spin := widget.NumericUpDown(0, 100, 1).SetValue(30)
	spin.OnChange(func() {
		progress.SetFraction(spin.Value() / 100).SetText(fmt.Sprintf("%d%%", spin.Int()))
	})
	volume := widget.TrackBar(0, 100).SetValue(60)
	volumeText := widget.Label("Volume 60")
	volume.OnChange(func() { volumeText.SetText(fmt.Sprintf("Volume %d", volume.Int())) })
	return widget.VBox(8).Add(
		spin, progress, calcEditRow(), volume, volumeText,
		widget.TrackBar(0, 100).SetStep(25),
		widget.RangeSpin(0, 60, 0, 600, 1, "to", "seconds").SetValues(5, 30),
		widget.DomainUpDown("Mon", "Tue", "Wed", "Thu", "Fri").SetWrap(true),
		widget.ComboBox(widget.Option{Value: "vn", Text: "Vietnam"}, widget.Option{Value: "us", Text: "United States"}).SetValue("vn"),
		widget.CheckBoxGroup(true, widget.Option{Value: "a", Text: "Apple"}, widget.Option{Value: "b", Text: "Banana"}),
		widget.RadioGroup(true, widget.Option{Value: "s", Text: "Small"}, widget.Option{Value: "l", Text: "Large"}),
		widget.HBox(8).Add(widget.RadioButton("Red").SetChecked(true), widget.RadioButton("Green"), widget.RadioButton("Blue")),
		widget.ComboBox(widget.Option{Value: "vn", Text: "Vietnam"}, widget.Option{Value: "us", Text: "United States"}).Editable().SetText("Any country"),
		widget.TagSelect(widget.Option{Value: "go", Text: "Go"}, widget.Option{Value: "ui", Text: "UI"}, widget.Option{Value: "gtk", Text: "GTK"}),
		widget.Spinner().Start(),
		productLookUp(),
		widget.DateTimePicker(),
		timeSpanRow(),
		widget.MonthCalendar(),
		values(),
	)
}

// values is the Choices tab's group of the controls that pick a value: a
// range, stars, a button that stays pressed, one choice among segments, and a
// split button. Each reports to the label under it.
func values() widget.Control {
	said := widget.Label("Pick something")
	var price *widget.RangeTrackBarWidget
	price = widget.RangeTrackBar(0, 500).SetStep(10).SetValues(50, 200).OnChange(func() {
		lo, hi := price.Values()
		said.SetText(fmt.Sprintf("Price %.0f to %.0f", lo, hi))
	})
	var stars *widget.RatingWidget
	stars = widget.Rating(5).SetValue(3).OnChange(func() { said.SetText(fmt.Sprintf("Rated %d", stars.Value())) })
	var bold *widget.CheckButtonWidget
	bold = widget.CheckButton("Bold").OnChange(func() { said.SetText(fmt.Sprintf("Bold %v", bold.Checked())) })
	var view *widget.SegmentedWidget
	view = widget.Segmented("List", "Grid", "Table").OnChange(func() {
		said.SetText("View " + []string{"List", "Grid", "Table"}[view.Selected()])
	})
	save := widget.SplitButton("Save",
		widget.MenuItem{Text: "Save As…", OnClick: func() { said.SetText("Saved as") }},
		widget.MenuItem{Text: "Save All", OnClick: func() { said.SetText("Saved all") }},
	).Suggested().OnClick(func() { said.SetText("Saved") })
	return widget.GroupBox("Values").Add(widget.VBox(8).Add(price, stars, bold, view, save, said))
}

// dragRow is a drag source and a drop zone: drag the chip onto the zone, or
// drop files on it.
func dragRow() widget.Control {
	chip := widget.Label("Drag me").Padding(8).Border(1, style.RGB(160, 160, 160)).Radius(1).DragSource("a chip")
	zone := widget.Label("Drop here").Padding(16).Border(1, style.RGB(160, 160, 160)).Radius(1)
	widget.OnDragOver(zone, func(over bool, _ string) {
		if over {
			zone.SetText("Let go")
		} else {
			zone.SetText("Drop here")
		}
	})
	widget.OnDrop(zone, func(v string) { zone.SetText("Dropped " + v) })
	zone.OnDropFiles(func(paths []string) { zone.SetText(fmt.Sprintf("%d files dropped", len(paths))) })
	return widget.HBox(16).Add(chip, zone)
}

// richRow is a rich text box with a Bold button through its Document.
func richRow() widget.Control {
	box := richtextbox.New().SetMarkup("Edit <b>rich</b> text").SetLabel("Notes")
	box.SetSize(0, 120)
	bold := widget.Button("Bold").OnClick(func() { box.Edit(func(d *richtext.Document) { d.ToggleBold() }) })
	return widget.VBox(4).Add(bold, box)
}

// chartRow shows a bar chart of three months and a pie of shares.
func chartRow() widget.Control {
	bars := widget.Chart(widget.BarChart).SetTitle("Sales").SetLabels("Jan", "Feb", "Mar").
		SetSeries(widget.ChartSeries{Name: "2026", Values: []float64{10, 20, 30}})
	pie := widget.Chart(widget.PieChart).SetTitle("Users").SetLabels("Win", "Mac", "Linux").
		SetSeries(widget.ChartSeries{Values: []float64{60, 30, 10}})
	return widget.HBox(24).Add(bars, pie)
}

// webRow shows a page of HTML the tour makes, with no network.
func webRow() widget.Control {
	b := widget.WebBrowser().SetDocumentText("<h3>WebBrowser</h3><p>A page the tour made.</p>")
	b.SetSize(0, 140)
	return widget.VBox(4).Add(widget.Button("Reload").OnClick(func() { b.Reload() }), b)
}

func containers() widget.Control {
	grid := widget.Grid(8, 8).
		Attach(widget.Label("A"), 0, 0, 1, 1).
		Attach(widget.Label("B"), 1, 0, 1, 1).
		Attach(widget.Label("C spans two"), 0, 1, 2, 1)
	flow := widget.FlowPanel(6)
	for i := range 12 {
		flow.Add(widget.Button(fmt.Sprintf("chip %d", i)))
	}
	return widget.Sidebar().
		Add("frame", "GroupBox and grid", widget.VBox(8).Add(widget.GroupBox("Frame").Add(grid))).
		Add("card", "Card", widget.Card().SetTitle(widget.Label("Card title").Bold()).SetBody(widget.Label("Card body"))).
		Add("flow", "FlowPanel", flow).
		Add("tabs", "TabControl", widget.TabControl().
			AddPage("First", widget.Label("The first page")).
			AddPage("Second", widget.Label("The second page")).
			StripStyle(widget.NewStyle().Background(widget.Hex("#dbeafe")).Radius(2))).
		Add("scroll", "ScrollPanel", widget.ScrollPanel(longList())).
		Add("drag", "Drag and drop", dragRow()).
		Add("split", "SplitContainer", widget.SplitContainer(
			widget.VBox(4).Add(widget.Label("Files"), widget.Button("Open")),
			widget.SplitContainer(widget.Label("Editor"), widget.Label("Console")).Stacked(),
		).SetSplitterDistance(180)).
		Add("wizard", "Wizard", wizard()).
		Add("flyout", "FlyoutPanel", flyout())
}

// flyout slides a panel in over a box from its end; Escape or a click
// outside closes it.
func flyout() widget.Control {
	status := widget.Label("Closed").Muted()
	owner := widget.GroupBox("Owner").Add(widget.Label("The owner, under the panel")).SetSize(420, 220)
	fly := widget.FlyoutPanel(owner, widget.VBox(8).Add(widget.Label("Options").Bold(), widget.CheckBox("Show hidden files"))).
		OnClosed(func() { status.SetText("Closed by the user") })
	return widget.VBox(8).Add(widget.Button("Show the flyout").OnClick(func() {
		fly.ShowPopup()
		status.SetText("Open")
	}), fly, status)
}

// wizard is a setup flow of three steps; the first needs a name. It marks
// the name itself, not with a Rule, which the Inputs tab's
// Form.ValidateChildren would check too.
func wizard() widget.Control {
	errs := widget.ErrorProvider()
	name := widget.TextBox().SetPlaceholder("Ada")
	status := widget.Label("Not finished").Muted()
	return widget.VBox(8).Pack(widget.Wizard().
		AddStep("Account", widget.Fields().Row("Name", name)).
		AddStep("Plan", widget.Label("The free plan")).
		AddStep("Confirm", widget.Label("Ready to create the account.")).
		OnValidate(func(step int) bool {
			if step == 0 && strings.TrimSpace(name.Text()) == "" {
				errs.SetError(name, "Enter your name")
				return false
			}
			errs.SetError(name, "")
			return true
		}).
		OnFinish(func() { status.SetText("Finished") }).
		OnCancel(func() { status.SetText("Cancelled") }), true, true).
		Add(status)
}

func longList() widget.Control {
	b := widget.VBox(4)
	for i := range 100 {
		b.Add(widget.Label(fmt.Sprintf("Row %d", i)))
	}
	return b
}

type account struct {
	id     int
	name   string
	status string
	score  int
}

// table shows 100,000 accounts; Live changes a hundred of them every
// 100 ms from a goroutine of its own.
func table() widget.Control {
	rows := make([]account, 100_000)
	for i := range rows {
		rows[i] = account{i, fmt.Sprintf("acct%06d", i), "ok", i % 997}
	}
	status := func(a *account) style.Color {
		if a.status == "failed" {
			return style.RGB(220, 38, 38)
		}
		return style.RGB(22, 163, 74)
	}
	var t *widget.DataGridViewWidget[account, int]
	t = widget.DataGridView(func(a *account) int { return a.id },
		widget.Column[account]{Title: "ID", Text: func(a *account) string { return strconv.Itoa(a.id) },
			Compare: func(a, b *account) int { return cmp.Compare(a.id, b.id) }, Width: 90, Align: widget.End, Sortable: true},
		widget.Column[account]{Title: "Name", Text: func(a *account) string { return a.name },
			Width: 180, Sortable: true, Filterable: true},
		widget.Column[account]{Title: "Status", Text: func(a *account) string { return a.status },
			Color: status, Width: 100, Sortable: true, Filterable: true,
			Hint: func(a *account) string { // the tooltip of the cell under the pointer
				if a.status == "failed" {
					return "The last check of " + a.name + " failed"
				}
				return "The last check of " + a.name + " passed"
			}},
		widget.Column[account]{Title: "Score", Text: func(a *account) string { return strconv.Itoa(a.score) },
			Compare: func(a, b *account) int { return cmp.Compare(a.score, b.score) }, Align: widget.End, Sortable: true,
			GroupSummary: scoreTotal},
	).SetRows(rows).CheckboxColumn().IndexColumn().BottomPanel().
		EditColumn("Name", widget.CellEditor[account]{
			Set: func(a *account, s string) { a.name = s },
			Validate: func(_ *account, s string) error {
				if strings.TrimSpace(s) == "" {
					return errors.New("A name cannot be empty")
				}
				return nil
			}}).
		ContextMenu(widget.MenuItem{Text: "Delete", OnClick: func() { t.DeleteRows(t.Selected()...) }}).
		OnKey(ui.KeySpace, ui.Shift, func() { t.AutoCheck() }).
		SetFilterDropDowns(true).SetAutoFilterRow(true).SetFilterPanel(true).
		SetColumnChooser(true). // right-click a header: the columns, Best fit, Clear sorting
		SetCellHints(true).     // a name cut off shows whole as a tooltip
		Expand()
	activated := widget.Label("Double-click a row").Muted()
	t.OnActivate(func(id int) { activated.SetText(fmt.Sprintf("Activated %d", id)) })
	var stop chan struct{}
	live := widget.Toggle("Live").OnChange(func() {
		if stop != nil {
			close(stop)
			stop = nil
			return
		}
		stop = make(chan struct{})
		go liveUpdates(t, stop)
	})
	// Grouped by status, each group's line shows its Score total.
	var groups *widget.ToggleWidget
	groups = widget.Toggle("Group by status").OnChange(func() {
		if groups.Active() {
			t.SetGroupBy(func(a *account) string { return a.status })
		} else {
			t.SetGroupBy(nil)
		}
	})
	fit := widget.Button("Best fit").OnClick(func() { t.BestFit() })
	csv := exportButton(t, activated, "csv", export.CSV)
	xlsx := exportButton(t, activated, "xlsx", export.XLSX)
	hint := widget.Label("F2 edits a Name: try Vietnamese Telex typing here").Muted()
	return widget.VBox(8).Add(widget.HBox(8).Add(live, groups, fit, csv, xlsx, activated, hint), rowDragging(t)).Pack(t, true, true).Expand()
}

// scoreTotal is the Score column's GroupSummary: the sum of a group's scores.
func scoreTotal(rows iter.Seq[*account]) string {
	total := 0
	for a := range rows {
		total += a.score
	}
	return strconv.Itoa(total)
}

// saveFile asks where to save a file; the tests answer instead.
var saveFile = widget.SaveFile

// exportButton saves the rows t shows, as filtered, sorted and grouped, in a
// file of type ext that write writes, and says so in status.
func exportButton(t *widget.DataGridViewWidget[account, int], status *widget.LabelWidget, ext string,
	write func(w io.Writer, header []string, rows [][]string) error) *widget.ButtonWidget {
	return widget.Button("Export " + strings.ToUpper(ext)).OnClick(func() {
		path := saveFile(nil, "Export", "accounts."+ext)
		if path == "" {
			return // canceled
		}
		header, rows := t.ShownCells()
		f, err := os.Create(path)
		if err == nil {
			err = write(f, header, rows)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			status.SetText("Export failed: " + err.Error())
			return
		}
		status.SetText(fmt.Sprintf("Exported %d rows to %s", len(rows), filepath.Base(path)))
	})
}

// rowDragging is the table's row dragging: Reorder rows moves them in the
// table (unsorted, ungrouped and unsearched), Drag rows out drops the chosen
// rows on the bin. The grid does one at a time: the later wins.
func rowDragging(t *widget.DataGridViewWidget[account, int]) widget.Control {
	moved := widget.Label("").Muted()
	t.OnRowsReordered(func() { moved.SetText("Rows moved") })
	bin := widget.Label("Drop rows here").Padding(8)
	widget.OnDrop(bin, func(rows []*account) { bin.SetText(fmt.Sprintf("Dropped %d rows", len(rows))) })
	var reorder, dragOut *widget.ToggleWidget
	reorder = widget.Toggle("Reorder rows").OnChange(func() {
		on := reorder.Active()
		t.SetRowReorder(on)
		if on {
			dragOut.SetActive(false)
		}
	})
	dragOut = widget.Toggle("Drag rows out").OnChange(func() {
		if !dragOut.Active() {
			t.DragRows(nil)
			return
		}
		t.DragRows(func(rows []*account) any { return rows })
		reorder.SetActive(false)
	})
	return widget.HBox(8).Add(reorder, dragOut, bin, moved)
}

// liveUpdates fails or fixes a hundred accounts every 100 ms until stop
// closes.
func liveUpdates(t *widget.DataGridViewWidget[account, int], stop <-chan struct{}) {
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for n := 0; ; n++ {
		select {
		case <-stop:
			return
		case <-tick.C:
		}
		for i := range 100 {
			t.UpdateRow((n*7919+i*104729)%100_000, func(a *account) {
				a.score = (a.score + 7) % 997
				if a.status == "ok" {
					a.status = "failed"
				} else {
					a.status = "ok"
				}
			})
		}
	}
}

// searchIcon is a magnifying glass drawn in code: a ring and a handle.
func searchIcon() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	ink := color.RGBA{120, 120, 120, 255}
	for y := range 32 {
		for x := range 32 {
			dx, dy := float64(x-13), float64(y-13)
			d := math.Hypot(dx, dy)
			ring := d > 7.5 && d < 10
			handle := x > 19 && x-y > -1 && x-y < 3 && x < 29
			if ring || handle {
				img.SetRGBA(x, y, ink)
			}
		}
	}
	return ui.NewBitmap(img)
}
