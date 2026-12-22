package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// TabControlWidget shows one of its pages, chosen by tabs.
type TabControlWidget struct {
	common[TabControlWidget]
	labels   []string
	pages    []Control
	keys     []*pageKey // one for each page: the key of its tab, so that a widget on two pages has two tabs
	page     mirror[int]
	onSwitch func()
	strip    Style // StripStyle's, merged

	// closable is what SetClosable adds, nil without it, and onClosing
	// OnPageClosing's.
	closable  *closableTabs
	onClosing func(page Control) bool
	// plus is what SetNewPageButton adds, nil without it, and newPage its
	// function.
	plus    *plusTabs
	newPage func()
}

// pageKey tells the tab of a page apart from the others'. It is not empty:
// pointers to empty values may be equal.
type pageKey struct{ _ byte }

func TabControl() *TabControlWidget {
	n := &TabControlWidget{}
	n.init(n)
	n.setFills(true)
	return n
}

// AddPage adds a page showing w under a tab labeled label.
func (n *TabControlWidget) AddPage(label string, w Control) *TabControlWidget {
	n.change(func() {
		n.labels, n.pages, n.keys = append(n.labels, label), append(n.pages, w), append(n.keys, new(pageKey))
		adopt(&n.core, w)
	})
	return n
}

// SetPageLabel changes the label of the tab of page i; an index out of
// range is ignored.
func (n *TabControlWidget) SetPageLabel(i int, label string) *TabControlWidget {
	n.change(func() {
		if i >= 0 && i < len(n.labels) {
			n.labels[i] = label
		}
	})
	return n
}

// InsertPage puts a page showing w under a tab labeled label at index i,
// before the page now there; an index out of range is the nearest one. The
// page shown stays the page shown, whatever its index becomes. Like SetPage,
// it does not run OnSwitch.
func (n *TabControlWidget) InsertPage(i int, label string, w Control) *TabControlWidget {
	n.change(func() {
		i = max(0, min(i, len(n.pages)))
		cur := n.shownIndex()
		n.labels, n.pages, n.keys = slices.Insert(n.labels, i, label), slices.Insert(n.pages, i, w), slices.Insert(n.keys, i, new(pageKey))
		adopt(&n.core, w)
		if len(n.pages) > 1 && i <= cur {
			n.page.set(cur + 1)
		}
	})
	return n
}

// RemovePage takes the page at index i out, with its tab; an index out of
// range is ignored. If the page shown goes, the one before it is shown, or
// the first if it was the first; otherwise the page shown stays the page
// shown, whatever its index becomes. Like SetPage, it does not run OnSwitch.
func (n *TabControlWidget) RemovePage(i int) *TabControlWidget {
	n.change(func() { n.removePage(i) })
	return n
}

// removePage is RemovePage's, under mu.
func (n *TabControlWidget) removePage(i int) {
	if i < 0 || i >= len(n.pages) {
		return
	}
	cur := n.shownIndex()
	w := n.pages[i]
	n.labels, n.pages, n.keys = slices.Delete(n.labels, i, i+1), slices.Delete(n.pages, i, i+1), slices.Delete(n.keys, i, i+1)
	switch {
	case i < cur:
		n.page.set(cur - 1)
	case i == cur:
		n.page.set(max(cur-1, 0))
	}
	orphan(&n.core, w)
}

// shownIndex is the index of the page shown, as build clamps it. Under mu.
func (n *TabControlWidget) shownIndex() int {
	return max(0, min(n.page.value, len(n.pages)-1))
}

// Page returns the index of the page shown.
func (n *TabControlWidget) Page() int { mu.Lock(); defer mu.Unlock(); return n.page.value }

func (n *TabControlWidget) SetPage(i int) *TabControlWidget {
	n.change(func() { n.page.set(i) })
	return n
}

// StripStyle styles the strip of tabs, as Apply styles a control: its
// background across the control, past the last tab, its border, padding
// and the rest. A later style wins; StripStyle() removes them. Apply styles
// the whole control, strip and page.
func (n *TabControlWidget) StripStyle(styles ...Style) *TabControlWidget {
	n.change(func() {
		n.strip = Style{}
		for _, s := range styles {
			n.strip = n.strip.Merge(s)
		}
	})
	return n
}

// OnSwitch runs fn after the page shown changes.
func (n *TabControlWidget) OnSwitch(fn func()) *TabControlWidget {
	n.change(func() { n.onSwitch = fn })
	return n
}

// shownKey is the key of the page shown, nil for none. Under mu.
func (n *TabControlWidget) shownKey() *pageKey {
	if len(n.keys) == 0 {
		return nil
	}
	return n.keys[n.shownIndex()]
}

func (n *TabControlWidget) build(c *ui.Context) ui.Element {
	page, win := n.page.signal(&n.core, "page"), windowOf(c)
	if !win.measuring { // a measure leaves it to the window
		ui.Watch(read(&n.core, func() bool { return n.page.value != n.shownIndex() }), func(off, _ bool) {
			if off {
				n.clamp()
			}
		})
	}
	// titled is the strip of the window's title bar, where it shows the tabs.
	titled := func() *titleStrip {
		if t := win.titled.Get(); t != nil && t.n == n {
			return t
		}
		return nil
	}
	keys := read(&n.core, func() tabKeys { return tabKeys{n.closable, n.plus} })
	var at func() ui.Element // the tab chosen
	keyed := false
	col := ui.Column()
	return col.Style(style.Gap(func() float32 {
		if titled() != nil {
			return 0
		}
		return c.Theme().Space(2)
	})).Children(func() {
		// The strip is made anew as its tabs get an x, and goes to the title
		// bar; what is around it stays, for what follows the focus in it.
		strip := ui.Column()
		win.strips = append(win.strips, tabStrip{col, strip})
		ui.OnCleanup(func() {
			win.strips = slices.DeleteFunc(win.strips, func(s tabStrip) bool { return s.strip == strip })
		})
		n.takesFocusAt(strip, func() ui.Element { // Focus (an access key) goes to the tab chosen
			if t := titled(); t != nil {
				return t.at()
			}
			return at()
		})
		strip.Children(func() {
			ui.DynamicOn(func() stripShape { return stripShape{keys(), titled() != nil} }, func(s stripShape) {
				if s.titled {
					return
				}
				at = n.strips(c, page, s.tabKeys)
				if !keyed && s.tabKeys != (tabKeys{}) {
					keyed = true
					col.OnKey(func(k ui.KeyEvent) bool {
						x := keys()
						return x.closable != nil && x.closable.key(k) || x.plus != nil && x.plus.key(k)
					})
				}
			})
		})
		keptPages(c, read(&n.core, n.shownKey), read(&n.core, func() []*pageKey { return slices.Clone(n.keys) }), func(k *pageKey) Control {
			mu.Lock()
			defer mu.Unlock()
			if i := slices.Index(n.keys, k); i >= 0 {
				return n.pages[i]
			}
			return nil
		})
	})
}

// tabKeys is what the user may ask of the tabs besides to show one.
type tabKeys struct {
	closable *closableTabs
	plus     *plusTabs
}

type stripShape struct {
	tabKeys
	titled bool
}

// tabStrip is the strip of tabs of the TabControl whose element is in.
type tabStrip struct{ in, strip ui.Element }

// titleStrip is the strip of the tabs of n in the title bar of a window
// (Form.SetTitleTabs), and at the tab chosen.
type titleStrip struct {
	n  *TabControlWidget
	at func() ui.Element
}

// strips makes the strip of tabs, and the "+" after it, and returns what says
// which tab is the one chosen.
func (n *TabControlWidget) strips(c *ui.Context, page *ui.Signal[int], x tabKeys) (at func() ui.Element) {
	if x.plus == nil {
		return n.tabs(c, page, x)
	}
	x.plus.row(c, func() { at = n.tabs(c, page, x) })
	return at
}

// clamp brings the page chosen, which is none of the pages, to the one shown,
// which is a switch.
func (n *TabControlWidget) clamp() {
	var fn func()
	n.change(func() {
		if i := n.shownIndex(); i != n.page.value {
			n.page.set(i)
			fn = n.onSwitch
		}
	})
	if fn != nil {
		Post(fn)
	}
}

// tabs makes the strip of tabs, of which page holds the index of the one
// chosen, with what x adds to each, and returns what says which tab that
// is.
func (n *TabControlWidget) tabs(c *ui.Context, page *ui.Signal[int], x tabKeys) (at func() ui.Element) {
	tabs := ui.TabsBase(page)
	tabs.List.OnChange(edited(&n.core, &n.page, page, &n.onSwitch))
	n.stripLook(c, tabs.List)
	els, press := map[*pageKey]ui.Element{}, pressed(c)
	focus := &windowOf(c).focus
	tabs.List.Children(func() {
		ui.For(read(&n.core, func() []*pageKey { return slices.Clone(n.keys) }), func(k *pageKey) *pageKey { return k }, func(k *pageKey) {
			label := read(&n.core, func() string {
				if i := slices.Index(n.keys, k); i >= 0 {
					return n.labels[i]
				}
				return "" // it leaves
			})
			tab := tabs.Tab().Label(label).OnPress(press)
			els[k] = tab
			had := tab.FocusPlace()
			ui.OnCleanup(func() {
				delete(els, k)
				if !had.Take() {
					return
				}
				mu.Lock()
				next, gone := els[n.shownKey()], !slices.Contains(n.keys, k)
				anew := !gone && x != (tabKeys{n.closable, n.plus})
				mu.Unlock()
				switch {
				case gone: // its page was removed: the tab now chosen takes the focus
					focus.back, focus.backTurn = next, focus.turn
				case anew: // the strip is made anew, and ui gives the tab in it the focus
					focus.tabs = n
				}
			})
			on, disabled := read(&n.core, func() bool { return n.shownKey() == k }), read(&n.core, func() bool { return n.disabled })
			if x := x.closable; x != nil {
				x.look(c, tab, on, disabled)
				x.tab(c, k, tab, label)
				return
			}
			headerTab(c, tab, on, disabled)
			tab.Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
		})
	})
	// The strip is one control: with the focus, it has it on the tab chosen,
	// whoever chose it, which the arrows go from.
	ui.Watch(read(&n.core, n.shownKey), func(k, _ *pageKey) {
		if tab, ok := els[k]; ok && tabs.List.FocusWithin() {
			tab.Focus()
		}
	})
	return func() ui.Element {
		mu.Lock()
		defer mu.Unlock()
		return els[n.shownKey()]
	}
}

// step shows the page d after the one shown, round the ends, as the user did.
func (n *TabControlWidget) step(d int) {
	var switched func()
	n.change(func() {
		if l := len(n.pages); l > 1 {
			n.page.set((n.shownIndex() + d + l) % l)
			switched = n.onSwitch
		}
	})
	if switched != nil {
		Post(switched)
	}
}

// stripLook styles the strip of tabs: the skin's chrome and its look of strips,
// under StripStyle's.
func (n *TabControlWidget) stripLook(c *ui.Context, strip ui.Element) {
	strip.Style(style.Align(style.Stretch), style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(1)) }))
	own := read(&n.core, func() *Style {
		if n.strip.empty() {
			return nil
		}
		s := n.strip
		return &s
	})
	disabled := read(&n.core, func() bool { return n.disabled })
	strip.Style(style.Dynamic(func() style.Attr {
		t, hc, own := c.Theme(), c.Preferences().HighContrast, own()
		tk, _ := skinOf(c)
		var chrome style.Attr
		var edges ownEdges
		if tk != nil && own == nil {
			edges.border = [4]float32{2: 1}
			chrome = style.Of(style.Background(tk.Chrome), style.BorderWidth(0, 0, 1, 0), style.BorderColor(t.Border))
		}
		return style.Of(chrome, stateAttrs(t, hc, lookOf(skinhook.KindTabStrip), own, edges, looked{disabled: disabled()}))
	}))
}

// headerTab gives a tab its look, on while it is the one chosen: ui's own, with
// a line under the one chosen, or the skin's look of tabs, whose border draws a
// line if it wants one. The tabs of a TabControl and of a Ribbon have it.
func headerTab(c *ui.Context, tab ui.Element, on, disabled func() bool) {
	follow := windowOf(c).skin
	tab.Style(style.Direction(style.Horizontal), style.Align(style.Center), style.NoShrink(true), style.Dynamic(func() style.Attr {
		t, hc := c.Theme(), c.Preferences().HighContrast
		tk, scale := skinOf(c)
		a := []style.Attr{style.Padding(t.Space(2), t.Space(3)), style.Radius(t.Radius)}
		if tk != nil && tk.TabHeight > 0 {
			a = append(a, style.MinHeight(style.Px(tk.TabHeight*scale)))
		}
		if on() {
			a = append(a, style.TextColor(t.Text), style.FontWeight(style.Semibold))
		} else {
			a = append(a, style.TextColor(t.TextMuted), style.Hover(style.TextColor(t.Text)))
		}
		if look := lookOf(skinhook.KindTabHeader); look != nil {
			focused := look.v[vFocused] != nil && tab.Focused()
			a = append(a, stateAttrs(t, hc, look, nil, ownEdges{}, looked{selected: on(), focused: focused, disabled: disabled()}))
		}
		return style.Of(a...)
	}))
	line := func() bool { follow.Get(); return on() && lookOf(skinhook.KindTabHeader) == nil }
	tab.Draw(func(p *ui.Painter, r ui.Rect) {
		if line() {
			p.Fill(ui.Rect{X: r.X + 6, Y: r.Y + r.H - 2, W: r.W - 12, H: 2}, style.Palette.Accent, 1)
		}
	})
	ui.Effect(func() { line(); tab.Repaint() })
}

func (n *TabControlWidget) showPage(i int) { n.SetPage(i) }

func (n *TabControlWidget) children() []Control { return n.pages }
