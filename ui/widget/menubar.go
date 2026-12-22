package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// MenuBarWidget is a row of menus that mygo draws in the window's content,
// as WinForms' MenuStrip docked in a form: put it where it goes, as under
// a HeaderBar, which the system's menu bar (Form.SetMenuBar, MenuStrip)
// cannot do.
type MenuBarWidget struct {
	common[MenuBarWidget]
	menus []MenuItem
	sets  int // counts SetMenus: the titles are made anew at each
	// mode is the title that has the keyboard focus while F10 put the bar in
	// its keyboard mode, -1 outside it: the mode of its view (barView).
	mode int
}

// MenuBar makes a menu bar of menus: each MenuItem is a title, as
// "&File", and its Children the items of its menu, which have what
// MenuItem has (submenus, separators, check marks, shortcuts, icons,
// Disabled, Destructive). A click on a title opens its menu; while one
// shows, the pointer on another title opens that one instead, and Left
// and Right go to the menu before and after, past those disabled. Alt and
// the letter after "&" open a menu on its first item, before the
// controls' access keys, and the letters are underlined while Alt is held,
// except on macOS, where access keys are off (see mnemonics). Escape
// closes the menu, and the focus goes back to where it was. F10 takes the
// keyboard to the first bar of a form that has no bar of the system's, as the
// system's bar: its first title takes the focus, the arrows go along the bar, a
// letter or Down opens a menu, and Escape or F10 leave. Assistive technology
// sees a menu bar of menu items, and the menus as menus.
func MenuBar(menus ...MenuItem) *MenuBarWidget {
	b := &MenuBarWidget{menus: menus, mode: -1}
	b.init(b)
	b.lookAs(skinhook.KindMenuBar)
	b.setFills(true)
	return b
}

// SetMenus sets the menus of the bar; set them again when their items
// change.
func (b *MenuBarWidget) SetMenus(menus ...MenuItem) *MenuBarWidget {
	b.change(func() { b.menus = menus; b.sets++ })
	return b
}

// opensMenu reports whether the title it opens a menu: enabled, with an item
// that is not a separator.
func opensMenu(it MenuItem) bool {
	return !it.Disabled && slices.ContainsFunc(it.Children, func(c MenuItem) bool { return c.Text != "" })
}

// barKey returns the key that opens the title it with Alt, 0 for none.
func barKey(it MenuItem) rune {
	if _, key, _ := parseMnemonic(it.Text); opensMenu(it) {
		return key
	}
	return 0
}

// barView is a menu bar in a window, on whose thread alone it is used.
type barView struct {
	b      *MenuBarWidget
	c      *ui.Context
	form   *Form // whose keys open its menus, nil in no form and on macOS
	el     ui.Element
	menus  []MenuItem // of the titles shown
	titles []ui.Element
	open   []*ui.Signal[bool] // by title: whether its menu shows
	first  bool               // the next menu opens on its first item
	mode   *ui.Signal[int]    // MenuBarWidget.mode
	back   ui.Element         // what had the focus before the mode, to give it back
}

func (b *MenuBarWidget) build(c *ui.Context) ui.Element {
	win := windowOf(c)
	v := &barView{b: b, c: c, mode: ui.NewSignal(-1)}
	if win.answersMnemonics() && !win.measuring {
		v.form = win.form
		v.answersKeys()
	}
	v.el = ui.Row().Role(ui.RoleMenuBar).Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		pad := style.Padding(t.Space(0.5), t.Space(1))
		if tk, scale := skinOf(c); tk != nil {
			return style.Of(pad, style.Background(tk.Chrome), style.MinHeight(tk.MenuBarStripHeight*scale))
		}
		return pad
	}))
	return v.el.Children(func() {
		ui.DynamicOn(read(&b.core, func() int { return b.sets }), func(int) { v.makeTitles() })
	})
}

// makeTitles makes a title for each menu.
func (v *barView) makeTitles() {
	mu.Lock()
	v.menus = v.b.menus
	mu.Unlock()
	v.titles = make([]ui.Element, len(v.menus))
	v.open = make([]*ui.Signal[bool], len(v.menus))
	for i := range v.menus {
		v.open[i] = ui.NewSignal(false)
	}
	for i := range v.menus {
		v.title(i)
	}
	ui.OnCleanup(func() { // after what goes with the titles, as the focus
		if v.mode.Peek() >= 0 {
			v.setMode(-1)
			v.c.Post(v.giveBack)
		}
	})
}

// title makes the title of menu i.
func (v *barView) title(i int) {
	c, it, open := v.c, v.menus[i], v.open[i]
	label, _, at := parseMnemonic(it.Text)
	opens, key := opensMenu(it), barKey(it)
	// The focus stays where it is, to go back to as the menu closes, and Tab
	// passes the titles by, as the system's bar.
	title := ui.Box().Role(ui.RoleMenuItem).Label(label).KeepFocus().Disabled(!opens)
	v.titles[i] = title
	title.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		hover, attrs := t.SurfaceHover, []style.Attr{style.Padding(t.Space(1), t.Space(2.5)), style.Radius(t.Radius)}
		if tk, scale := skinOf(c); tk != nil {
			// SurfaceHover is too near the Chrome to show. The item height while the
			// line fits it, the text centered.
			hover = tk.SurfacePressed
			attrs = append(attrs, style.MinHeight(tk.MenuBarItemHeight*scale), style.PaddingY(0), style.Justify(style.Center))
		}
		switch {
		case !opens:
			attrs = append(attrs, style.TextColor(t.TextMuted))
		case open.Get() || v.mode.Get() == i:
			attrs = append(attrs, style.Background(hover))
		default:
			attrs = append(attrs, style.Hover(style.Background(hover)))
		}
		return style.Of(attrs...)
	}))
	title.Children(func() {
		ui.DynamicOn(func() int {
			if v.form == nil || key == 0 || c.Modifiers()&ui.Alt == 0 && v.mode.Get() < 0 {
				return -1
			}
			return at
		}, func(at int) {
			look := style.Of(style.NoWrap(true), style.MaxLines(1))
			if at >= 0 {
				ui.Spans(mnemonicSpans(label, at)).BaseStyle(look)
			} else {
				ui.Text(label).BaseStyle(look)
			}
		})
	})
	if !opens {
		return
	}
	title.PopoverMenuButton(func(m *ui.Menu) {
		if v.first {
			v.first = false
			m.StartOnFirst()
		}
		m.OnAcross(func(d int) {
			if j := v.next(i, d); j != i {
				v.show(j)
			}
		})
		addItems(m, it.Children, true)
	}, ui.PopoverMenuButtonOptions{Open: open}).TabStop(false)
	title.OnKey(func(k ui.KeyEvent) bool { return v.modeKey(i, k) })
	title.OnHover(func(in bool) {
		if in && !open.Peek() && v.shows() { // another's menu shows: this one's, instead
			open.Set(true)
		}
	})
	title.OnFocus(func(on bool) {
		if on || v.mode.Peek() != i || v.shows() {
			return
		}
		to := c.FocusedElement()
		c.Post(func() { // ui is moving the focus now
			if v.mode.Peek() == i && !v.shows() {
				// A click or Tab took the focus elsewhere, where it stays; with the
				// bar hidden it went nowhere.
				v.leave(to == ui.Element{})
			}
		})
	})
	ui.Watch(open.Get, func(on, _ bool) {
		if !on && !v.shows() {
			v.leave(true) // the menu opened in the mode closed
		}
	})
	if v.form != nil && key != 0 && slices.IndexFunc(v.menus, func(o MenuItem) bool { return barKey(o) == key }) == i {
		if k, ok := mnemonicKey(key); ok {
			for _, mods := range []ui.Modifiers{ui.Alt, ui.Alt | ui.Shift} {
				ui.ShortcutWhen(mods, k, func() bool { return v.el.Available() && !v.form.takesAlt(k) }, func() { v.show(i) })
			}
		}
	}
}

// shows reports whether a menu of the bar shows.
func (v *barView) shows() bool {
	return slices.ContainsFunc(v.open, func(o *ui.Signal[bool]) bool { return o.Peek() })
}

// show opens menu i on its first item.
func (v *barView) show(i int) {
	v.first = true
	v.open[i].Set(true)
}

// next returns the menu that opens after i, by d (1 or -1), round the
// bar; i itself when no other opens.
func (v *barView) next(i, d int) int {
	n := len(v.menus)
	for k := 1; k < n; k++ {
		if j := ((i+d*k)%n + n) % n; opensMenu(v.menus[j]) {
			return j
		}
	}
	return i
}

// answersKeys has the form answer the keys of the bar: the letters of its
// titles before those of controls (menuBarKeys), and F10, which takes the
// keyboard to it and back.
func (v *barView) answersKeys() {
	f := v.form
	mu.Lock()
	f.bars = append(f.bars, v)
	mu.Unlock()
	ui.OnCleanup(func() {
		mu.Lock()
		f.bars = slices.DeleteFunc(f.bars, func(o *barView) bool { return o == v })
		mu.Unlock()
	})
	ui.Watch(v.c.WindowActive().Get, func(on, _ bool) {
		if !on && !v.shows() {
			v.leave(true)
		}
	})
	first := func() bool {
		mu.Lock()
		bars, system := slices.Clone(f.bars), f.menu != nil || f.strip != nil
		mu.Unlock()
		at := slices.IndexFunc(bars, func(o *barView) bool { return o.el.Available() })
		return !system && at >= 0 && bars[at] == v
	}
	ui.ShortcutWhen(0, ui.KeyF10, first, v.toggleMode)
	ui.ShortcutWhen(0, ui.KeyMenuBar, first, v.toggleMode) // Alt alone, on Windows
}

// toggleMode puts the bar in its keyboard mode, or out of it, and out of a
// menu that shows.
func (v *barView) toggleMode() {
	switch at := slices.IndexFunc(v.menus, opensMenu); {
	case v.shows():
		for _, o := range v.open {
			o.Set(false) // as it closes, the mode ends
		}
	case v.mode.Peek() >= 0:
		v.leave(true)
	case at >= 0:
		v.back = v.c.FocusedElement()
		v.goTo(at)
	}
}

// goTo gives title i the focus, in the keyboard mode.
func (v *barView) goTo(i int) {
	v.setMode(i)
	v.titles[i].Focus()
}

// leave ends the keyboard mode. The focus goes back to what had it before when
// restore is set, else it stays where it went.
func (v *barView) leave(restore bool) {
	if v.mode.Peek() < 0 {
		return
	}
	v.setMode(-1)
	if restore {
		v.giveBack()
	}
	v.back = ui.Element{}
}

// giveBack gives the focus back to what had it before the mode, and takes it
// off the title where nothing had it, or what had it is gone.
func (v *barView) giveBack() {
	if back := v.back; back.Available() {
		back.Focus()
	} else if v.el.Contains(v.c.FocusedElement()) {
		v.c.ClearFocus()
	}
}

func (v *barView) setMode(i int) {
	mu.Lock()
	v.b.mode = i
	mu.Unlock()
	v.mode.Set(i)
}

// modeKey answers a key of the keyboard mode while title i has the focus: the
// arrows along the bar (the other way round right to left), a menu's letter,
// Down, Up, Enter and Space to open it, and Escape to leave; the form answers
// F10 (answersKeys).
func (v *barView) modeKey(i int, k ui.KeyEvent) bool {
	if v.mode.Peek() != i || k.Mods != 0 {
		return false
	}
	back, ahead := ui.KeyLeft, ui.KeyRight
	if v.c.Direction() == ui.RightToLeft {
		back, ahead = ahead, back
	}
	switch k.Key {
	case back:
		v.goTo(v.next(i, -1))
	case ahead:
		v.goTo(v.next(i, 1))
	case ui.KeyDown, ui.KeyUp, ui.KeyEnter, ui.KeySpace:
		v.show(i)
	case ui.KeyEscape:
		v.leave(true)
	default:
		at := slices.IndexFunc(v.menus, func(it MenuItem) bool {
			key, ok := mnemonicKey(barKey(it))
			return ok && key == k.Key
		})
		if at < 0 {
			return false
		}
		v.show(at)
	}
	return true
}
