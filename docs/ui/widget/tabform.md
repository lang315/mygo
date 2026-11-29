# Tabbed form

`Form.SetTitleTabs(tabs)` draws a `TabControl`'s tabs in the form's title
bar, as a browser does and as DevExpress's `TabForm`. The tab control's pages
fill the form under them. `TabControl.SetNewPageButton(fn)` puts a "+" after
the last tab, which the app answers by adding a page.

```go
tabs := widget.TabControl().AddPage("Document 1", widget.MultilineTextBox()).SetClosable(true)
n := 1
tabs.SetNewPageButton(func() {
	n++
	tabs.AddPage(fmt.Sprintf("Document %d", n), widget.MultilineTextBox())
})
tabs.OnPageClosing(func(page widget.Control) bool { return true }) // ask to save here
widget.NewForm("Editor", 900, 600).SetTitleTabs(tabs).Show()
```

- `SetTitleTabs(t)` makes `t` the form's content, as `SetContent` does. Call
  it before `Show`, as `UseHeaderBar`: the title bar is hidden when the
  window is made.
  - The tabs are drawn by the form's header bar. `SetTitleTabs` makes one
    (`UseHeaderBar("")`) when the form has none. Its `PackStart` and
    `PackEnd` widgets, and a ribbon's Quick Access Toolbar, stay at its ends,
    around the tabs. The tabs take the place of the title, which does not
    show.
  - On every OS the window buttons keep their place, and the tabs stop before
    them: the header bar leaves `c.TitleBar()`'s insets free. More tabs than
    fit are cut at the "+", which stays in view; Ctrl+Tab still reaches them.
  - Under a Wayland compositor that decorates windows, its title bar shows
    above the tabs unless the header bar draws the only one:
    `form.HeaderBar().ClientDecorations(true)`, before `Show`.
  - The empty part of the strip moves the window, as the rest of a header
    bar does. A tab and the "+" do not.
  - The tab control draws its tabs itself, over its pages, while the header
    bar is hidden and when it shows outside its form. `SetTitleTabs(nil)` puts the
    title back and leaves the content.
- `SetNewPageButton(fn)` runs `fn` on the event goroutine when the user
  clicks the "+" or presses Ctrl+T. The last page `fn` adds shows, and
  `OnSwitch` runs; a `fn` that adds none changes nothing. The "+" is named
  New for screen readers. In a tab control not in a title bar, the "+"
  follows its last tab too, and Ctrl+T works while the focus is in the
  control. `nil` takes the "+" and Ctrl+T away.
- Closable tabs work as in any tab control (`SetClosable`, `OnPageClosing`;
  see `TabControl` in [widget.md](../widget.md)).

## Keys

In a form with title tabs these act from wherever the focus is, unless the
focused control takes the key:

- Ctrl+Tab and Ctrl+Shift+Tab show the next and the previous page, wrapping,
  and run `OnSwitch`.
- Ctrl+W closes the page shown through `OnPageClosing`, when the tabs are
  closable. When they are not, the key is left to the form (`Form.Shortcut`).
- Ctrl+T clicks the "+", when there is one; otherwise the key is left to the
  form.

The keys are Ctrl on macOS too, as Ctrl+Tab is there in browsers: Cmd+W is
the default menu's Close Window.

## Not done

- Dragging a tab out into a window of its own, or between windows.
- Reordering tabs by drag, and a menu of the tabs that do not fit.
