package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// RibbonWidget is a command bar of tabs, each holding groups of large and
// small commands, as Office's and DevExpress's ribbon; put it first in a
// form's content.
type RibbonWidget struct {
	common[RibbonWidget]
	tabs []*ribbonTab
	tab  mirror[int]
	// gen moves as a tab, a group or a command comes: the groups shown are
	// made anew.
	gen       int
	collapsed bool
	// expanded is set by a click on a tab that expanded the ribbon, so that
	// the double click it starts does not collapse it again.
	expanded bool
	// tips is the level of the key tips: tipsOff, tipsTabs or tipsCommands.
	tips int8

	// The Quick Access Toolbar and the contextual tabs (ribbon_qat.go), nil
	// until a method of theirs installs them, so that an app that calls none
	// does not link them. qatHook builds the toolbar where it goes, before
	// the tabs (below false) and after the groups (below true); cmdMenu gives
	// a command the toolbar's context menu, on its element; bands builds the
	// tabs with their categories' bands, in place of the plain loop. qatTaken are the tip slots
	// of the toolbar's digits, which the tabs do not take, and qatTips its
	// tips at the tabs' level.
	qat      *ribbonQAT
	cats     *ribbonCats
	qatHook  func(v *ribbonView, below bool)
	cmdMenu  func(w Control, e ui.Element)
	bands    func(v *ribbonView, tabs *ui.TabsParts, disabled func() bool)
	qatTaken uint64
	qatTips  func(tips []ribbonTip) []ribbonTip

	// galleryTip opens the drop-down of a command's tip when the command is
	// an enabled gallery (ribbon_gallery.go), on e, giving the focus back to
	// back as it closes, and reports whether it did: nil until AddGallery
	// installs it.
	galleryTip func(tp ribbonTip, e, back ui.Element) bool

	// The Backstage view (backstage.go), nil until SetBackstage installs it:
	// fileTab builds its File tab first in the strip, fileTip opens it for its
	// tip, on e, giving the focus back to back as it closes, and reports
	// whether tp was its tip, stage builds it over the form while it shows,
	// and fileName is the File tab's title, whose tip comes first. backstage is a Control, not its type, so that a
	// ribbon without one keeps none of its methods.
	backstage Control
	fileTab   func(v *ribbonView, tabs *ui.TabsParts)
	fileTip   func(tp ribbonTip, e, back ui.Element) bool
	stage     func(v *ribbonView)
	fileName  func() string
}

// The levels of the key tips: none, a letter on each tab, a letter on each
// command of the tab shown.
const (
	tipsOff = iota
	tipsTabs
	tipsCommands
)

// tipLetters are the key tips, by slot: A to Z, then 1 to 9.
const tipLetters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ123456789"

// ribbonTip is a key tip: its slot in tipLetters, and the command (nil on a
// tab) or the tab (nil on a command) its letter acts on; key is what else it
// is on (the File tab, a button of the Quick Access Toolbar).
type ribbonTip struct {
	slot int8
	w    Control
	tab  *ribbonTab
	key  any
}

// ribbonTab is a tab of a ribbon, and ribbonGroup a group of a tab. A tab
// is its own key in ui's tabs: a pointer to a value that is not empty.
// category is a contextual tab's (AddContextualTab), "" for a tab always
// shown.
type ribbonTab struct {
	title    string
	groups   []*ribbonGroup
	category string
}

type ribbonGroup struct {
	title string
	items []ribbonItem
}

type ribbonItem struct {
	w     Control
	large bool
}

// Ribbon creates a ribbon with no tab.
func Ribbon() *RibbonWidget {
	r := &RibbonWidget{}
	r.init(r)
	mu.Lock()
	if toolLarge == nil { // made here, not at init: apps without a ribbon carry none of it
		toolLarge = largeFace
		ribbonFlat = style.Of(style.Background(style.Transparent), style.BorderColor(style.Transparent),
			style.Hover(style.Background(style.Palette.SurfaceHover)), style.Pressed(style.Background(style.Palette.SurfacePressed)))
	}
	mu.Unlock()
	return r
}

// AddTab adds a tab titled title after the others.
func (r *RibbonWidget) AddTab(title string) *RibbonWidget {
	r.change(func() { r.addTab(title) })
	return r
}

// addTab adds a tab. Under mu.
func (r *RibbonWidget) addTab(title string) *ribbonTab {
	t := &ribbonTab{title: title}
	r.tabs = append(r.tabs, t)
	r.gen++
	return t
}

// AddGroup adds a group titled title to the last tab (to a new tab with
// no title before any).
func (r *RibbonWidget) AddGroup(title string) *RibbonWidget {
	r.change(func() { r.addGroup(title) })
	return r
}

// addGroup adds a group to the last tab. Under mu.
func (r *RibbonWidget) addGroup(title string) {
	if len(r.tabs) == 0 {
		r.addTab("")
	}
	t := r.tabs[len(r.tabs)-1]
	t.groups = append(t.groups, &ribbonGroup{title: title})
	r.gen++
}

// AddLarge adds buttons to the last group (a new one with no title before
// any), each drawn large: its icon above its text.
func (r *RibbonWidget) AddLarge(buttons ...*ToolButtonWidget) *RibbonWidget {
	r.change(func() {
		for _, b := range buttons {
			if b != nil {
				r.add(b, true)
			}
		}
	})
	return r
}

// AddSmall adds controls to the last group, stacked three to a column: tool
// buttons, drop-down buttons, combo boxes, check boxes.
func (r *RibbonWidget) AddSmall(controls ...Control) *RibbonWidget {
	r.change(func() {
		for _, c := range controls {
			if c != nil {
				r.add(c, false)
			}
		}
	})
	return r
}

// add adds w to the last group, unless the ribbon holds it already, as
// Fields.Row refuses a control the form holds. Under mu.
func (r *RibbonWidget) add(w Control, large bool) {
	for _, t := range r.tabs {
		for _, g := range t.groups {
			for _, it := range g.items {
				if it.w == w {
					return
				}
			}
		}
	}
	t := len(r.tabs) - 1
	if t < 0 || len(r.tabs[t].groups) == 0 {
		r.addGroup("")
		t = len(r.tabs) - 1
	}
	g := r.tabs[t].groups[len(r.tabs[t].groups)-1]
	g.items = append(g.items, ribbonItem{w, large})
	if b, ok := w.(*ToolButtonWidget); ok && large {
		b.large = true
		b.changed()
	}
	r.gen++
	adopt(&r.core, w)
}

// Tab returns the index of the tab shown; SetTab shows tab i.
func (r *RibbonWidget) Tab() int { mu.Lock(); defer mu.Unlock(); return r.tab.value }

func (r *RibbonWidget) SetTab(i int) *RibbonWidget {
	r.change(func() {
		if r.cats == nil || !r.cats.hides(r.tabs, i) { // a hidden contextual tab is not shown
			r.tab.set(i)
		}
	})
	return r
}

// SetCollapsed shows the tabs alone, or the tabs and their groups; a double
// click on a tab and Ctrl+F1 toggle it. Collapsed reports it.
func (r *RibbonWidget) SetCollapsed(on bool) *RibbonWidget {
	r.change(func() { r.collapsed = on })
	return r
}

func (r *RibbonWidget) Collapsed() bool { mu.Lock(); defer mu.Unlock(); return r.collapsed }

// clamped is the index of the tab shown, in range. Under mu.
func (r *RibbonWidget) clamped() int { return max(0, min(r.tab.value, len(r.tabs)-1)) }

// shownTab is the tab shown, nil for none. Under mu.
func (r *RibbonWidget) shownTab() *ribbonTab {
	if i := r.tab.value; i >= 0 && i < len(r.tabs) {
		return r.tabs[i]
	}
	return nil
}

// ribbonView is a ribbon in a window: the elements of its tabs and commands,
// the tips that show over them, and what had the focus before they showed.
// On the window's thread.
type ribbonView struct {
	r    *RibbonWidget
	c    *ui.Context
	win  *window
	col  ui.Element
	tabs map[*ribbonTab]ui.Element
	cmds map[Control]ui.Element
	// others are the elements of the tips of the File tab and of the Quick
	// Access Toolbar, by their ribbonTip's key.
	others map[any]ui.Element
	shown  []ribbonTip
	// back had the focus as the tips showed, to have it back as they end;
	// held, the letter that ended them, is let go first: its text comes after
	// it, and must not reach a text box getting the focus back.
	back ui.Element
	held ui.Key
	// tipFace is the badges' letters, laid out at the size of size.
	tipFace [len(tipLetters)]*ui.TextLayout
	size    float32
}

func (r *RibbonWidget) build(c *ui.Context) ui.Element {
	win := windowOf(c)
	v := &ribbonView{r: r, c: c, win: win, tabs: map[*ribbonTab]ui.Element{}, cmds: map[Control]ui.Element{}, others: map[any]ui.Element{}}
	page := r.tab.signal(&r.core, "tab")
	col := ui.Column().Style(style.Align(style.Stretch))
	v.col = col
	// What a method of the toolbar, the categories or the Backstage installs
	// after the ribbon showed makes it anew.
	type hooks struct{ qat, bands, file bool }
	col.Children(func() {
		ui.DynamicOn(read(&r.core, func() hooks { return hooks{r.qatHook != nil, r.bands != nil, r.fileTab != nil} }), func(hooks) { v.parts(page) })
	})
	return r.finish(c, v, col)
}

// parts builds the ribbon's parts: the toolbar above, the tabs, the groups of
// the tab shown, the toolbar below, and the Backstage while it shows.
func (v *ribbonView) parts(page *ui.Signal[int]) {
	r := v.r
	type shown struct {
		tab *ribbonTab
		gen int
	}
	mu.Lock()
	hook := r.qatHook
	mu.Unlock()
	if hook != nil {
		hook(v, false)
	}
	v.strip(page)
	ui.DynamicOn(read(&r.core, func() shown {
		if r.collapsed {
			return shown{}
		}
		return shown{r.shownTab(), r.gen}
	}), func(s shown) {
		if s.tab != nil {
			v.groups(s.tab)
		}
	})
	if hook != nil {
		hook(v, true)
	}
	mu.Lock()
	stage := r.stage
	mu.Unlock()
	if stage != nil && !v.win.measuring {
		stage(v)
	}
}

// finish gives the ribbon's column, as a window has it, its keys: Ctrl+F1,
// and the key tips.
func (r *RibbonWidget) finish(c *ui.Context, v *ribbonView, col ui.Element) ui.Element {
	win := v.win
	if win.measuring {
		return col
	}
	// A tab out of range shows the nearest one.
	ui.Watch(read(&r.core, func() bool { return len(r.tabs) > 0 && r.tab.value != r.clamped() }), func(off, _ bool) {
		if off {
			r.change(func() { r.tab.set(r.clamped()) })
		}
	})
	ui.ShortcutWhen(ui.Ctrl, ui.KeyF1, col.Showing, func() { r.change(func() { r.collapsed = !r.collapsed }) })
	v.keyTips()
	return col
}

// strip builds the tabs, as a TabControl's: ui's look, or the skin's
// TabHeader look over each tab. A click on a tab expands a collapsed ribbon,
// and a double click collapses it.
func (v *ribbonView) strip(page *ui.Signal[int]) {
	r, c := v.r, v.c
	tabs := ui.TabsBase(page)
	var none func()
	tabs.List.OnChange(edited(&r.core, &r.tab, page, &none))
	tabs.List.Style(style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(1)) }))
	disabled := read(&r.core, func() bool { return r.disabled })
	tabs.List.Children(func() {
		mu.Lock()
		file := r.fileTab
		mu.Unlock()
		if file != nil {
			file(v, tabs)
		}
		mu.Lock()
		bands := r.bands
		mu.Unlock()
		if bands != nil {
			bands(v, tabs, disabled)
			return
		}
		ui.For(read(&r.core, func() []*ribbonTab { return slices.Clone(r.tabs) }), func(t *ribbonTab) *ribbonTab { return t }, func(tb *ribbonTab) {
			v.lookTab(tabs, tb, disabled)
		})
	})
	r.takesFocusAt(tabs.List, func() ui.Element { // Focus (an access key) goes to the tab shown
		mu.Lock()
		tb := r.shownTab()
		mu.Unlock()
		return v.tabs[tb]
	})
}

// lookTab builds tab tb in the look of the moment: a skin's look of tabs, or
// the document tab, the shown one joining the groups row, Background as it.
func (v *ribbonView) lookTab(tabs *ui.TabsParts, tb *ribbonTab, disabled func() bool) {
	follow := v.win.skin
	ui.DynamicOn(func() bool { follow.Get(); return lookOf(skinhook.KindTabHeader) != nil }, func(look bool) {
		v.stripTab(tabs, tb, look, disabled)
	})
}

// stripTab builds tab tb, with its access key.
func (v *ribbonView) stripTab(tabs *ui.TabsParts, tb *ribbonTab, look bool, disabled func() bool) {
	r, c := v.r, v.c
	tab := tabs.Tab()
	title := read(&r.core, func() string { return tb.title })
	tab.Label(title)
	on := read(&r.core, func() bool { return r.shownTab() == tb })
	if look {
		headerTab(c, tab, on, disabled)
	} else {
		documentTab(c, tab, on)
	}
	tab.Children(func() { ui.Text(title).Style(style.SingleLine(true)) })
	v.tabs[tb] = tab
	for _, tp := range v.shown {
		if tp.tab == tb {
			v.badge(tp)
		}
	}
	ui.OnCleanup(func() {
		if v.tabs[tb] == tab {
			delete(v.tabs, tb)
		}
	})
	armed := false // the press of a click, released on the tab
	tab.OnPointer(func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			armed = ev.Clicks == 1
			if ev.Clicks == 2 {
				v.tabDoubleClicked()
			}
		case ui.PointerRelease:
			b := tab.Bounds()
			if armed && ev.X >= 0 && ev.Y >= 0 && ev.X < b.W && ev.Y < b.H {
				v.tabClicked()
			}
			armed = false
		case ui.PointerCancel:
			armed = false
		}
	})
	// Alt and a tab's tip show its commands' tips: one of the form's access
	// keys, aimed at the ribbon, as the fork's.
	registerMnemonic(read(&r.core, func() rune { return tipRune(r.tabSlot(tb)) }), v.col, false, func() {
		v.enter()
		v.showTab(tb)
	})
}

// tipRune is the access key of slot s, lower case, as foldKey gives; 0 for
// none.
func tipRune(s int) rune {
	if s < 0 {
		return 0
	}
	return rune(tipLetters[s]) | 0x20
}

// tabClicked is a click on a tab, which expands a collapsed ribbon.
func (v *ribbonView) tabClicked() {
	r := v.r
	r.change(func() {
		r.expanded = r.collapsed
		r.collapsed = false
	})
}

// tabDoubleClicked is a double click on a tab, which collapses the ribbon,
// unless its first click expanded it.
func (v *ribbonView) tabDoubleClicked() {
	r := v.r
	r.change(func() { r.collapsed = r.collapsed || !r.expanded })
}

// groups builds the groups of tab tb in a row filled with the skin's Chrome
// (Background without a skin, as the shown tab above it), a line under it,
// which clips what the window has no room for.
func (v *ribbonView) groups(tb *ribbonTab) {
	c := v.c
	mu.Lock()
	groups := slices.Clone(tb.groups)
	mu.Unlock()
	ui.Row().Style(style.Overflow(style.Clip), style.BorderWidth(0, 0, 1, 0), style.Dynamic(func() style.Attr {
		v.win.skin.Get()
		t := c.Theme()
		fill := t.Background
		if tk, _ := skinOf(c); tk != nil {
			fill = tk.Chrome
		}
		return style.Of(style.Background(fill), style.BorderColor(t.Border))
	})).Children(func() {
		for i, g := range groups {
			v.group(g, i == len(groups)-1)
		}
	})
}

// group builds g: its items in a row three small rows high, its title under
// them, and a line after it but the last.
func (v *ribbonView) group(g *ribbonGroup, last bool) {
	c := v.c
	t := c.Theme()
	mu.Lock()
	title, items := g.title, slices.Clone(g.items)
	mu.Unlock()
	row := func() float32 {
		if tk, scale := skinOf(c); tk != nil && tk.ControlHeight > 0 {
			return tk.ControlHeight * scale
		}
		return c.Theme().Rem(2.5)
	}
	gap := func() float32 { return c.Theme().Space(0.5) }
	high := func() float32 { return 3*row() + 2*gap() }
	col := ui.Column().Style(style.NoShrink(true), style.Align(style.Center), style.Dynamic(func() style.Attr {
		t := c.Theme()
		a := style.Of(style.Padding(t.Space(1), t.Space(1.5)), style.Gap(gap()))
		if !last {
			a = style.Of(a, style.BorderWidth(0, 1, 0, 0), style.BorderColor(t.Border))
		}
		return a
	}))
	if title != "" {
		col.Label(title)
	}
	_ = t
	col.Children(func() {
		ui.Row().Style(style.Align(style.Start), style.Dynamic(func() style.Attr {
			return style.Of(style.Height(high()), style.Gap(c.Theme().Space(1)))
		})).Children(func() {
			for i := 0; i < len(items); {
				if items[i].large {
					w := items[i].w
					renderCell(w, horizontal, nil, func(e ui.Element) {
						e.Style(style.Dynamic(func() style.Attr { return style.Height(high()) }))
						v.command(w, e)
					})
					i++
					continue
				}
				j := i + 1
				for j < len(items) && j-i < 3 && !items[j].large {
					j++
				}
				smalls := items[i:j]
				ui.Column().Style(style.Dynamic(func() style.Attr { return style.Gap(gap()) })).Children(func() {
					for _, it := range smalls {
						w := it.w
						renderCell(w, vertical, nil, func(e ui.Element) {
							e.Style(style.Dynamic(func() style.Attr { return style.MinHeight(row()) }))
							v.command(w, e)
						})
					}
				})
				i = j
			}
		})
		if title != "" {
			ui.Text(title).Style(style.SingleLine(true), style.Dynamic(func() style.Attr {
				t := c.Theme()
				return style.Of(style.TextColor(t.TextMuted), style.FontSize(t.Rem(0.85)))
			}))
		}
	})
}

// command is w's element e as the ribbon has it: flat at rest, a tool
// button, and known to the key tips.
func (v *ribbonView) command(w Control, e ui.Element) {
	if b, ok := w.(*ToolButtonWidget); ok {
		mu.Lock()
		plain := b.look == plainLook
		mu.Unlock()
		if plain {
			e.Style(ribbonFlat)
		}
	}
	v.cmds[w] = e
	for _, tp := range v.shown {
		if tp.w == w {
			v.badge(tp)
		}
	}
	ui.OnCleanup(func() {
		if v.cmds[w] == e {
			delete(v.cmds, w)
		}
	})
	mu.Lock()
	menu := v.r.cmdMenu
	mu.Unlock()
	if menu != nil {
		menu(w, e)
	}
}

// ribbonFlat gives a plain tool button of the ribbon no face until hovered,
// pressed or checked, as a tool strip's: outside ui.Toolbar a button has one.
// Ribbon makes it, under mu, before any ribbon builds.
var ribbonFlat style.Attr

// largeFace shows b's icon, 32 DIPs at the text scale, above its text,
// centred, the text in two lines at most no wider than twice the icon.
func largeFace(c *ui.Context, e ui.Element, b *ToolButtonWidget, f face) {
	side := func() float32 {
		scale := c.Preferences().TextScale
		if scale <= 0 {
			scale = 1
		}
		return 32 * scale
	}
	ui.Column().Style(style.Align(style.Center), style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(1)) })).Children(func() {
		if f.svg != nil {
			ui.Icon(f.svg).Style(style.FontSize(side)) // an icon is as high as its font size
		} else {
			mu.Lock()
			draw := bitmapIcon
			mu.Unlock()
			draw(f.png, side)
		}
		if f.label != "" {
			ui.Text(f.label).Style(style.TextAlign(style.Center), style.MaxLines(2), style.MaxWidth(func() float32 { return 2 * side() }))
		}
	})
}

func (r *RibbonWidget) children() []Control {
	var cs []Control
	for _, t := range r.tabs {
		for _, g := range t.groups {
			for _, it := range g.items {
				cs = append(cs, it.w)
			}
		}
	}
	if r.backstage != nil { // its pages' controls, which ValidateChildren and rules reach
		cs = append(cs, r.backstage)
	}
	return cs
}
