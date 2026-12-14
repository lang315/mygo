package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BoxWidget lays out widgets in a column (VBox) or a row (HBox).
type BoxWidget struct {
	common[BoxWidget]
	dir     direction
	spacing float32
	items   []boxItem
	buttons bool // a ButtonBox: items at the end
}

type boxItem struct {
	w                 Control
	expand, fill, end bool
}

// VBox makes a column of widgets spacing DIPs apart.
func VBox(spacing int) *BoxWidget { return newBox(vertical, spacing) }

// HBox makes a row of widgets spacing DIPs apart.
func HBox(spacing int) *BoxWidget { return newBox(horizontal, spacing) }

// ButtonBox makes a row whose widgets sit at its end, as a dialog's
// buttons.
func ButtonBox() *BoxWidget {
	b := newBox(horizontal, 8)
	b.buttons = true
	return b
}

func newBox(d direction, spacing int) *BoxWidget {
	b := &BoxWidget{dir: d, spacing: float32(spacing)}
	b.init(b)
	return b
}

// Add adds widgets after the others at the start, at their natural size.
// A widget already in the box stays where it is.
func (b *BoxWidget) Add(ws ...Control) *BoxWidget {
	b.change(func() {
		for _, w := range ws {
			b.add(boxItem{w: w})
		}
	})
	return b
}

// Pack adds w after the others at the start. With expand it takes a share
// of the free room; with fill it grows to fill that share, else it sits in
// the middle of it.
func (b *BoxWidget) Pack(w Control, expand, fill bool) *BoxWidget {
	b.change(func() { b.add(boxItem{w: w, expand: expand, fill: fill}) })
	return b
}

// PackEnd adds w at the end, before the widgets packed at the end earlier.
func (b *BoxWidget) PackEnd(w Control, expand, fill bool) *BoxWidget {
	b.change(func() { b.add(boxItem{w: w, expand: expand, fill: fill, end: true}) })
	return b
}

// member is a control that takes note of the container it is in, as a
// RadioButton, whose group are those of its container. Both run under mu.
type member interface {
	joined(parent *core)
	left()
}

// adopt tells w it joins parent, and orphan that it left its container.
// Under mu.
func adopt(parent *core, w Control) {
	if m, ok := w.(member); ok {
		m.joined(parent)
	}
}

func orphan(w Control) {
	if m, ok := w.(member); ok {
		m.left()
	}
}

func (b *BoxWidget) add(it boxItem) {
	for _, have := range b.items {
		if have.w == it.w {
			return
		}
	}
	b.items = append(b.items, it)
	adopt(&b.core, it.w)
}

// Remove takes w out of the box.
func (b *BoxWidget) Remove(w Control) *BoxWidget {
	b.change(func() {
		for i, it := range b.items {
			if it.w == w {
				b.items = append(b.items[:i], b.items[i+1:]...)
				orphan(w)
				return
			}
		}
	})
	return b
}

// Clear takes every widget out of the box.
func (b *BoxWidget) Clear() *BoxWidget {
	b.change(func() {
		for _, it := range b.items {
			orphan(it.w)
		}
		b.items = nil
	})
	return b
}

// boxSpacer stands in a box's items for the free room between those at the
// start and those at the end.
var boxSpacer = boxItem{}

// laidOut returns the items as they stand in the box, from its start, with
// the room between its ends. Under mu.
func (b *BoxWidget) laidOut() []boxItem {
	if b.buttons {
		return slices.Clone(b.items)
	}
	var start, end []boxItem
	grows := false
	for _, it := range b.items {
		if it.end {
			end = append(end, it)
			continue
		}
		start = append(start, it)
		grows = grows || it.expand
	}
	if len(end) > 0 && !grows {
		start = append(start, boxSpacer)
	}
	slices.Reverse(end)
	return append(start, end...)
}

func (b *BoxWidget) build(c *ui.Context) ui.Element {
	e := ui.Row()
	if b.dir == vertical {
		e = ui.Column()
	}
	key := func(it boxItem) int {
		if it == boxSpacer {
			return 0
		}
		return it.w.base().id
	}
	items := func() { ui.For(read(&b.core, b.laidOut), key, b.item) }
	return e.BaseStyle(b.baseStyle(), style.Gap(b.spacing)).Children(func() {
		if !b.buttons {
			items()
			return
		}
		ui.Spacer()
		ui.Box().Style(style.GapX(b.spacing), style.Columns(read(&b.core, func() style.TrackList {
			return style.Repeat(max(len(b.items), 1), style.Fr(1))
		}))).Children(items)
	})
}

// baseStyle is how a row lays out, or a column.
func (b *BoxWidget) baseStyle() style.Attr {
	if b.dir == vertical {
		return style.Direction(style.Vertical)
	}
	return style.Of(style.Direction(style.Horizontal), style.Align(style.Center))
}

func (b *BoxWidget) item(it boxItem) {
	c := ui.Current()
	switch {
	case it == boxSpacer:
		ui.Spacer()
	case !it.expand:
		render(it.w, b.dir)
	case it.fill:
		render(it.w, b.dir, style.Grow(1))
	default:
		// The room is a box of the box's own direction, so that what it holds
		// stretches across the box, not along it.
		room := ui.Column()
		if b.dir == horizontal {
			room = ui.Row()
		}
		room.Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center),
			style.Dynamic(func() style.Attr {
				if fillsAcross(c, it.w) {
					return style.AlignSelf(style.Stretch)
				}
				return style.Attr{}
			}))
		in := it.w.base()
		room.Hidden(read(in, func() bool { return in.hidden })) // a hidden widget takes no room
		room.Children(func() {
			if b.dir == horizontal {
				render(it.w, b.dir, style.Grow(0)) // it keeps its width, centred in the room
			} else {
				render(it.w, b.dir)
			}
		})
	}
}

// fillsAcross: a box fills across when something it holds does (fillsAcross).
func (b *BoxWidget) fillsAcross(c *ui.Context) bool {
	mu.Lock()
	held := b.children()
	mu.Unlock()
	return slices.ContainsFunc(held, func(w Control) bool { return fillsAcross(c, w) })
}

func (b *BoxWidget) children() []Control {
	cs := make([]Control, len(b.items))
	for i, it := range b.items {
		cs[i] = it.w
	}
	return cs
}
