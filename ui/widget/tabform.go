//go:build widget_unported

package widget

import (
	"slices"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/ui"
)

// headerTabs draws a form's title tabs (Form.titleTabs) in its header bar,
// in place of the title, and tabPage builds the page alone of a TabControl
// whose tabs the header bar drew in this frame: both installed by
// SetTitleTabs, so that an app without title tabs does not link them.
// Under mu.
var (
	headerTabs func(c *ui.Context, h *HeaderBarWidget, row ui.Element)
	tabPage    func(c *ui.Context, n *TabControlWidget) (ui.Element, bool)
)

// SetTitleTabs draws t's tabs in the form's title bar, as a browser does,
// and t's pages fill the form: t becomes its content (SetContent). The
// title bar is the header bar's (UseHeaderBar, made when the form has
// none): its start and end widgets stay on either side of the tabs, which
// take the place of the title. The window buttons keep their place and the
// tabs stop before them, cut where more than fit (Ctrl+Tab still reaches
// them); the empty part of the strip moves the window. Call it before Show.
//
// Ctrl+Tab and Ctrl+Shift+Tab show the next and the previous page, from
// wherever the focus is; Ctrl+W closes the page shown when the tabs close
// (SetClosable, OnPageClosing), and Ctrl+T clicks the "+"
// (SetNewPageButton). nil puts the title back and leaves the content.
func (w *Form) SetTitleTabs(t *TabControlWidget) *Form {
	if t != nil && w.HeaderBar() == nil {
		w.UseHeaderBar("")
	}
	w.change(func() {
		w.titleTabs = t
		if t != nil {
			w.root = t
			headerTabs, tabPage = headerBarTabs, titlePage
		}
	})
	return w
}

// SetNewPageButton puts a "+" after the last tab, which runs fn on the
// event goroutine for the app to add a page (AddPage), as a browser's
// does: the last page fn adds shows, and OnSwitch runs. Ctrl+T clicks it
// while the focus is in the control, or anywhere in a form whose title bar
// shows the tabs (Form.SetTitleTabs). nil takes it away.
func (n *TabControlWidget) SetNewPageButton(fn func()) *TabControlWidget {
	n.change(func() {
		n.newPage = fn
		switch {
		case fn == nil:
			n.plus = nil
		case n.plus == nil:
			n.plus = plusTabs(n)
		}
	})
	return n
}

// plusTabs returns the strip of n with a "+" (TabControlWidget.plus): the
// tabs, cut where they would push the "+" out, then the "+", in a row, and
// Ctrl+T on col. It makes its functions once, so that a frame makes none.
func plusTabs(n *TabControlWidget) func(c *ui.Context, col ui.Element, p *int) ui.Element {
	click := func() { Post(n.addNewPage) }
	return func(c *ui.Context, col ui.Element, p *int) ui.Element {
		col.OnShortcut(ui.Ctrl, ui.KeyT, click)
		row := ui.Row(c).Gap(c.Theme().Space(1))
		return row.Children(func() {
			n.tabs(c, col, p).Shrink(1).MinWidth(0).ClipX()
			n.plusButton(c)
		})
	}
}

// plusButton builds the "+", named New. Under mu.
func (n *TabControlWidget) plusButton(c *ui.Context) {
	t := c.Theme()
	b := ui.ButtonBase(c).Label(l10n.MenuNew()).Padding(t.Space(1)).Radius(t.Radius)
	if b.Hovered() {
		b.Background(t.Text.Alpha(0.12))
	}
	b.Children(func() { ui.Icon(c, editIcon(EditPlus)).FontSize(16 * c.Preferences().TextScale) })
	if b.Clicked() {
		Post(n.addNewPage)
	}
}

// addNewPage runs the "+"'s function, on the event goroutine, then shows
// the last page it added, if any, and runs OnSwitch.
func (n *TabControlWidget) addNewPage() {
	mu.Lock()
	fn, before := n.newPage, slices.Clone(n.keys)
	mu.Unlock()
	if fn == nil {
		return
	}
	fn()
	var switched func()
	n.change(func() {
		for i := len(n.keys) - 1; i >= 0; i-- {
			if !slices.Contains(before, n.keys[i]) {
				n.page.set(i)
				switched = n.onSwitch
				return
			}
		}
	})
	if switched != nil {
		switched()
	}
}

// headerBarTabs draws the title tabs of h's form in h's row: its start
// widgets, the tabs, cut before the "+", the "+", room that moves the
// window, and its end widgets; and it answers the tabs' keys, which act
// from wherever the focus is. Under mu, as h builds (headerTabs).
func headerBarTabs(c *ui.Context, h *HeaderBarWidget, row ui.Element) {
	n := h.win.titleTabs
	n.titleKeys(c) // before bind: the page a key shows draws in this frame
	p, _ := n.page.bind()
	for _, w := range h.start {
		render(c, w)
	}
	if headerQAT != nil { // a ribbon's Quick Access Toolbar (ribbon_qat.go)
		headerQAT(c, h)
	}
	strip := n.tabs(c, row, p).Shrink(1).MinWidth(0).ClipX()
	if n.newPage != nil {
		n.plusButton(c)
	}
	ui.Spacer(c)
	for i := len(h.end) - 1; i >= 0; i-- {
		render(c, h.end[i])
	}
	n.endStrip(c, strip, p)
	n.titled = true
}

// titleKeys answers Ctrl+Tab, Ctrl+Shift+Tab, Ctrl+W and Ctrl+T, wherever
// the focus is, unless a focused element took the key (the closable tabs
// take Ctrl+Tab). Under mu, as the header bar builds.
func (n *TabControlWidget) titleKeys(c *ui.Context) {
	l := len(n.pages)
	for _, k := range [...]struct {
		mods ui.Modifiers
		d    int
	}{{ui.Ctrl, 1}, {ui.Ctrl | ui.Shift, -1}} {
		if c.Shortcut(k.mods, ui.KeyTab) && l > 1 {
			n.page.set((n.shownIndex() + k.d + l) % l)
			if n.onSwitch != nil {
				Post(n.onSwitch)
			}
		}
	}
	if n.closable != nil && c.Shortcut(ui.Ctrl, ui.KeyW) && l > 0 {
		n.askClose(n.keys[n.shownIndex()])
	}
	if n.newPage != nil && c.Shortcut(ui.Ctrl, ui.KeyT) { // else the key is the form's (Form.Shortcut)
		Post(n.addNewPage)
	}
}

// titlePage builds n's page alone, filling the form, when its form's header
// bar drew its tabs in this frame. Under mu, as n builds (tabPage).
func titlePage(c *ui.Context, n *TabControlWidget) (ui.Element, bool) {
	if f := buildingForm; !n.titled || f == nil || f.titleTabs != n {
		return ui.Element{}, false
	}
	n.titled = false
	return ui.Column(c).Children(func() {
		if i := n.page.shown; i >= 0 && i < len(n.pages) {
			buildPage(c, n.pages[i])
		}
	}), true
}
