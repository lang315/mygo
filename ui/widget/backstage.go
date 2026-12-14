//go:build widget_unported

package widget

import (
	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/ui"
)

// BackstageWidget is a ribbon's Backstage view, as Office's File tab opens:
// it covers the whole form, with a column of commands and pages at the
// start, under a back arrow, and the selected page's content filling the
// rest. The back arrow and Escape close it, and the focus goes back to where
// it was; Up and Down move in the column, and Enter opens a page or runs a
// command. While it shows, the form under it takes no pointer, keys or
// focus. SetBackstage makes one.
type BackstageWidget struct {
	common[BackstageWidget]
	r        *RibbonWidget
	title    string
	items    []backstageItem
	sel      int // the page shown, an index of items, -1 for none
	hl       int // the item the arrows are on, -1 for none
	open     bool
	seen     int     // the ribbon's hides the last build saw: a hide closes the Backstage
	back     Control // the control the key tips took the focus from, which gets it back
	onClosed func()
	// What only the drawing thread touches, under mu while building: the
	// context of the ribbon's build, the column, and the item being built.
	c   *ui.Context
	col ui.Element
	cur int
	// The functions handed to ui, made once.
	cover, inside, column, entries, content, scroll, page, tabText, arrow, itemText, mnemonic func()
}

// backstageItem is an entry of the column: a page (content may be nil), a
// command (fn may be nil), or a separator.
type backstageItem struct {
	text      string
	content   Control
	fn        func()
	page, sep bool
}

// SetBackstage gives the ribbon a Backstage view, and a first tab titled
// title, in the theme's accent, that opens it: a click, its key tip, or Alt
// and its letter. A second call retitles the same Backstage and returns it.
func (r *RibbonWidget) SetBackstage(title string) *BackstageWidget {
	var s *BackstageWidget
	r.change(func() {
		if r.backstage == nil {
			s = &BackstageWidget{r: r, sel: -1, hl: -1}
			s.init(s)
			s.cover, s.inside, s.column, s.entries = s.buildCover, s.buildInside, s.buildColumn, s.buildEntries
			s.content, s.scroll, s.page = s.buildContent, s.buildScroll, s.buildPage
			s.tabText, s.arrow, s.itemText = s.buildTabText, s.buildArrow, s.buildItemText
			s.mnemonic = func() { s.openFor(nil) } // at the end of the form's build: the key's release draws it
			r.backstage, r.fileTab, r.fileTip, r.stage = s, s.buildTab, s.tip, s.buildStage
		}
		s = r.backstage.(*BackstageWidget)
		s.title = title
	})
	return s
}

// AddPage adds a page titled text to the column, after its entries, which
// shows content. The first page shows when the Backstage first opens.
func (s *BackstageWidget) AddPage(text string, content Control) *BackstageWidget {
	s.r.change(func() {
		s.items = append(s.items, backstageItem{text: text, content: content, page: true})
		adopt(&s.core, content)
	})
	return s
}

// AddCommand adds a command such as Save or Exit to the column: choosing it
// closes the Backstage and runs fn on the event goroutine, then OnClosed.
func (s *BackstageWidget) AddCommand(text string, fn func()) *BackstageWidget {
	s.r.change(func() { s.items = append(s.items, backstageItem{text: text, fn: fn}) })
	return s
}

// AddSeparator adds a line between the column's entries, which the arrows
// pass.
func (s *BackstageWidget) AddSeparator() *BackstageWidget {
	s.r.change(func() { s.items = append(s.items, backstageItem{sep: true}) })
	return s
}

// Show opens the Backstage, and Close closes it. Neither runs OnClosed, as a
// setter runs no handler.
func (s *BackstageWidget) Show() *BackstageWidget {
	s.r.change(func() { s.openFor(nil) })
	return s
}

func (s *BackstageWidget) Close() *BackstageWidget {
	s.r.change(func() { s.shut(false) })
	return s
}

// IsOpen reports whether the Backstage shows.
func (s *BackstageWidget) IsOpen() bool { mu.Lock(); defer mu.Unlock(); return s.open }

// OnClosed runs fn, on the event goroutine, after the user closed the
// Backstage: with the back arrow, Escape, or a command (after its fn).
func (s *BackstageWidget) OnClosed(fn func()) *BackstageWidget {
	s.r.change(func() { s.onClosed = fn })
	return s
}

// openFor opens the Backstage, on the page it showed last, the first page
// the first time; the focus goes back to back as it closes, when set. Under
// mu.
func (s *BackstageWidget) openFor(back Control) {
	if s.open {
		return
	}
	s.open, s.back = true, back
	s.seen = s.r.hides // only a hide from now on closes it
	if s.sel < 0 {
		for i, it := range s.items {
			if it.page {
				s.sel = i
				break
			}
		}
	}
	s.hl = s.sel
}

// shut closes the Backstage, giving the focus back to the control the key
// tips took it from, and posts OnClosed when the user closed it. Under mu.
func (s *BackstageWidget) shut(user bool) {
	s.open = false
	if s.back != nil {
		focusLater(s.back)
		s.back = nil
	}
	if fn := s.onClosed; user && fn != nil {
		Post(fn)
	}
}

// activate shows item i, a page, or runs it, a command, closing the
// Backstage. Under mu, building.
func (s *BackstageWidget) activate(i int) {
	it := s.items[i]
	if it.page {
		s.sel, s.hl = i, i
		return
	}
	if it.fn != nil {
		Post(it.fn)
	}
	s.shut(true)
}

// step returns the entry after the one the arrows are on, d 1, or before it,
// d -1, past separators; the same one at an end. Under mu.
func (s *BackstageWidget) step(d int) int {
	for i := s.hl + d; i >= 0 && i < len(s.items); i += d {
		if !s.items[i].sep {
			return i
		}
	}
	return s.hl
}

// tip opens the Backstage for tp, the File tab's tip unless disabled,
// giving the focus back to back as it closes, and reports whether it did.
// Under mu (fileTip).
func (s *BackstageWidget) tip(tp ribbonTip, back Control) bool {
	if tp.w != Control(s) || tp.el.IsDisabled() {
		return false
	}
	s.openFor(back)
	return true
}

// buildTab builds the File tab, first in the ribbon's strip, in the theme's
// accent, with its access key and its tip among the tabs'. It keeps the
// focus where it is as it is pressed, for the Backstage to give it back.
// Under mu, in the strip (fileTab).
func (s *BackstageWidget) buildTab(c *ui.Context) {
	r, t := s.r, c.Theme()
	s.c = c
	e := ui.ButtonBase(c).Unfocusable().KeepFocus().Role(ui.RoleButton).Label(s.title).AlignSelf(ui.Stretch).AlignItems(ui.Center).
		Padding(t.Space(1), t.Space(3)).Background(t.Accent).TextColor(t.AccentText)
	if r.disabled {
		e.Disabled(true)
	}
	if e.Hovered() && !e.IsDisabled() {
		e.Background(t.AccentHover)
	}
	e.Children(s.tabText)
	if sl := keyTip(s.title, &r.sb.taken); sl >= 0 {
		registerMnemonic(rune(tipLetters[sl])|0x20, e, r, s.mnemonic) // lower case, as foldKey gives
		if r.tips == tipsTabs {
			r.badge(e, sl, s, -1)
		}
	}
	if e.Clicked() {
		s.openFor(nil)
	}
}

func (s *BackstageWidget) buildTabText() {
	ui.Text(s.c, s.title).SingleLine().AccessHidden(true) // the tab's label
}

// buildStage builds the Backstage over the form while it shows. The ribbon
// out of sight since the last build (its page hidden, its form shown again)
// closes it, as a gallery's drop-down, without OnClosed: no user closed it.
// Under mu, at the end of the ribbon's build (stage).
func (s *BackstageWidget) buildStage(c *ui.Context) {
	s.c = c
	if s.seen != s.r.hides {
		s.seen = s.r.hides
		s.shut(false)
	}
	if !s.open {
		return
	}
	ui.Overlay(c, s.cover)
}

func (s *BackstageWidget) buildCover() { render(s.c, s) }

// build builds the Backstage: a modal box over the whole window, as a
// dialog's backdrop, holding the column and the page. Under mu, in the
// overlay.
func (s *BackstageWidget) build(c *ui.Context) ui.Element {
	t := c.Theme()
	root := ui.Row(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).Modal().Role(ui.RoleDialog).Label(s.title).
		Background(t.Background).AlignItems(ui.Stretch)
	if root.OverlayShortcut(0, ui.KeyEscape) {
		s.shut(true)
	}
	root.Children(s.inside)
	return root
}

func (s *BackstageWidget) buildInside() {
	s.column()
	s.content()
}

// buildColumn builds the column, in the accent, which answers Up, Down and
// Enter: the first element to take the focus, it has it as the modal box
// shows. Under mu, building.
func (s *BackstageWidget) buildColumn() {
	c, t := s.c, s.c.Theme()
	col := ui.Column(c).Width(t.Rem(13)).Shrink(0).Background(t.Accent).TextColor(t.AccentText).
		Padding(t.Space(1), 0).Focusable().FocusRing(false)
	switch {
	case col.Shortcut(0, ui.KeyUp):
		s.hl = s.step(-1)
	case col.Shortcut(0, ui.KeyDown):
		s.hl = s.step(1)
	case col.Shortcut(0, ui.KeyEnter) && s.hl >= 0:
		s.activate(s.hl)
	}
	s.col = col
	col.Children(s.entries)
}

// buildEntries builds the back arrow, then the entries: each page lit while
// shown, and the one the arrows are on. Under mu, in the column.
func (s *BackstageWidget) buildEntries() {
	c, t := s.c, s.c.Theme()
	back := s.entry(c).Label(l10n.Close())
	back.Children(s.arrow)
	if back.Clicked() {
		s.shut(true)
	}
	for i := range s.items {
		it := &s.items[i]
		if it.sep {
			ui.Box(c).Height(1).Margin(t.Space(1), t.Space(4)).Background(t.AccentText.Alpha(0.4))
			continue
		}
		e := s.entry(c).Label(it.text)
		if it.page {
			e.Checked(i == s.sel) // assistive technology reads the page shown
		}
		switch {
		case it.page && i == s.sel:
			e.Background(t.AccentPressed)
		case i == s.hl || e.Hovered():
			e.Background(t.AccentHover)
		}
		if i == s.hl {
			s.col.ActiveDescendant(e) // assistive technology reads the entry the arrows are on
		}
		s.cur = i
		e.Children(s.itemText)
		if e.Clicked() {
			s.activate(i)
		}
	}
}

// entry builds a button of the column, which leaves the focus to it. Under
// mu, building.
func (s *BackstageWidget) entry(c *ui.Context) ui.Element {
	t := c.Theme()
	return ui.ButtonBase(c).Unfocusable().KeepFocus().Role(ui.RoleButton).AlignItems(ui.Center).Padding(t.Space(1.5), t.Space(4))
}

// buildArrow draws the back arrow: a chevron pointing to the start.
func (s *BackstageWidget) buildArrow() {
	deg := float32(90)
	if s.c.Direction() == ui.RightToLeft {
		deg = -90
	}
	ui.Icon(s.c, chevronDown).FontSize(s.c.Theme().Space(4)).Rotate(deg)
}

func (s *BackstageWidget) buildItemText() {
	ui.Text(s.c, s.items[s.cur].text).SingleLine().AccessHidden(true) // the entry's label
}

// shown is the content of the page shown, nil for none. Under mu.
func (s *BackstageWidget) shown() Control {
	if s.sel < 0 { // items only grow: a page selected stays
		return nil
	}
	return s.items[s.sel].content
}

// buildContent builds the page shown, filling the rest, in a scroller as a
// tab control's page (buildPage) unless it scrolls itself. Under mu,
// building.
func (s *BackstageWidget) buildContent() {
	c, t := s.c, s.c.Theme()
	box := ui.Column(c).Grow(1).Basis(0).Padding(t.Space(4), t.Space(6))
	switch w := s.shown(); {
	case w == nil:
	case isViewport(w):
		box.Children(s.page)
	default:
		box.Children(s.scroll)
	}
}

func (s *BackstageWidget) buildScroll() { ui.Scroll(s.c).Grow(1).FillViewport().Children(s.page) }

func (s *BackstageWidget) buildPage() {
	w := s.shown()
	outer := axis
	axis = vertical
	e := render(s.c, w)
	axis = outer
	if isViewport(w) {
		e.Grow(1)
	}
}

func (s *BackstageWidget) children() []Control {
	var cs []Control
	for _, it := range s.items {
		if it.content != nil {
			cs = append(cs, it.content)
		}
	}
	return cs
}
