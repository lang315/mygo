package widget

import (
	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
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
	r     *RibbonWidget
	title string
	items []backstageItem
	sel   int // the page shown, an index of items, -1 for none
	hl    int // the item the arrows are on, -1 for none
	open  bool
	// back is what had the focus before the key tips that opened it, which
	// gets it back as it closes; none else. A window's.
	back     ui.Element
	onClosed func()
}

// backstageItem is an entry of the column: a page (content may be nil), a
// command (fn may be nil), or a separator.
type backstageItem struct {
	text      string
	content   Control
	fn        func()
	page, sep bool
}

// fileKey is the key of the File tab's tip in ribbonView.others.
type fileKey struct{}

// SetBackstage gives the ribbon a Backstage view, and a first tab titled
// title, in the theme's accent, that opens it: a click, its key tip, or Alt
// and its letter. A second call retitles the same Backstage and returns it.
func (r *RibbonWidget) SetBackstage(title string) *BackstageWidget {
	var s *BackstageWidget
	r.change(func() {
		if r.backstage == nil {
			s = &BackstageWidget{r: r, sel: -1, hl: -1}
			s.init(s)
			r.backstage, r.fileTab, r.fileTip, r.stage = s, s.buildTab, s.tip, s.buildStage
			r.fileName = func() string { return s.title }
		}
		s = r.backstage.(*BackstageWidget)
		s.title = title
		s.changed()
	})
	return s
}

// AddPage adds a page titled text to the column, after its entries, which
// shows content. The first page shows when the Backstage first opens.
func (s *BackstageWidget) AddPage(text string, content Control) *BackstageWidget {
	s.change(func() {
		s.items = append(s.items, backstageItem{text: text, content: content, page: true})
		adopt(&s.core, content)
	})
	return s
}

// AddCommand adds a command such as Save or Exit to the column: choosing it
// closes the Backstage and runs fn on the event goroutine, then OnClosed.
func (s *BackstageWidget) AddCommand(text string, fn func()) *BackstageWidget {
	s.change(func() { s.items = append(s.items, backstageItem{text: text, fn: fn}) })
	return s
}

// AddSeparator adds a line between the column's entries, which the arrows
// pass.
func (s *BackstageWidget) AddSeparator() *BackstageWidget {
	s.change(func() { s.items = append(s.items, backstageItem{sep: true}) })
	return s
}

// Show opens the Backstage, and Close closes it. Neither runs OnClosed, as a
// setter runs no handler.
func (s *BackstageWidget) Show() *BackstageWidget {
	s.change(func() { s.openFor(ui.Element{}) })
	return s
}

func (s *BackstageWidget) Close() *BackstageWidget {
	s.change(func() { s.shut(false) })
	return s
}

// IsOpen reports whether the Backstage shows.
func (s *BackstageWidget) IsOpen() bool { mu.Lock(); defer mu.Unlock(); return s.open }

// OnClosed runs fn, on the event goroutine, after the user closed the
// Backstage: with the back arrow, Escape, or a command (after its fn).
func (s *BackstageWidget) OnClosed(fn func()) *BackstageWidget {
	s.change(func() { s.onClosed = fn })
	return s
}

// openFor opens the Backstage, on the page it showed last, the first page
// the first time; the focus goes back to back as it closes, when set. Under
// mu.
func (s *BackstageWidget) openFor(back ui.Element) {
	if s.open {
		return
	}
	s.open, s.back = true, back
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

// shut closes the Backstage, and posts OnClosed when the user closed it.
// Under mu.
func (s *BackstageWidget) shut(user bool) {
	if !s.open {
		return
	}
	s.open = false
	if fn := s.onClosed; user && fn != nil {
		Post(fn)
	}
}

// activate shows item i, a page, or runs it, a command, closing the
// Backstage. Under mu.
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

// tip opens the Backstage for tp, the File tab's tip, on e, unless disabled,
// giving the focus back to back as it closes, and reports whether tp was its
// tip (fileTip).
func (s *BackstageWidget) tip(tp ribbonTip, e, back ui.Element) bool {
	if tp.key != (fileKey{}) {
		return false
	}
	if e.Available() {
		s.change(func() { s.openFor(back) })
	} else {
		focusBack(back)
	}
	return true
}

// focusBack gives the focus to e once what runs now is done.
func focusBack(e ui.Element) {
	if e == (ui.Element{}) {
		return
	}
	ui.Current().Post(func() {
		if e.Available() {
			e.Focus()
		}
	})
}

// buildTab builds the File tab, first in the ribbon's strip, in the theme's
// accent, with its access key. It keeps the focus where it is as it is
// pressed, for the Backstage to give it back (fileTab).
func (s *BackstageWidget) buildTab(v *ribbonView, _ *ui.TabsParts) {
	r, c := s.r, v.c
	title := read(&s.core, func() string { return s.title })
	e := ui.ButtonBase().Role(ui.RoleButton).Label(title).TabStop(false)
	e.KeepFocus()
	e.Disabled(read(&r.core, func() bool { return r.disabled }))
	e.OnClick(func() { s.change(func() { s.openFor(ui.Element{}) }) })
	e.Style(style.Align(style.Stretch), style.Direction(style.Horizontal), style.Justify(style.Center), style.Dynamic(func() style.Attr {
		v.win.skin.Get()
		t := c.Theme()
		return style.Of(style.Padding(t.Space(1), t.Space(3)), style.Background(t.Accent), style.TextColor(t.AccentText),
			style.Hover(style.Background(t.AccentHover)), style.Align(style.Center))
	}))
	e.Children(func() { ui.Text(title).AccessHidden(true).Style(style.SingleLine(true)) }) // the tab's label
	key := fileKey{}
	v.others[key] = e
	for _, tp := range v.shown {
		if tp.key == key {
			v.badge(tp)
		}
	}
	ui.OnCleanup(func() {
		if v.others[key] == e {
			delete(v.others, key)
		}
	})
	if v.win.answersMnemonics() {
		ui.DynamicOn(read(&r.core, func() int {
			for _, tp := range r.tabTips() {
				if tp.key == key {
					return int(tp.slot)
				}
			}
			return -1
		}), func(sl int) {
			if sl < 0 {
				return
			}
			k, ch := tipKey(sl), rune(tipLetters[sl])|0x20 // lower case, as foldKey gives
			for _, mods := range []ui.Modifiers{ui.Alt, ui.Alt | ui.Shift} {
				ui.ShortcutWhen(mods, k, func() bool { return e.Available() && v.win.form.leavesMnemonic(ch, k) }, func() {
					s.change(func() { s.openFor(ui.Element{}) })
				})
			}
		})
	}
}

// buildStage builds the Backstage over the form while it shows. The ribbon
// out of sight (hidden, its page hidden, its form closed) closes it, as a
// gallery's drop-down, without OnClosed: no user closed it (stage).
func (s *BackstageWidget) buildStage(v *ribbonView) {
	c := v.c
	shut := func() {
		mu.Lock()
		open := s.open
		mu.Unlock()
		if open {
			locked(func() { s.shut(false); s.changed() })
		}
	}
	hidden := read(&s.r.core, s.r.isHidden)
	sight := func() bool { return !hidden() && v.win.shows(v.col) }
	ui.Watch(sight, func(on, _ bool) {
		if !on {
			shut()
		}
	})
	ui.OnCleanup(shut)
	open := read(&s.core, func() bool { return s.open })
	ui.Show(func() bool { return open() && sight() }, func() {
		ui.Overlay(func() { render(s, vertical, nil) })
		// The focus goes back where the key tips took it from, after the
		// modal box's own.
		ui.OnCleanup(func() {
			mu.Lock()
			back := s.back
			s.back = ui.Element{}
			mu.Unlock()
			if back != (ui.Element{}) {
				c.Post(func() {
					if back.Available() {
						back.Focus()
					}
				})
			}
		})
	})
}

// build builds the Backstage: a modal box over the whole window, as a
// dialog's backdrop, holding the column and the page.
func (s *BackstageWidget) build(c *ui.Context) ui.Element {
	root := ui.Row().Role(ui.RoleDialog).Label(read(&s.core, func() string { return s.title }))
	root.Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Align(style.Stretch),
		style.Dynamic(func() style.Attr { return style.Background(c.Theme().Background) }))
	root.Modal()
	root.OverlayShortcut(0, ui.KeyEscape, func() { s.change(func() { s.shut(true) }) })
	root.Children(func() {
		s.column(c)
		s.content(c)
	})
	return root
}

// column builds the column, in the accent, which answers Up, Down and Enter:
// the first element to take the focus, it has it as the modal box shows.
func (s *BackstageWidget) column(c *ui.Context) {
	col := ui.Column().Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Width(t.Rem(13)), style.Background(t.Accent), style.TextColor(t.AccentText), style.Padding(t.Space(1), 0))
	}))
	col.Focusable()
	col.FocusRing(false)
	col.AutoFocus()
	col.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyUp:
			s.change(func() { s.hl = s.step(-1) })
		case ui.KeyDown:
			s.change(func() { s.hl = s.step(1) })
		case ui.KeyEnter:
			s.change(func() {
				if s.hl >= 0 && s.hl < len(s.items) {
					s.activate(s.hl)
				}
			})
		default:
			return false
		}
		return true
	})
	col.Children(func() {
		back := s.entry(c, func() bool { return false })
		back.Label(l10n.Close())
		back.OnClick(func() { s.change(func() { s.shut(true) }) })
		back.Children(func() {
			ui.Icon(chevronDown).Style(style.Dynamic(func() style.Attr {
				deg := float32(90) // a chevron pointing to the start
				if c.Direction() == ui.RightToLeft {
					deg = -90
				}
				return style.Of(style.FontSize(c.Theme().Space(4)), style.Rotate(deg))
			}))
		})
		ui.For(read(&s.core, func() []int {
			n := make([]int, len(s.items))
			for i := range n {
				n[i] = i
			}
			return n
		}), func(i int) int { return i }, func(i int) {
			mu.Lock()
			it := s.items[i]
			mu.Unlock()
			if it.sep {
				ui.Row().Style(style.Height(1), style.Dynamic(func() style.Attr {
					t := c.Theme()
					return style.Of(style.Margin(t.Space(1), t.Space(4)), style.Background(t.AccentText.Alpha(0.4)))
				}))
				return
			}
			on := read(&s.core, func() bool { return it.page && s.sel == i })
			lit := read(&s.core, func() bool { return s.hl == i })
			e := s.entry(c, func() bool { return on() || lit() })
			e.Label(it.text)
			if it.page {
				e.Checked(on) // assistive technology reads the page shown
			}
			e.OnClick(func() { s.change(func() { s.activate(i) }) })
			e.Children(func() { ui.Text(it.text).AccessHidden(true).Style(style.SingleLine(true)) }) // the entry's label
			ui.Watch(lit, func(now, _ bool) {
				if now {
					col.ActiveDescendant(e) // assistive technology reads the entry the arrows are on
				}
			})
			e.Style(style.Dynamic(func() style.Attr {
				t := c.Theme()
				switch {
				case on():
					return style.Background(t.AccentPressed)
				case lit():
					return style.Background(t.AccentHover)
				}
				return style.Attr{}
			}))
		})
	})
}

// entry builds a button of the column, which leaves the focus to it, lit on
// hover unless lit says it has its own fill.
func (s *BackstageWidget) entry(c *ui.Context, lit func() bool) ui.Element {
	e := ui.ButtonBase().Role(ui.RoleButton).TabStop(false)
	e.KeepFocus()
	e.Style(style.Direction(style.Horizontal), style.Align(style.Stretch), style.Dynamic(func() style.Attr {
		t := c.Theme()
		a := style.Of(style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(4)))
		if !lit() {
			a = style.Of(a, style.Hover(style.Background(t.AccentHover)))
		}
		return a
	}))
	return e
}

// content builds the page shown, filling the rest, as a tab control's page.
func (s *BackstageWidget) content(c *ui.Context) {
	ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Padding(t.Space(4), t.Space(6))
	})).Children(func() {
		ui.DynamicOn(read(&s.core, func() Control {
			if s.sel < 0 { // items only grow: a page selected stays
				return nil
			}
			return s.items[s.sel].content
		}), func(w Control) {
			if w != nil {
				buildPage(w)
			}
		})
	})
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
