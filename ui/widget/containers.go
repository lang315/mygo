//go:build widget_unported

package widget

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// GroupBoxWidget draws a border with a title around one widget.
type GroupBoxWidget struct {
	common[GroupBoxWidget]
	title  string
	titleW Control
	child  Control
}

// GroupBox makes a frame titled title.
func GroupBox(title string) *GroupBoxWidget {
	f := &GroupBoxWidget{title: title}
	f.init(f)
	f.lookAs(skinhook.KindGroupBox)
	return f
}

// Add sets the widget inside the frame; the frame's title widget is
// ignored.
func (f *GroupBoxWidget) Add(w Control) *GroupBoxWidget {
	f.change(func() {
		if w != f.titleW {
			if f.child != nil {
				orphan(&f.core, f.child)
			}
			f.child = w
			adopt(&f.core, w)
		}
	})
	return f
}

// SetTitleWidget shows w as the title instead of the text; the frame's
// child is ignored.
func (f *GroupBoxWidget) SetTitleWidget(w Control) *GroupBoxWidget {
	f.change(func() {
		if w != f.child {
			f.titleW = w
		}
	})
	return f
}

func (f *GroupBoxWidget) build(c *ui.Context) ui.Element {
	t := c.Theme()
	return ui.Column(c).Gap(t.Space(2)).Padding(t.Space(3)).Border(1, t.Border).Radius(t.Radius).Children(func() {
		outer := axis
		axis = vertical
		defer func() { axis = outer }()
		switch {
		case f.titleW != nil:
			render(c, f.titleW)
		case f.title != "":
			skinType(c, ui.Text(c, f.title).Bold(), labelRole)
		}
		if f.child != nil {
			e := render(c, f.child)
			if fillsAcross(f.child) {
				e.Grow(1) // what scrolls takes the room the frame has
			}
		}
	})
}

// GridWidget places widgets in cells of rows and columns.
type GridWidget struct {
	common[GridWidget]
	colSp, rowSp float32
	cells        []gridCell
}

type gridCell struct {
	w                       Control
	col, row, width, height int
}

// holeKey keys the empty cells a grid fills its holes with.
type holeKey struct{ col, row int }

// Grid makes a grid whose columns are colSpacing DIPs apart and rows
// rowSpacing. Cells must not overlap: a widget whose cell another's span
// covers is not shown. A cell's Align and VAlign follow the box around
// the grid.
func Grid(colSpacing, rowSpacing int) *GridWidget {
	g := &GridWidget{colSp: float32(colSpacing), rowSp: float32(rowSpacing)}
	g.init(g)
	return g
}

// Attach puts w in the cell at col, row, spanning width columns and height
// rows. A widget attached again moves; one attached to a taken cell
// replaces the widget there.
func (g *GridWidget) Attach(w Control, col, row, width, height int) *GridWidget {
	g.change(func() {
		g.cells = slices.DeleteFunc(g.cells, func(have gridCell) bool {
			return have.w == w || have.col == col && have.row == row
		})
		g.cells = append(g.cells, gridCell{w, col, row, max(width, 1), max(height, 1)})
	})
	return g
}

// build places the cells in row order: ui's grid flows children into the
// next free cell, so the holes before each cell get empty boxes.
func (g *GridWidget) build(c *ui.Context) ui.Element {
	cols, rows := 0, 0
	for _, cl := range g.cells {
		cols, rows = max(cols, cl.col+cl.width), max(rows, cl.row+cl.height)
	}
	at := make(map[[2]int]*gridCell, len(g.cells))
	taken := make([]bool, cols*rows)
	for i := range g.cells {
		cl := &g.cells[i]
		at[[2]int{cl.col, cl.row}] = cl
	}
	e := ui.Grid(c).GapX(g.colSp).GapY(g.rowSp)
	if cols > 0 {
		e.Columns(cols)
	}
	return e.Children(func() {
		for r := range rows {
			for col := range cols {
				if taken[r*cols+col] {
					continue
				}
				cl, ok := at[[2]int{col, r}]
				if !ok {
					ui.Box(c.Key(holeKey{col, r}))
					continue
				}
				for dr := range cl.height {
					for dc := range cl.width {
						if r+dr < rows && col+dc < cols {
							taken[(r+dr)*cols+col+dc] = true
						}
					}
				}
				if cl.w.base().hidden { // keep its cells, or ui flows the next ones in
					keeping.hold(cl.w.base()) // and the widget, to redraw when it shows
					ui.Box(c.Key(holeKey{col, r})).ColumnSpan(cl.width).RowSpan(cl.height)
					continue
				}
				render(c, cl.w).ColumnSpan(cl.width).RowSpan(cl.height)
			}
		}
	})
}

// ScrollPanelWidget scrolls a widget larger than its room.
type ScrollPanelWidget struct {
	common[ScrollPanelWidget]
	child    Control
	vertical bool
}

func ScrollPanel(w Control) *ScrollPanelWidget {
	s := &ScrollPanelWidget{child: w}
	s.init(s)
	return s
}

// Vertical makes the panel scroll up and down only, as a page of a sidebar
// does (buildPage): the content keeps the panel's width, so its labels wrap
// there, and it is laid out at least as high as the panel (FillViewport), so
// that what grows or is packed at the end takes the room. Without it the
// panel scrolls both ways and lays the content out at its natural size.
func (s *ScrollPanelWidget) Vertical() *ScrollPanelWidget {
	s.change(func() { s.vertical = true })
	return s
}

func (s *ScrollPanelWidget) build(c *ui.Context) ui.Element {
	if s.vertical {
		return ui.Scroll(c).Grow(1).FillViewport().Children(func() {
			outer := axis
			axis = vertical
			defer func() { axis = outer }()
			render(c, s.child)
		})
	}
	return ui.ScrollBoth(c).Grow(1).Children(func() {
		outer := axis
		axis = vertical
		defer func() { axis = outer }()
		render(c, s.child)
	})
}

// SeparatorWidget is a line between widgets.
type SeparatorWidget struct{ common[SeparatorWidget] }

func Separator() *SeparatorWidget {
	s := &SeparatorWidget{}
	s.init(s)
	return s
}

func (s *SeparatorWidget) build(c *ui.Context) ui.Element { return ui.Divider(c) }

// TabControlWidget shows one of its pages, chosen by tabs.
type TabControlWidget struct {
	common[TabControlWidget]
	labels   []string
	pages    []Control
	keys     []*pageKey // one for each page: the key of its tab, so that a widget on two pages has two tabs
	page     mirror[int]
	onSwitch func()
	strip    Style // StripStyle's, merged

	// closable, set by SetClosable, builds the strip of closable tabs, with
	// the keys on col (tabs_closable.go); nil while the tabs do not close,
	// so that a control never made closable links none of it.
	closable  func(c *ui.Context, col ui.Element, p *int) ui.Element
	onClosing func(page Control) bool // OnPageClosing's

	// plus, set by SetNewPageButton, builds the strip with a "+" after the
	// last tab, which runs newPage (tabform.go); nil without one. titled is
	// set while its form's header bar drew the strip in this frame
	// (Form.SetTitleTabs), so that build draws the page alone.
	plus    func(c *ui.Context, col ui.Element, p *int) ui.Element
	newPage func()
	titled  bool
}

// pageKey tells the tab of a page apart from the others'. It is not empty:
// pointers to empty values may be equal.
type pageKey struct{ _ byte }

func TabControl() *TabControlWidget {
	n := &TabControlWidget{}
	n.init(n)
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

func (n *TabControlWidget) build(c *ui.Context) ui.Element {
	if tabPage != nil { // the page alone, its strip in the form's title bar (tabform.go)
		if e, ok := tabPage(c, n); ok {
			return e
		}
	}
	col := ui.Column(c).Gap(c.Theme().Space(2))
	return col.Children(func() {
		p, _ := n.page.bind()
		var strip ui.Element
		if n.plus != nil { // the tabs and a "+" (tabform.go)
			strip = n.plus(c, col, p)
		} else {
			strip = n.tabs(c, col, p)
		}
		n.endStrip(c, strip, p)
		if i := *p; i >= 0 && i < len(n.pages) {
			buildPage(c, n.pages[i])
		}
	})
}

// tabs builds the strip of tabs, with the keys of closable tabs on col.
// Under mu.
func (n *TabControlWidget) tabs(c *ui.Context, col ui.Element, p *int) ui.Element {
	var strip ui.Element
	if n.closable != nil {
		strip = n.closable(c, col, p)
	} else {
		keys := make([]any, len(n.keys))
		for i, k := range n.keys {
			keys[i] = k // a tab keeps the focus of its page, whatever its index
		}
		if look := lookOf(skinhook.KindTabHeader); look != nil {
			strip = n.headers(c, p, keys, look)
		} else {
			strip = ui.TabsKeyed(c, p, keys, n.labels)
		}
		strip.OnChange(onChange(&n.page, n.onSwitch))
	}
	n.inner = strip // Focus (an access key) goes to the tabs, not to the column around them
	return strip
}

// endStrip styles strip, which holds the tabs, and takes the choice of the
// tabs, *p. Under mu.
func (n *TabControlWidget) endStrip(c *ui.Context, strip ui.Element, p *int) {
	look := lookOf(skinhook.KindTabStrip)
	if tk, _ := skinOf(c); tk != nil && n.strip.empty() {
		strip.Background(tk.Chrome).BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border)
	}
	if look != nil || !n.strip.empty() {
		// The skin's look under StripStyle's, property by property.
		dark, hover, focused, pressed := c.Theme().Dark, strip.Hovered(), strip.Focused(), strip.Pressed()
		var st props
		if look != nil {
			st = look.effective(dark, hover, false, focused, pressed, n.disabled)
		}
		if !n.strip.empty() {
			own := n.strip.effective(dark, hover, false, focused, pressed, n.disabled)
			st.over(&own)
		}
		st.apply(c, strip, n) // n keys the strip's text color, apart from the control's
	}
	// Tabs clamps *p while it builds, without OnChange: see it here.
	if changed := *p != n.page.value; changed {
		n.page.value = *p
		if n.onSwitch != nil {
			Post(n.onSwitch)
		}
	}
}

// headers builds the strip of tabs as ui.TabsKeyed does, each tab with the
// skin's look over it, selected while open, and without the line under the
// open one: the look's border draws one if it wants one. Under mu.
func (n *TabControlWidget) headers(c *ui.Context, p *int, keys []any, look *Style) ui.Element {
	t := c.Theme()
	tabs := ui.TabsKeyedBase(c, p, keys)
	return tabs.List.Gap(t.Space(1)).Children(func() {
		for i, label := range n.labels {
			n.headerTab(c, tabs, i, i == *p, keys, look).Children(func() { ui.Text(c, label).SingleLine() })
		}
	})
}

// headerTab makes tab i of tabs with the skin's look over it, as headers
// builds it, on while open; the caller gives it its children. Under mu.
func (n *TabControlWidget) headerTab(c *ui.Context, tabs ui.TabsParts, i int, on bool, keys []any, look *Style) ui.Element {
	return headerTab(c, tabs, i, on, keys, look, n.disabled)
}

// headerTab makes tab i of tabs with the skin's look over it, on while open,
// in the look's disabled variant while disabled: the tabs of a TabControl
// and of a Ribbon. The caller gives it its children. Under mu.
func headerTab(c *ui.Context, tabs ui.TabsParts, i int, on bool, keys []any, look *Style, disabled bool) ui.Element {
	t := c.Theme()
	tab := tabs.Tab(i).Padding(t.Space(2), t.Space(3)).FocusRing(false)
	if h := t.Metrics.TabHeight; h > 0 {
		tab.MinHeight(h).AlignItems(ui.Center)
	}
	hover := tab.Hovered()
	tab.TextColor(t.TextMuted)
	if on {
		tab.TextColor(t.Text).FontWeight(600)
	} else if hover {
		tab.TextColor(t.Text)
	}
	st := look.effective(t.Dark, hover, on, tab.Focused(), tab.Pressed(), disabled)
	st.apply(c, tab, keys[i])
	tab.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if tab.FocusVisible() {
			pt.FocusRing(r, [4]float32{t.Radius, t.Radius, t.Radius, t.Radius})
		}
	})
	return tab
}

// buildPage builds the page of a sidebar or a tab control. A page taller than
// the room scrolls, as WinForms' AutoScroll does, in a scroller that lays it
// out at least as high as the room (FillViewport), so that what grows or is
// packed at the end of a short page still takes the room. A page that is a
// viewport itself (isViewport) is not wrapped: it scrolls itself. Under mu,
// while building.
func buildPage(c *ui.Context, w Control) {
	build := func() {
		outer := axis
		axis = vertical
		e := render(c, w)
		axis = outer
		if isViewport(w) {
			e.Grow(1) // the scroller below grows; a viewport takes the room itself
		}
	}
	if isViewport(w) {
		build()
		return
	}
	ui.Scroll(c).Grow(1).FillViewport().Children(build)
}

// isViewport reports whether the page w scrolls or virtualizes itself, and so
// is not put in a scroller: a table, a list, a tree, a multi-line text box,
// a scroll panel or a box, group box or card holding one (fillsAcross), a web
// view, which is a window of its own, or a Custom control, which may draw a
// ui.List. Under mu.
func isViewport(w Control) bool {
	switch w := w.(type) {
	case nil:
		return false
	case *WebBrowserWidget:
		return true
	case *BoxWidget:
		for _, it := range w.items {
			if !it.w.base().hidden && isViewport(it.w) { // a hidden list asks for nothing
				return true
			}
		}
		return false
	case *GroupBoxWidget:
		return isViewport(w.child)
	case *CardWidget:
		return isViewport(w.title) || !w.hideBody && isViewport(w.body)
	case *CustomWidget:
		return true // its element is opaque: a ui.List in it would be laid out unbounded
	}
	return fillsAcross(w)
}

// SidebarWidget shows one of its pages, chosen in a list at its side.
type SidebarWidget struct {
	common[SidebarWidget]
	names, titles []string
	pages         []Control
	selected      mirror[string]
	width         mirror[float32]
	measureAs     string // while a dialog fits to its tallest page: the page measured
}

func Sidebar() *SidebarWidget {
	s := &SidebarWidget{}
	s.width.set(200)
	s.init(s)
	return s
}

// Add adds a page named name, listed as title, showing w. A name already
// there is ignored.
func (s *SidebarWidget) Add(name, title string, w Control) *SidebarWidget {
	s.change(func() {
		if slices.Contains(s.names, name) {
			return
		}
		s.names, s.titles, s.pages = append(s.names, name), append(s.titles, title), append(s.pages, w)
	})
	return s
}

// Remove removes the page named name.
func (s *SidebarWidget) Remove(name string) *SidebarWidget {
	s.change(func() {
		for i, n := range s.names {
			if n == name {
				s.names = append(s.names[:i], s.names[i+1:]...)
				s.titles = append(s.titles[:i], s.titles[i+1:]...)
				s.pages = append(s.pages[:i], s.pages[i+1:]...)
				return
			}
		}
	})
	return s
}

// Selected returns the name of the page shown.
func (s *SidebarWidget) Selected() string { mu.Lock(); defer mu.Unlock(); return s.selected.value }

func (s *SidebarWidget) Select(name string) *SidebarWidget {
	s.change(func() { s.selected.set(name) })
	return s
}

// pagesToMeasure returns the names of the pages but the one shown. Under mu.
func (s *SidebarWidget) pagesToMeasure() []string {
	shown := s.selected.value
	if !slices.Contains(s.names, shown) && len(s.names) > 0 {
		shown = s.names[0]
	}
	var out []string
	for _, n := range s.names {
		if n != shown {
			out = append(out, n)
		}
	}
	return out
}

// SetMenuWidth sets the width of the list, in DIPs.
func (s *SidebarWidget) SetMenuWidth(w float32) *SidebarWidget {
	s.change(func() { s.width.set(w) })
	return s
}

func (s *SidebarWidget) build(c *ui.Context) ui.Element {
	sel, _ := s.selected.bind()
	if m := s.measureAs; m != "" && c.Measuring() {
		sel = &m
	}
	if !slices.Contains(s.names, *sel) && len(s.names) > 0 {
		*sel = s.names[0]
		s.selected.value = *sel
	}
	width, _ := s.width.bind()
	return ui.Split(c, width, func() {
		sb := ui.Sidebar(c, sel, func() {
			for i, name := range s.names {
				ui.SidebarItem(c, name, nil, s.titles[i])
			}
		}).OnChange(onChange(&s.selected, nil)).Fill()
		if tk, _ := skinOf(c); tk != nil && !c.Theme().Dark {
			sb.Background(tk.Chrome) // the light Control is the content's ground
		}
	}, func() {
		for i, name := range s.names {
			if name == *sel {
				buildPage(c, s.pages[i])
			}
		}
	}).Fill()
}

// CardWidget is a titled box whose body can be hidden.
type CardWidget struct {
	common[CardWidget]
	title, body Control
	hideBody    bool
}

func Card() *CardWidget {
	k := &CardWidget{}
	k.init(k)
	k.lookAs(skinhook.KindCard)
	return k
}

// SetTitle shows w as the card's title; the card's body is ignored.
func (k *CardWidget) SetTitle(w Control) *CardWidget {
	k.change(func() {
		if w != k.body {
			k.title = w
		}
	})
	return k
}

// SetBody shows w as the card's body; the card's title is ignored.
func (k *CardWidget) SetBody(w Control) *CardWidget {
	k.change(func() {
		if w != k.title {
			k.body = w
		}
	})
	return k
}

// ShowBody shows the body, or hides it leaving the title.
func (k *CardWidget) ShowBody(on bool) *CardWidget { k.change(func() { k.hideBody = !on }); return k }

func (k *CardWidget) build(c *ui.Context) ui.Element {
	t := c.Theme()
	col := ui.Column(c).Gap(t.Space(2)).Padding(t.Space(3)).Border(1, t.Border).Radius(t.Radius).
		Background(t.Surface)
	if tk, _ := skinOf(c); tk != nil {
		col.Radius(tk.RadiusCard)
		if sh := tk.CardShadow; sh.Color.A != 0 {
			col.Shadow(0, sh.Y, sh.Blur, sh.Spread, sh.Color)
		}
	}
	return col.Children(func() {
		outer := axis
		axis = vertical
		defer func() { axis = outer }()
		if k.title != nil {
			render(c, k.title)
		}
		if k.body != nil && !k.hideBody {
			render(c, k.body)
		}
	})
}

// FlowPanelWidget lays out widgets in a row that wraps onto new lines.
type FlowPanelWidget struct {
	common[FlowPanelWidget]
	spacing float32
	items   []Control
	justify bool
}

func FlowPanel(spacing int) *FlowPanelWidget {
	f := &FlowPanelWidget{spacing: float32(spacing)}
	f.init(f)
	return f
}

func (f *FlowPanelWidget) Add(ws ...Control) *FlowPanelWidget {
	f.change(func() {
		for _, w := range ws {
			if !slices.Contains(f.items, w) {
				f.items = append(f.items, w)
				adopt(&f.core, w)
			}
		}
	})
	return f
}

func (f *FlowPanelWidget) Clear() *FlowPanelWidget {
	f.change(func() {
		for _, w := range f.items {
			orphan(&f.core, w)
		}
		f.items = nil
	})
	return f
}

// Justify makes every line, the last too, reach both edges: the lines break
// at the items' natural widths as without it, then each line's items grow
// equally to fill it, the gaps unchanged. An item alone on the last line
// takes all its width.
func (f *FlowPanelWidget) Justify() *FlowPanelWidget {
	f.change(func() { f.justify = true })
	return f
}

func (f *FlowPanelWidget) build(c *ui.Context) ui.Element {
	return ui.Row(c).Wrap().Gap(f.spacing).Children(func() {
		outer := axis
		axis = horizontal
		defer func() { axis = outer }()
		for _, w := range f.items {
			e := render(c, w)
			if f.justify {
				e.Grow(1).BasisAuto()
			}
		}
	})
}

func (n *TabControlWidget) fillsAcross() bool { return true }

func (f *GroupBoxWidget) fillsAcross() bool    { return f.child != nil && fillsAcross(f.child) }
func (s *ScrollPanelWidget) fillsAcross() bool { return true }

func (f *GroupBoxWidget) children() []Control    { return []Control{f.titleW, f.child} }
func (s *ScrollPanelWidget) children() []Control { return []Control{s.child} }
func (n *TabControlWidget) children() []Control  { return n.pages }
func (s *SidebarWidget) children() []Control     { return s.pages }
func (k *CardWidget) children() []Control        { return []Control{k.title, k.body} }
func (f *FlowPanelWidget) children() []Control   { return f.items }

// children of a grid, row by row.
func (g *GridWidget) children() []Control {
	cells := slices.Clone(g.cells)
	slices.SortStableFunc(cells, func(a, b gridCell) int { return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.col, b.col)) })
	cs := make([]Control, len(cells))
	for i, c := range cells {
		cs[i] = c.w
	}
	return cs
}
