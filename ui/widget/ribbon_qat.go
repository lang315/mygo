package widget

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// ribbonQAT is a ribbon's Quick Access Toolbar.
type ribbonQAT struct {
	buttons []*ToolButtonWidget // shown, in order
	// known are the buttons AddQuickAccess gave, which SetQuickAccess finds
	// by name besides the ribbon's commands.
	known    []*ToolButtonWidget
	below    bool
	onChange func()
}

// qatKey is the key of a toolbar button's tip in ribbonView.others.
type qatKey struct{ b *ToolButtonWidget }

// AddQuickAccess adds buttons to the Quick Access Toolbar, after those it
// holds: small icons in a row above the tabs, in the title bar's start area
// when the form has a HeaderBar, or below the ribbon (SetQuickAccessBelow).
// A button may be one of the ribbon's commands or not. Calling it, with no
// buttons too, lets the user change the toolbar from the commands' context
// menus. nil, and a button the toolbar holds, are skipped.
func (r *RibbonWidget) AddQuickAccess(buttons ...*ToolButtonWidget) *RibbonWidget {
	r.change(func() {
		q := r.qatOn()
		for _, b := range buttons {
			if b == nil || slices.Contains(q.buttons, b) {
				continue
			}
			q.buttons = append(slices.Clip(q.buttons), b)
			if !slices.Contains(q.known, b) {
				q.known = append(q.known, b)
			}
		}
		r.retake()
	})
	return r
}

// SetQuickAccessBelow shows the Quick Access Toolbar below the ribbon, or
// above its tabs again; the user does it from a toolbar button's context
// menu.
func (r *RibbonWidget) SetQuickAccessBelow(on bool) *RibbonWidget {
	r.change(func() { r.qatOn().below = on })
	return r
}

// QuickAccess returns the names of the Quick Access Toolbar's buttons, in
// order: each one's text, or its tooltip with none. SetQuickAccess sets the
// toolbar from such names, so an app saves and restores what the user
// chose. A name the ribbon has no button for is skipped. Neither runs
// OnQuickAccessChange.
func (r *RibbonWidget) QuickAccess() []string {
	mu.Lock()
	defer mu.Unlock()
	if r.qat == nil {
		return nil
	}
	names := make([]string, len(r.qat.buttons))
	for i, b := range r.qat.buttons {
		names[i] = tipName(b)
	}
	return names
}

func (r *RibbonWidget) SetQuickAccess(names ...string) *RibbonWidget {
	r.change(func() {
		q := r.qatOn()
		var bs []*ToolButtonWidget
		for _, name := range names {
			if b := r.command(name); b != nil && !slices.Contains(bs, b) {
				bs = append(bs, b)
			}
		}
		q.buttons = bs
		r.retake()
	})
	return r
}

// OnQuickAccessChange runs fn on the event goroutine after the user adds a
// button to the Quick Access Toolbar or removes one, from their context
// menus; not after the setters, nor when the toolbar moves below the ribbon.
func (r *RibbonWidget) OnQuickAccessChange(fn func()) *RibbonWidget {
	r.change(func() { r.qatOn().onChange = fn })
	return r
}

// qatOn installs the toolbar. Under mu.
func (r *RibbonWidget) qatOn() *ribbonQAT {
	if r.qat == nil {
		r.qat, r.qatHook, r.cmdMenu, r.qatTips = &ribbonQAT{}, r.buildQAT, r.commandMenu, r.qatDigits
	}
	return r.qat
}

// retake keeps the tip slots of the toolbar's digits, 1 to 9, from the
// tabs. Under mu.
func (r *RibbonWidget) retake() {
	r.qatTaken = 0
	for i := range min(len(r.qat.buttons), 9) {
		r.qatTaken |= 1 << (26 + i)
	}
}

// qatDigits adds the tips of the toolbar's first nine buttons that show,
// their digits, to the tabs'. Under mu (qatTips).
func (r *RibbonWidget) qatDigits(tips []ribbonTip) []ribbonTip {
	for i, b := range r.qat.buttons[:min(len(r.qat.buttons), 9)] {
		if !b.isHidden() {
			tips = append(tips, ribbonTip{slot: int8(26 + i), w: b, key: qatKey{b}})
		}
	}
	return tips
}

// command returns the tool button named name: a command of the ribbon, else
// one AddQuickAccess gave; nil for none. Under mu.
func (r *RibbonWidget) command(name string) *ToolButtonWidget {
	for _, t := range r.tabs {
		for _, g := range t.groups {
			for _, it := range g.items {
				if b, ok := it.w.(*ToolButtonWidget); ok && tipName(b) == name {
					return b
				}
			}
		}
	}
	for _, b := range r.qat.known {
		if tipName(b) == name {
			return b
		}
	}
	return nil
}

// qatChanged posts OnQuickAccessChange, for a change of the user's. Under mu.
func (r *RibbonWidget) qatChanged() {
	if fn := r.qat.onChange; fn != nil {
		Post(fn)
	}
}

// qatHost holds, in the start items of a form's header bar, the toolbar of
// the ribbon that claims it, hidden while none does: the first of the form's
// ribbons to show with its toolbar above its tabs, then the next of those
// still showing once it gives the header bar up.
type qatHost struct {
	common[qatHost]
	v     *ribbonView   // the view whose toolbar shows, wants[0]
	wants []*ribbonView // the views claiming it, in the order they did
}

func (h *qatHost) build(c *ui.Context) ui.Element {
	return ui.Row().Children(func() {
		ui.DynamicOn(read(&h.core, func() *ribbonView { return h.v }), func(v *ribbonView) {
			if v != nil {
				v.qatBar()
			}
		})
	})
}

// buildQAT builds the toolbar where it goes: before the tabs (below false),
// above them, unless the form's header bar of the moment shows it; after the
// groups (below true), below them (qatHook).
func (r *RibbonWidget) buildQAT(v *ribbonView, below bool) {
	if below {
		ui.Show(read(&r.core, func() bool { return r.qat.below }), v.qatBar)
		return
	}
	mu.Lock()
	f := v.win.form
	mu.Unlock()
	if f == nil || v.win.measuring {
		ui.Show(read(&r.core, func() bool { return !r.qat.below }), v.qatBar)
		return
	}
	ui.DynamicOn(read(&f.core, func() *HeaderBarWidget { return f.header }), func(h *HeaderBarWidget) {
		var host *qatHost
		if h != nil {
			locked(func() { host = hostIn(h) })
			// Only while it shows: a page not shown keeps the ribbon, hidden.
			above := read(&r.core, func() bool { return !r.qat.below })
			shown := read(&h.core, func() bool { return !h.hidden })
			ui.Watch(func() bool { return above() && shown() && v.win.shows(v.col) }, func(want, _ bool) { claim(host, v, want) })
			ui.OnCleanup(func() { claim(host, v, false) })
		}
		ui.Show(read(&r.core, func() bool { return !r.qat.below && (host == nil || host.v != v) }), v.qatBar)
	})
}

// hostIn returns the host of the toolbar in header bar h, which it makes
// there as a ribbon with one first shows with h. Under mu.
func hostIn(h *HeaderBarWidget) *qatHost {
	for _, w := range h.start {
		if q, ok := w.(*qatHost); ok {
			return q
		}
	}
	q := &qatHost{}
	q.init(q)
	q.hiddenBy = func() bool { return q.v == nil }
	h.start = h.add(h.start, []Control{q})
	h.changed()
	return q
}

// claim has host h show the toolbar of view v while want is set and no
// ribbon claimed it before, and gives it up otherwise: to the next view
// claiming it.
func claim(h *qatHost, v *ribbonView, want bool) {
	locked(func() {
		i := slices.Index(h.wants, v)
		switch {
		case want && i < 0:
			h.wants = append(h.wants, v)
		case !want && i >= 0:
			h.wants = slices.Delete(h.wants, i, i+1)
		default:
			return
		}
		was := h.v
		h.v = nil
		if len(h.wants) > 0 {
			h.v = h.wants[0]
		}
		if h.v == was {
			return
		}
		h.changed()
		for _, o := range []*ribbonView{was, h.v} {
			if o != nil {
				o.r.changed()
			}
		}
	})
}

// qatBar builds the toolbar's buttons in a row, small icons.
func (v *ribbonView) qatBar() {
	r, c := v.r, v.c
	ui.Row().Style(style.Align(style.Center), style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(0.5)) })).Children(func() {
		ui.For(read(&r.core, func() []*ToolButtonWidget { return slices.Clone(r.qat.buttons) }), func(b *ToolButtonWidget) *ToolButtonWidget { return b }, v.qatButton)
	})
}

// qatButton builds b in the toolbar: its icon alone, at the size of a tool
// strip's, named by its text, or its tooltip with none, with the toolbar
// button's context menu. It is b's face, made anew as b becomes a toggle or
// a button again: a click does what a click on b does, and it has b's
// tooltip, SuperTip and style, and a toggle's checked state (qatMirror).
func (v *ribbonView) qatButton(b *ToolButtonWidget) {
	ui.DynamicOn(read(&b.core, func() bool { return b.toggle }), func(toggle bool) { v.qatFace(b, toggle) })
}

func (v *ribbonView) qatFace(b *ToolButtonWidget, toggle bool) {
	r, c := v.r, v.c
	type look struct {
		svg  *ui.SVG
		png  *ui.Bitmap
		name string
		on   bool
	}
	st := read(&b.core, func() look { return look{b.icon, b.png, tipName(b), b.on.value} })
	var e ui.Element
	if toggle {
		on := ui.NewSignal(st().on)
		ui.Watch(func() bool { return st().on }, func(now, _ bool) { on.Set(now) })
		e = ui.ToggleFace(on, "").OnChange(func() { pressTool(b) })
	} else {
		e = ui.Button("").OnClick(func() { pressTool(b) })
	}
	e.Label(func() string { return st().name })
	e.Hidden(read(&b.core, b.isHidden))
	e.Disabled(read(&b.core, func() bool { return b.disabled }))
	e.Style(ribbonFlat, toolFlat)
	e.Style(style.Dynamic(func() style.Attr { return pressedLook(c, toggle && st().on) }))
	qatMirror(c, &b.core, e)
	side := func() float32 {
		if tk, scale := skinOf(c); tk != nil && tk.ToolbarIcon > 0 {
			return tk.ToolbarIcon * scale
		}
		return c.Theme().FontSize
	}
	e.Children(func() {
		ui.DynamicOn(func() face { s := st(); return face{at: -1, svg: s.svg, png: s.png} }, func(f face) {
			if f.svg == nil && f.png == nil {
				ui.Text(st().name)
				return
			}
			b.drawFace(c, f, true, side)
		})
	})
	e.ContextMenu(func(m *ui.Menu) { r.qatMenu(m, b) })
	key := qatKey{b}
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
}

// qatMirror gives e, b's face in the toolbar, what bind gives b's own
// element of its look: its tooltip, its SuperTip once it has one, and its
// style over the toolbar's.
func qatMirror(c *ui.Context, b *core, e ui.Element) {
	p := b.follow(c)
	tip, tipped := read(b, b.tip), false
	ui.Watch(tip, func(s, _ string) {
		if tipped = tipped || s != ""; tipped {
			e.Tooltip(s)
		}
	})
	scope, superTip := reactive.CurrentOwner(), false
	ui.Watch(read(b, func() bool { return b.buildTip != nil }), func(on, _ bool) {
		mu.Lock()
		build := b.buildTip
		mu.Unlock()
		if on && !superTip && build != nil {
			superTip = true
			scope.Run(func() { build(ui.Current(), b, e) })
		}
	})
	e.Style(style.Dynamic(func() style.Attr {
		p.ver.Get()
		p.win.skin.Get()
		t, hc := c.Theme(), c.Preferences().HighContrast
		own := ownEdges{e.BorderWidths(), e.Radii()}
		mu.Lock()
		defer mu.Unlock()
		return b.styleAttrs(t, hc, own, false)
	}))
}

// pressTool does what a click on b does: a toggle checks or unchecks and runs
// OnChange, another button runs OnClick.
func pressTool(b *ToolButtonWidget) {
	var fn func()
	locked(func() {
		if b.toggle {
			b.on.set(!b.on.value)
			b.changed()
			fn = b.onChange
		} else {
			fn = b.onClick
		}
	})
	if fn != nil {
		Post(fn)
	}
}

// commandMenu gives w, a command of the ribbon, the menu that adds it to the
// toolbar on its element e: a tool button's, not another control's. A
// command with a context menu of its own keeps that one (cmdMenu).
func (r *RibbonWidget) commandMenu(w Control, e ui.Element) {
	b, ok := w.(*ToolButtonWidget)
	if !ok {
		return
	}
	mu.Lock()
	own := len(b.menu) > 0
	mu.Unlock()
	if !own {
		e.ContextMenu(func(m *ui.Menu) { r.addMenu(m, b) })
	}
}

// addMenu is a command's menu: "Add to Quick Access Toolbar", disabled
// while the toolbar holds it.
func (r *RibbonWidget) addMenu(m *ui.Menu, b *ToolButtonWidget) {
	mu.Lock()
	in := slices.Contains(r.qat.buttons, b)
	mu.Unlock()
	m.Item(l10n.AddToQuickAccess()).Disabled(in).OnClick(func() {
		r.change(func() {
			if q := r.qat; !slices.Contains(q.buttons, b) {
				q.buttons = append(slices.Clip(q.buttons), b)
				r.retake()
				r.qatChanged()
			}
		})
	})
}

// qatMenu is a toolbar button's menu: "Remove from Quick Access Toolbar",
// and "Show below the ribbon", checked while it is.
func (r *RibbonWidget) qatMenu(m *ui.Menu, b *ToolButtonWidget) {
	mu.Lock()
	below := r.qat.below
	mu.Unlock()
	m.Item(l10n.RemoveFromQuickAccess()).OnClick(func() {
		r.change(func() {
			q := r.qat
			if i := slices.Index(q.buttons, b); i >= 0 {
				q.buttons = slices.Delete(slices.Clone(q.buttons), i, i+1)
				r.retake()
				r.qatChanged()
			}
		})
	})
	m.Item(l10n.ShowBelowRibbon()).Checked(below).OnClick(func() {
		r.change(func() { r.qat.below = !r.qat.below })
	})
}

// ribbonCats are a ribbon's categories of contextual tabs, in the order
// of their first tab, and whether each shows.
type ribbonCats struct {
	names []string
	shown map[string]bool
}

// hides reports whether tab i of tabs is a contextual tab whose category is
// hidden. Under mu.
func (k *ribbonCats) hides(tabs []*ribbonTab, i int) bool {
	return i >= 0 && i < len(tabs) && tabs[i].category != "" && !k.shown[tabs[i].category]
}

// AddContextualTab adds a tab titled title to category, after the other
// tabs; the AddGroup calls that follow fill it, as they fill AddTab's. A
// category's tabs show only while SetCategoryVisible(category, true), under
// a band of the category's name, in the skin's series of colors (its Chart,
// as charts draw), by the order in which the categories came.
func (r *RibbonWidget) AddContextualTab(category, title string) *RibbonWidget {
	r.change(func() {
		k := r.catsOn()
		r.addTab(title).category = category
		if category != "" && !slices.Contains(k.names, category) {
			k.names = append(k.names, category)
		}
	})
	return r
}

// SetCategoryVisible shows or hides the tabs of category, as the app's
// selection calls for them (a picture's Format tab). Hiding the category of
// the tab shown shows the first tab.
func (r *RibbonWidget) SetCategoryVisible(category string, visible bool) *RibbonWidget {
	r.change(func() {
		k := r.catsOn()
		k.shown[category] = visible
		if i := r.tab.value; !visible && category != "" && i >= 0 && i < len(r.tabs) && r.tabs[i].category == category {
			r.tab.set(0)
		}
	})
	return r
}

// catsOn installs the categories. Under mu.
func (r *RibbonWidget) catsOn() *ribbonCats {
	if r.cats == nil {
		r.cats, r.bands = &ribbonCats{shown: map[string]bool{}}, r.bandTabs
	}
	return r.cats
}

// bandShape is what the strip's tabs are made from with categories: the
// tabs, and the categories shown.
type bandShape struct {
	gen   int
	shown string
}

// bandTabs builds the strip's tabs: a category's in a column under its band,
// or hidden, out of the layout and the arrows' way, while the category is;
// the others as the strip does (bands).
func (r *RibbonWidget) bandTabs(v *ribbonView, tabs *ui.TabsParts, disabled func() bool) {
	c := v.c
	// The other tabs on the line of the band's, while one shows.
	banded := read(&r.core, func() bool {
		for i, tb := range r.tabs {
			if tb.category != "" && !r.cats.hides(r.tabs, i) {
				return true
			}
		}
		return false
	})
	tabs.List.Style(style.Dynamic(func() style.Attr {
		if banded() {
			return style.Align(style.End)
		}
		return style.Attr{}
	}))
	ui.DynamicOn(read(&r.core, func() bandShape {
		var shown []string
		for _, n := range r.cats.names {
			if r.cats.shown[n] {
				shown = append(shown, n)
			}
		}
		return bandShape{r.gen, strings.Join(shown, "\x00")}
	}), func(bandShape) {
		mu.Lock()
		all := slices.Clone(r.tabs)
		names := slices.Clone(r.cats.names)
		hidden := make([]bool, len(all))
		for i := range all {
			hidden[i] = r.cats.hides(r.tabs, i)
		}
		mu.Unlock()
		for i := 0; i < len(all); {
			cat := all[i].category
			if cat == "" {
				v.lookTab(tabs, all[i], disabled)
				i++
				continue
			}
			j := i + 1
			for j < len(all) && all[j].category == cat {
				j++
			}
			if hidden[i] {
				for ; i < j; i++ {
					tabs.Tab().Hidden(true).Disabled(true) // its index
				}
				continue
			}
			run, at := all[i:j], slices.Index(names, cat)
			ui.Column().Style(style.NoShrink(true)).Children(func() {
				ui.Text(cat).Style(style.SingleLine(true), style.Dynamic(func() style.Attr {
					v.win.skin.Get()
					t := c.Theme()
					colors := plainBandColors()
					if tk := skinhook.Get(t.Dark); tk != nil {
						colors = tk.Chart[:]
					}
					fill := colors[at%len(colors)]
					ink := t.Text
					if contrastOf(t.Background, fill) > contrastOf(ink, fill) {
						ink = t.Background
					}
					return style.Of(style.FontSize(t.Rem(0.8)), style.TextColor(ink), style.Background(fill), style.Padding(t.Space(0.5), t.Space(2)))
				}))
				ui.Row().Style(style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(1)) })).Children(func() {
					for _, tb := range run {
						v.lookTab(tabs, tb, disabled)
					}
				})
			})
			i = j
		}
	})
}

// plainBandColors are the bands' colors without a skin: a chart's series', as
// Chart draws them.
func plainBandColors() []style.Color {
	return []style.Color{
		style.Hex("#2563eb"), style.Hex("#16a34a"), style.Hex("#ea580c"), style.Hex("#9333ea"),
		style.Hex("#0891b2"), style.Hex("#db2777"), style.Hex("#ca8a04"), style.Hex("#4b5563"),
	}
}

// pageMoved tells what follows shows that a kept page hid or showed. On the
// window's thread.
func (w *window) pageMoved() {
	if w.pages != nil {
		w.pages.Set(w.pages.Peek() + 1)
	}
}

// shows reports whether e shows, following the kept pages around it as they
// hide and show, disabled or not. On the window's thread.
func (w *window) shows(e ui.Element) bool {
	if w.pages == nil {
		w.pages = ui.NewSignal(0)
	}
	w.pages.Get()
	return e.Showing()
}
