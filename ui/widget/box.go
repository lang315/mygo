package widget

import (
	"slices"
	"weak"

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
	b.fillsAsHeld, b.still = true, true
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

// adopt tells w it joins parent, and orphan that it left it. Under mu.
func adopt(parent *core, w Control) {
	if m, ok := w.(member); ok {
		m.joined(parent)
	}
	in := w.base()
	in.holders = append(in.holders, weak.Make(parent))
	if in.fills {
		parent.held(1)
	}
}

func orphan(parent *core, w Control) {
	if m, ok := w.(member); ok {
		m.left()
	}
	in := w.base()
	for i, h := range in.holders {
		if h.Value() == parent {
			in.holders = slices.Delete(in.holders, i, i+1)
			if in.fills {
				parent.held(-1)
			}
			return
		}
	}
}

// held counts n more controls that stretch across among those the container
// holds, and has it stretch, or no more, as they do (fillsAsHeld). What holds
// it hears of it only as its own answer changes: a change costs the depth of
// the tree, not its size. Under mu.
func (b *core) held(n int) {
	b.fillers += n
	if b.fillsAsHeld {
		b.setFills(b.fillers > 0)
	}
}

// setFills says whether the control stretches across the box that holds it:
// those that scroll or virtualize their rows (viewports: a list, table, tree,
// multi-line text, split, tab control, scroll panel) always do, set as they are
// made, as a row would otherwise center them at the height of all their
// content; the boxes and group boxes do when what they hold does
// (fillsAsHeld), so that a box of labels stays centred and a box with a list
// passes the height down to it. The control's own Align and VAlign still win
// (bind). Under mu.
func (b *core) setFills(on bool) {
	if b.fills == on {
		return
	}
	b.fills = on
	b.changed()
	n := 1
	if !on {
		n = -1
	}
	b.holders = slices.DeleteFunc(b.holders, func(h weak.Pointer[core]) bool {
		p := h.Value()
		if p != nil {
			p.held(n)
		}
		return p == nil // the program dropped the container
	})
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
				orphan(&b.core, w)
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
			orphan(&b.core, it.w)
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
		in := it.w.base()
		room := ui.Column()
		if b.dir == horizontal {
			room = ui.Row()
		}
		room.Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center),
			style.Dynamic(read(in, in.stretch)))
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

func (b *BoxWidget) children() []Control {
	cs := make([]Control, len(b.items))
	for i, it := range b.items {
		cs[i] = it.w
	}
	return cs
}
