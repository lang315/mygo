package widget

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// slot renders the control that get returns, laid out along d, as it changes:
// the part of a container that holds one, nil for none. One that stretches
// across (setFills) grows where fills says.
func slot(b *core, d direction, fills bool, get func() Control) {
	ui.For(read(b, func() []*Control {
		w := get()
		if w == nil {
			return nil
		}
		return []*Control{w.base().boxed(w)}
	}), func(w *Control) int { return (*w).base().id }, func(w *Control) {
		if !fills {
			render(*w, d, nil)
			return
		}
		in := (*w).base()
		render(*w, d, read(in, func() grow {
			if in.fills {
				return always // what scrolls takes the room the container has
			}
			return asStyled
		}))
	})
}

// same reports whether a and b are the same control, and not nil.
func same(a, b Control) bool { return a != nil && b != nil && a.base() == b.base() }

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
	f.fillsAsHeld, f.viewsAsHeld, f.still = true, true, true
	f.lookAs(skinhook.KindGroupBox)
	return f
}

// Add sets the widget inside the frame; the frame's title widget is
// ignored.
func (f *GroupBoxWidget) Add(w Control) *GroupBoxWidget {
	f.change(func() {
		if w == nil || !same(w, f.titleW) {
			orphan(&f.core, f.child)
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
		if !same(w, f.child) {
			f.titleW = w
		}
	})
	return f
}

func (f *GroupBoxWidget) build(c *ui.Context) ui.Element {
	return framed(c).Children(func() {
		slot(&f.core, vertical, false, func() Control { return f.titleW })
		ui.Show(read(&f.core, func() bool { return f.titleW == nil && f.title != "" }), func() {
			ui.Text(f.title).Style(style.FontWeight(style.Bold), style.Dynamic(func() style.Attr { return skinType(c, labelRole) }))
		})
		slot(&f.core, vertical, true, func() Control { return f.child })
	})
}

// framed is a column in a border, as a GroupBox's and a Card's.
func framed(c *ui.Context) ui.Element {
	return ui.Column().Role(ui.RoleGroup).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius))
	}))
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

// Grid makes a grid whose columns are colSpacing DIPs apart and rows
// rowSpacing. Cells must not overlap: a widget whose cell another's span
// covers is not shown. A cell's Align and VAlign follow the box around
// the grid.
func Grid(colSpacing, rowSpacing int) *GridWidget {
	g := &GridWidget{colSp: float32(colSpacing), rowSp: float32(rowSpacing)}
	g.init(g)
	g.still = true
	return g
}

// Attach puts w in the cell at col, row, spanning width columns and height
// rows. A widget attached again moves; one attached to a taken cell
// replaces the widget there.
func (g *GridWidget) Attach(w Control, col, row, width, height int) *GridWidget {
	g.change(func() {
		g.cells = slices.DeleteFunc(g.cells, func(have gridCell) bool {
			return same(have.w, w) || have.col == col && have.row == row
		})
		g.cells = append(g.cells, gridCell{w, col, row, max(width, 1), max(height, 1)})
	})
	return g
}

func (g *GridWidget) build(c *ui.Context) ui.Element {
	return ui.Box().Style(style.GapX(g.colSp), style.GapY(g.rowSp), style.Columns(read(&g.core, func() style.TrackList {
		cols := 1
		for _, cl := range g.cells {
			cols = max(cols, cl.col+cl.width)
		}
		return style.Repeat(cols, style.Fr(1))
	}))).Children(func() {
		ui.For(read(&g.core, g.shown), func(w *Control) int { return (*w).base().id }, func(w *Control) {
			at := read(&g.core, func() gridCell { return g.cellOf(*w) })
			// Each in its cell by number, so that a hidden one moves no other.
			renderCell(*w, horizontal, nil, func(e ui.Element) {
				e.Style(style.Dynamic(func() style.Attr {
					cl := at()
					return style.Of(style.ColumnStart(cl.col+1), style.RowStart(cl.row+1), style.ColumnSpan(cl.width), style.RowSpan(cl.height))
				}))
			})
		})
	})
}

// cellOf returns the cell w is in. Under mu.
func (g *GridWidget) cellOf(w Control) gridCell {
	for _, cl := range g.cells {
		if same(cl.w, w) {
			return cl
		}
	}
	return gridCell{width: 1, height: 1} // it leaves
}

// shown returns the widgets of the cells that no span covers, row by row.
// Under mu.
func (g *GridWidget) shown() []*Control {
	var ws []*Control
	taken := map[[2]int]bool{}
	for _, cl := range g.ordered() {
		if cl.col < 0 || cl.row < 0 || taken[[2]int{cl.col, cl.row}] {
			continue
		}
		for r := range cl.height {
			for c := range cl.width {
				taken[[2]int{cl.col + c, cl.row + r}] = true
			}
		}
		ws = append(ws, cl.w.base().boxed(cl.w))
	}
	return ws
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
	s.still = true
	s.setFills(true)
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
	mu.Lock()
	down := s.vertical
	mu.Unlock()
	e := ui.ScrollView()
	if down {
		e.FillViewport()
	} else {
		e.Style(style.Overflow(style.ScrollBoth))
	}
	at := ui.NewScrollState()
	keep(s, "scroll", func() any {
		if o := (ui.Point{X: at.X(), Y: at.Y()}); o != (ui.Point{}) {
			return o
		}
		return nil
	}, func(v any) { o := v.(ui.Point); at.ScrollTo(o.X, o.Y) })
	return e.TrackScroll(at).Style(style.Grow(1)).Children(func() { slot(&s.core, vertical, false, func() Control { return s.child }) })
}

// remake makes the panel anew as it turns Vertical.
func (s *ScrollPanelWidget) remake(_ *ui.Context, place func()) {
	ui.DynamicOn(read(&s.core, func() bool { return s.vertical }), func(bool) { place() })
}

// SeparatorWidget is a line between widgets.
type SeparatorWidget struct{ common[SeparatorWidget] }

func Separator() *SeparatorWidget {
	s := &SeparatorWidget{}
	s.init(s)
	s.still = true
	return s
}

func (s *SeparatorWidget) build(*ui.Context) ui.Element { return ui.Divider() }

// keptPages shows the page of a sidebar or a tab control whose key shown
// gives, made (buildPage) as it first shows and kept while another shows,
// hidden: what is in it keeps its state, its edits and its scroll, and a
// page shown again does not make its elements anew. Hidden, it takes no
// room, no keys, no Tab and no focus of assistive technology. The focus it
// held goes nowhere as it hides, and comes back to where it was as it shows
// again, unless something took it meanwhile. A page whose key keys no
// longer gives goes; page returns the control of a key, nil for none.
func keptPages[K comparable](c *ui.Context, shown func() K, keys func() []K, page func(K) Control) {
	var zero K
	win := windowOf(c)
	live := func(ks []K) []K {
		now := keys()
		return slices.DeleteFunc(ks, func(k K) bool { return !slices.Contains(now, k) })
	}
	made := ui.NewSignalFunc([]K(nil), slices.Equal[[]K])
	ui.Watch(shown, func(k, _ K) {
		if was := made.Peek(); k != zero && !slices.Contains(was, k) {
			made.Set(append(live(slices.Clone(was)), k))
		}
	})
	ui.For(func() []K { return live(slices.Clone(made.Get())) }, func(k K) K { return k }, func(k K) {
		w := page(k)
		if w == nil {
			return
		}
		box := ui.Column().Style(style.Grow(1), style.MinWidth(0), style.MinHeight(0))
		place, had := box.FocusPlace(), 0
		ui.Watch(func() bool { return shown() == k }, func(on, _ bool) {
			f := &win.focus
			if !on {
				had = 0
				if place.Take() {
					had = f.turn
				}
				box.Hidden(true)
				win.pageMoved()
				return
			}
			box.Hidden(false)
			win.pageMoved()
			if had != 0 && f.turn <= had && !win.c.Root().FocusWithin() {
				if e := place.In(box); e != (ui.Element{}) {
					f.back, f.backTurn, f.backIn = e, f.turn, nil
				}
			}
			had = 0
		})
		box.Children(func() { buildPage(w) })
	})
}

// buildPage builds the page of a sidebar or a tab control. A page taller than
// the room scrolls, as WinForms' AutoScroll does, in a scroller that lays it
// out at least as high as the room (FillViewport), so that what grows or is
// packed at the end of a short page still takes the room. A page that is a
// viewport itself (core.scrolls) is not wrapped: it scrolls itself.
func buildPage(w Control) {
	_, own := w.(sidebar) // it scrolls its pages, its list in view
	ui.DynamicOn(read(w.base(), func() bool { return own || w.base().scrolls() }), func(viewport bool) {
		if viewport {
			render(w, vertical, func() grow { return always })
			return
		}
		ui.ScrollView().FillViewport().Style(style.Grow(1)).Children(func() { render(w, vertical, nil) })
	})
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
	s.isGroup = true // of the list and the page, as the fork named it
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

func (s *SidebarWidget) measurePage(name string) { s.measureAs = name }

func (s *SidebarWidget) scrollsPages() bool {
	return !slices.ContainsFunc(s.pages, func(p Control) bool { return p.base().scrolls() })
}

// SetMenuWidth sets the width of the list, in DIPs.
func (s *SidebarWidget) SetMenuWidth(w float32) *SidebarWidget {
	s.change(func() { s.width.set(w) })
	return s
}

// shown is the index of the page shown, -1 with no page: in a measure, the one
// measured, and the first where none of the pages has the name chosen. Under mu.
func (s *SidebarWidget) shown(measuring bool) int {
	name := s.selected.value
	if measuring && s.measureAs != "" {
		name = s.measureAs
	}
	if i := slices.Index(s.names, name); i >= 0 || len(s.names) == 0 {
		return i
	}
	return 0
}

func (s *SidebarWidget) build(c *ui.Context) ui.Element {
	measuring := windowOf(c).measuring
	sel, width := s.selected.signal(&s.core, "selected"), s.width.signal(&s.core, "width")
	// With no page of the name chosen, the first is.
	ui.Watch(read(&s.core, func() bool { i := s.shown(false); return i >= 0 && s.names[i] != s.selected.value }), func(off, _ bool) {
		if off {
			s.change(func() {
				if i := s.shown(false); i >= 0 {
					s.selected.set(s.names[i])
				}
			})
		}
	})
	type item struct{ name, title string }
	type page struct {
		name string
		id   int
	}
	var none func()
	split := ui.Split(width, func() {
		press := pressed(c)
		sb := ui.Sidebar(sel, func() {
			ui.For(read(&s.core, func() []item {
				items := make([]item, len(s.names))
				for i, name := range s.names {
					items[i] = item{name, s.titles[i]}
				}
				return items
			}), func(it item) string { return it.name }, func(it item) { ui.SidebarItem(it.name, nil, it.title).OnPress(press) })
		})
		sb.OnChange(edited(&s.core, &s.selected, sel, &none)).Style(style.Size(style.Fill), style.Dynamic(func() style.Attr {
			if tk, _ := skinOf(c); tk != nil && !c.Theme().Dark {
				return style.Background(tk.Chrome) // the light Control is the content's ground
			}
			return style.Attr{}
		}))
		s.takesFocus(sb)
	}, func() {
		keptPages(c, read(&s.core, func() page {
			if i := s.shown(measuring); i >= 0 {
				return page{s.names[i], s.pages[i].base().id}
			}
			return page{}
		}), read(&s.core, func() []page {
			ps := make([]page, len(s.names))
			for i, name := range s.names {
				ps[i] = page{name, s.pages[i].base().id}
			}
			return ps
		}), func(p page) Control {
			mu.Lock()
			defer mu.Unlock()
			if i := slices.Index(s.names, p.name); i >= 0 && s.pages[i].base().id == p.id {
				return s.pages[i]
			}
			return nil
		})
	})
	split.OnChange(edited(&s.core, &s.width, width, &none))
	return split.Style(style.Size(style.Fill))
}

func (s *SidebarWidget) showPage(i int) { s.Select(s.names[i]) }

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
	k.viewsAsHeld, k.still = true, true
	return k
}

// SetTitle shows w as the card's title; the card's body is ignored.
func (k *CardWidget) SetTitle(w Control) *CardWidget {
	k.change(func() {
		if !same(w, k.body) {
			orphan(&k.core, k.title)
			k.title = w
			adopt(&k.core, w)
		}
	})
	return k
}

// SetBody shows w as the card's body; the card's title is ignored.
func (k *CardWidget) SetBody(w Control) *CardWidget {
	k.change(func() {
		if !same(w, k.title) {
			k.hold(false)
			k.body = w
			k.hold(true)
		}
	})
	return k
}

// ShowBody shows the body, or hides it leaving the title.
func (k *CardWidget) ShowBody(on bool) *CardWidget {
	k.change(func() {
		k.hold(false)
		k.hideBody = !on
		k.hold(true)
	})
	return k
}

// hold has the card hold its body, or no more: a hidden one is not held, as it
// asks for nothing (setViewport). Under mu.
func (k *CardWidget) hold(on bool) {
	switch {
	case k.hideBody:
	case on:
		adopt(&k.core, k.body)
	default:
		orphan(&k.core, k.body)
	}
}

func (k *CardWidget) build(c *ui.Context) ui.Element {
	return framed(c).Style(style.Background(style.Palette.Surface), style.Dynamic(func() style.Attr {
		tk, _ := skinOf(c)
		if tk == nil {
			return style.Attr{}
		}
		a := []style.Attr{style.Radius(tk.RadiusCard)}
		if sh := tk.CardShadow; sh.Color.A != 0 {
			a = append(a, style.Shadow(style.BoxShadow{Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread, Color: sh.Color}))
		}
		return style.Of(a...)
	})).Children(func() {
		slot(&k.core, vertical, false, func() Control { return k.title })
		slot(&k.core, vertical, false, func() Control {
			if k.hideBody {
				return nil
			}
			return k.body
		})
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
	f.still = true
	return f
}

func (f *FlowPanelWidget) Add(ws ...Control) *FlowPanelWidget {
	f.change(func() {
		for _, w := range ws {
			if !slices.ContainsFunc(f.items, func(have Control) bool { return same(have, w) }) {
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
	justify := read(&f.core, func() bool { return f.justify })
	return ui.Row().Style(style.Wrap(true), style.Gap(f.spacing), style.Align(style.Center)).Children(func() {
		ui.For(read(&f.core, func() []*Control { return boxedAll(f.items) }), func(w *Control) int { return (*w).base().id }, func(w *Control) {
			renderCell(*w, horizontal, nil, func(e ui.Element) {
				e.Style(style.Dynamic(func() style.Attr {
					if justify() {
						return style.Of(style.Grow(1), style.Basis(style.MaxContent))
					}
					return style.Attr{}
				}))
			})
		})
	})
}

func (f *GroupBoxWidget) children() []Control    { return []Control{f.titleW, f.child} }
func (s *ScrollPanelWidget) children() []Control { return []Control{s.child} }
func (s *SidebarWidget) children() []Control     { return s.pages }
func (k *CardWidget) children() []Control        { return []Control{k.title, k.body} }
func (f *FlowPanelWidget) children() []Control   { return f.items }

// children of a grid, row by row.
func (g *GridWidget) children() []Control {
	cells := g.ordered()
	cs := make([]Control, len(cells))
	for i, c := range cells {
		cs[i] = c.w
	}
	return cs
}

// ordered returns the cells row by row. Under mu.
func (g *GridWidget) ordered() []gridCell {
	cells := slices.Clone(g.cells)
	slices.SortStableFunc(cells, func(a, b gridCell) int { return cmp.Or(cmp.Compare(a.row, b.row), cmp.Compare(a.col, b.col)) })
	return cells
}
