package widget

import (
	"slices"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GalleryItem is an item of a ribbon's gallery: its text, under its image
// when it has one.
type GalleryItem struct {
	Text  string
	Image *ui.Bitmap
}

// RibbonGalleryWidget is a gallery in a ribbon's group, as Office's Styles:
// a row of items, arrows that scroll it a row at a time, and a button that
// opens all the items in a grid under it. AddGallery makes one.
type RibbonGalleryWidget struct {
	common[RibbonGalleryWidget]
	items    []GalleryItem
	gen      int // moves as the items change
	columns  int
	sel      int // the item selected, -1 for none
	row      int // the row the strip shows
	open     mirror[bool]
	onSelect func(i int)
	onHover  func(i int)
	// tipBack is what had the focus before the key tips that opened the
	// drop-down, which gets it back as it closes; nil else. A window's.
	tipBack ui.Element
}

// AddGallery adds a gallery of items to the ribbon's last group (a new one
// with no title before any), columns items wide and one row high. Its
// arrows scroll it a row at a time, and its drop-down button, or its key
// tip, opens all the items in a grid under it, which the arrow keys move in,
// Enter picks from and Escape closes. Nothing is selected at first.
func (r *RibbonWidget) AddGallery(items []GalleryItem, columns int) *RibbonGalleryWidget {
	g := &RibbonGalleryWidget{items: slices.Clone(items), columns: max(columns, 1), sel: -1}
	g.init(g)
	r.change(func() {
		r.galleryTip = galleryTip
		r.add(g, true)
	})
	return g
}

// Selected returns the index of the item selected, -1 for none.
func (g *RibbonGalleryWidget) Selected() int { mu.Lock(); defer mu.Unlock(); return g.sel }

// SetSelected selects item i, none when i is out of range, and shows its
// row, without running OnSelect.
func (g *RibbonGalleryWidget) SetSelected(i int) *RibbonGalleryWidget {
	g.change(func() { g.selectItem(i) })
	return g
}

// SetItems replaces the items. The selection stays where its item still
// is, else it is none.
func (g *RibbonGalleryWidget) SetItems(items []GalleryItem) *RibbonGalleryWidget {
	g.change(func() {
		g.items = slices.Clone(items)
		g.gen++
		if g.sel >= len(g.items) {
			g.sel = -1
		}
		g.row = min(g.row, max(g.rows()-1, 0))
	})
	return g
}

// OnSelect runs fn with the item's index, on the event goroutine, after the
// user picks an item: a click in the strip or the drop-down, or Enter in the
// drop-down. A setter does not run it.
func (g *RibbonGalleryWidget) OnSelect(fn func(i int)) *RibbonGalleryWidget {
	g.change(func() { g.onSelect = fn })
	return g
}

// OnHover runs fn, on the event goroutine, as the pointer or the drop-down's
// arrow keys move over an item, with the item's index, for a live preview,
// and with -1 when they leave the items, or the drop-down closes.
func (g *RibbonGalleryWidget) OnHover(fn func(i int)) *RibbonGalleryWidget {
	g.change(func() { g.onHover = fn })
	return g
}

// selectItem selects item i, none out of range, and shows its row. Under mu.
func (g *RibbonGalleryWidget) selectItem(i int) {
	if i < 0 || i >= len(g.items) {
		g.sel = -1
		return
	}
	g.sel, g.row = i, i/g.columns
}

// rows is how many rows the items fill. Under mu.
func (g *RibbonGalleryWidget) rows() int { return (len(g.items) + g.columns - 1) / g.columns }

// galleryTip opens the drop-down of tp's command when it is an enabled
// gallery on e, which gives the focus back to back as it closes, and reports
// whether it did: a disabled one ends the tips as any disabled command does
// (galleryTip).
func galleryTip(tp ribbonTip, e, back ui.Element) bool {
	g, ok := tp.w.(*RibbonGalleryWidget)
	if !ok || !e.Available() {
		return false
	}
	g.change(func() { g.open.set(true); g.tipBack = back })
	return true
}

// galleryView is a gallery in a window: where the pointer and the drop-down's
// arrows are, and what OnHover was last given. On the window's thread.
type galleryView struct {
	g *RibbonGalleryWidget
	c *ui.Context
	// stripHov and popHov are the items under the pointer in the strip and
	// the drop-down, kept in a gap between items, -1 for none; hl is the item
	// the drop-down's arrows are on, -1 for none, a signal its items follow;
	// moved says the arrows or the pointer moved hl since it opened.
	stripHov, popHov int
	hl               *ui.Signal[int]
	moved            bool
	hover            int
	open             *ui.Signal[bool]
}

func (g *RibbonGalleryWidget) build(c *ui.Context) ui.Element {
	open, user := g.open.signalUser(&g.core, "open")
	v := &galleryView{g: g, c: c, stripHov: -1, popHov: -1, hl: ui.NewSignal(-1), hover: -1, open: open}
	box := ui.Row().Role(ui.RoleGroup).Style(style.Align(style.Stretch), style.Overflow(style.Clip), style.BorderWidth(1), style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.BorderColor(t.Border), style.Radius(t.Radius))
	}))
	box.Children(func() {
		v.strip()
		ui.Column().Style(style.BorderWidth(0, 0, 0, 1), style.Dynamic(func() style.Attr { return style.BorderColor(c.Theme().Border) })).Children(v.arrows)
	})
	// The user's open and close are the widget's. A close gives the focus back
	// to where the key tips took it from, after the drop-down's own.
	ui.Watch(open.Get, func(on, _ bool) {
		var back ui.Element
		locked(func() {
			if user() {
				g.open.commit(&g.core, open)
			}
			if !on {
				back, g.tipBack = g.tipBack, ui.Element{}
			}
		})
		if on {
			mu.Lock()
			sel := g.sel
			mu.Unlock()
			v.hl.Set(sel)
			v.moved, v.popHov = false, -1
		}
		if back != (ui.Element{}) {
			c.Post(func() {
				if back.Available() {
					back.Focus()
				}
			})
		}
		v.hovered()
	})
	// Disabled or gone, it closes: the drop-down is an overlay, out of the
	// disabled box.
	shut := func() {
		locked(func() { g.open.set(false); g.changed() })
		open.Set(false)
	}
	off := read(&g.core, func() bool { return g.disabled || g.isHidden() })
	ui.Watch(func() bool { return off() && open.Get() }, func(close, _ bool) {
		if close {
			shut()
		}
	})
	ui.OnCleanup(func() {
		mu.Lock()
		on := g.open.value
		mu.Unlock()
		if on {
			locked(func() { g.open.set(false); g.changed() })
		}
	})
	ui.PopoverBase(box, open, v.panel)
	return box
}

// hovered posts OnHover when the item under the pointer, or the drop-down's
// arrows, changed.
func (v *galleryView) hovered() {
	want := v.stripHov
	if v.open.Peek() {
		want = -1
		if v.moved {
			want = v.hl.Peek()
		}
	}
	if want == v.hover {
		return
	}
	v.hover = want
	mu.Lock()
	fn := v.g.onHover
	mu.Unlock()
	if fn != nil {
		Post(func() { fn(want) })
	}
}

// itemWidth is the width of an item, in the strip and the drop-down.
func itemWidth(t *ui.Theme) float32 { return t.Rem(4.5) }

// galleryShape is what the items shown are made from: the items, and the row
// of the strip.
type galleryShape struct {
	gen, row, n, columns int
}

// strip builds the strip: the row's items.
func (v *galleryView) strip() {
	g, c := v.g, v.c
	area := ui.Row().Style(style.Align(style.Stretch), style.Dynamic(func() style.Attr {
		t := c.Theme()
		mu.Lock()
		cols := g.columns
		mu.Unlock()
		return style.Of(style.Gap(t.Space(0.5)), style.Padding(t.Space(0.5)), style.Width(float32(cols)*(itemWidth(t)+t.Space(0.5))+t.Space(0.5)))
	}))
	// In a gap between items the pointer keeps the last one, so that a live
	// preview does not flash back; only leaving the items' area ends it.
	area.OnHover(func(in bool) {
		if !in {
			v.stripHov = -1
			v.hovered()
		}
	})
	area.Children(func() {
		ui.DynamicOn(read(&g.core, func() galleryShape { return galleryShape{g.gen, g.row, len(g.items), g.columns} }), func(s galleryShape) {
			items := v.items() // those of now: a SetItems since s ran it anew
			from := s.row * s.columns
			for i := from; i < min(from+s.columns, len(items)); i++ {
				v.item(i, items[i], false)
			}
		})
	})
}

// items returns the gallery's items, read once: SetItems replaces the
// slice, never writes in it.
func (v *galleryView) items() []GalleryItem {
	mu.Lock()
	defer mu.Unlock()
	return v.g.items
}

// item builds it, item i, marked when selected, lit when the pointer or the
// drop-down's arrows (inPanel) are on it.
func (v *galleryView) item(i int, it GalleryItem, inPanel bool) ui.Element {
	g, c := v.g, v.c
	sel := read(&g.core, func() bool { return g.sel == i })
	e := ui.ButtonBase().TabStop(false).Label(it.Text).Checked(sel).OnClick(func() { v.pick(i) })
	e.KeepFocus()
	lit := func() bool { return inPanel && v.hl.Get() == i }
	e.Style(style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Center), style.Dynamic(func() style.Attr {
		t := c.Theme()
		a := []style.Attr{style.Width(itemWidth(t)), style.Radius(t.Radius), style.Padding(t.Space(0.5)), style.Gap(t.Space(0.5))}
		switch {
		case sel():
			bg, fg := highlightOf(t)
			a = append(a, style.Background(bg), style.TextColor(fg))
		case lit():
			a = append(a, style.Background(t.SurfaceHover))
		default:
			a = append(a, style.Hover(style.Background(t.SurfaceHover)))
		}
		if lit() {
			a = append(a, style.BorderWidth(1), style.BorderColor(t.Accent))
		}
		return style.Of(a...)
	}))
	e.OnHover(func(in bool) {
		if !in {
			return
		}
		if !inPanel {
			v.stripHov = i
		} else if i != v.popHov {
			v.popHov, v.moved = i, true
			v.hl.Set(i)
		}
		v.hovered()
	})
	e.Children(func() {
		if it.Image != nil {
			drawBitmapIcon(it.Image, func() float32 {
				scale := c.Preferences().TextScale
				if scale <= 0 {
					scale = 1
				}
				return 32 * scale
			})
		}
		ui.Text(it.Text).AccessHidden(true).Style(style.TextAlign(style.Center), style.MaxLines(2), style.Dynamic(func() style.Attr { return style.FontSize(c.Theme().Rem(0.85)) }))
	})
	return e
}

// arrows builds the up and down arrows, which scroll the strip a row, and the
// button that opens the drop-down.
func (v *galleryView) arrows() {
	g := v.g
	scroll := func(d int) {
		g.change(func() { g.row = max(0, min(g.row+d, g.rows()-1)) })
	}
	up := v.arrow(l10n.Previous(), 180).Disabled(read(&g.core, func() bool { return g.row == 0 }))
	up.OnClick(func() { scroll(-1) })
	down := v.arrow(l10n.Next(), 0).Disabled(read(&g.core, func() bool { return g.row >= g.rows()-1 }))
	down.OnClick(func() { scroll(1) })
	// A press on the gallery is not outside the drop-down: it toggles.
	more := v.arrow(l10n.More(), -1).HasPopup(ui.PopupGrid).Expanded(v.open.Get)
	more.OnClick(func() { v.open.Set(!v.open.Peek()) })
}

// arrow builds a button of the arrows' column, a third of its height, its
// chevron turned by turn degrees; -1 draws the drop-down's, under a line.
func (v *galleryView) arrow(label string, turn float32) ui.Element {
	c := v.c
	e := ui.ButtonBase().Label(label)
	e.Style(style.Grow(1), style.Basis(0), style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Center), style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Width(t.Rem(1.25)), style.Hover(style.Background(t.SurfaceHover)))
	}))
	e.Children(func() {
		muted := style.Dynamic(func() style.Attr {
			t := c.Theme()
			return style.Of(style.FontSize(t.Space(3)), style.TextColor(t.TextMuted))
		})
		if turn < 0 {
			ui.Row().Style(style.Height(1), style.Dynamic(func() style.Attr {
				t := c.Theme()
				return style.Of(style.Width(t.Space(2.5)), style.Background(t.TextMuted))
			}))
			turn = 0
		}
		ui.Icon(chevronDown).Style(muted, style.Rotate(turn))
	})
	return e
}

// panel builds the drop-down: all the items in a grid, columns wide, which
// takes the keyboard while it shows: the arrows move in it, Enter picks.
func (v *galleryView) panel(panel ui.Element) {
	g, c := v.g, v.c
	comboPanel(c, panel)
	panel.Style(style.Dynamic(func() style.Attr { return style.Padding(c.Theme().Space(1)) }))
	panel.Focusable()
	panel.FocusRing(false)
	panel.AutoFocus()
	panel.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		mu.Lock()
		cols, n := g.columns, len(g.items)
		mu.Unlock()
		right, left := ui.KeyRight, ui.KeyLeft
		if c.Direction() == ui.RightToLeft { // the grid's start is on the right
			right, left = left, right
		}
		step := 0
		switch k.Key {
		case right:
			step = 1
		case left:
			step = -1
		case ui.KeyDown:
			step = cols
		case ui.KeyUp:
			step = -cols
		case ui.KeyEnter:
			if hl := v.hl.Peek(); hl >= 0 && hl < n {
				v.pick(hl)
			}
			return true
		default:
			return false
		}
		hl := v.hl.Peek()
		if hl >= n { // SetItems took it away
			hl = -1
		}
		j := hl + step
		if hl < 0 {
			j = 0
		}
		if j >= 0 && j < n {
			v.hl.Set(j)
			v.moved = true
			v.hovered()
		}
		return true
	})
	// SetItems takes the arrows off an item that is gone.
	ui.Watch(read(&g.core, func() int { return len(g.items) }), func(n, _ int) {
		if v.hl.Peek() >= n {
			v.hl.Set(-1)
		}
	})
	grid := ui.Row().Style(style.Wrap(true), style.Dynamic(func() style.Attr {
		t := c.Theme()
		mu.Lock()
		cols := g.columns
		mu.Unlock()
		return style.Of(style.Gap(t.Space(0.5)), style.Width(float32(cols)*itemWidth(t)+float32(cols-1)*t.Space(0.5)))
	}))
	grid.OnHover(func(in bool) {
		if !in && v.popHov >= 0 {
			v.popHov, v.moved = -1, false // off the items: OnHover(-1), the arrows going on from hl
			v.hovered()
		}
	})
	grid.Children(func() {
		ui.DynamicOn(read(&g.core, func() galleryShape { return galleryShape{g.gen, 0, len(g.items), g.columns} }), func(galleryShape) {
			for i, it := range v.items() { // those of now: a SetItems since the key ran it anew
				e := v.item(i, it, true)
				ui.Watch(func() bool { return v.hl.Get() == i }, func(on, _ bool) {
					if on {
						panel.ActiveDescendant(e) // assistive technology reads the item the arrows are on
					}
				})
			}
		})
	})
}

// pick selects item i as the user did, closes the drop-down, and posts
// OnSelect.
func (v *galleryView) pick(i int) {
	g := v.g
	var fn func(int)
	locked(func() {
		if i >= len(g.items) {
			return
		}
		g.selectItem(i)
		g.changed()
		fn = g.onSelect
	})
	v.open.Set(false)
	if fn != nil {
		Post(func() { fn(i) })
	}
}
