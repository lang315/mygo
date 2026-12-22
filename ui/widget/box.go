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
	in      map[int]boxItem // items by the id of their widget: its type may have no ==
	// repacks counts the widgets that left, which may be back with other flags:
	// the rows look theirs up again.
	repacks int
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
	b.fillsAsHeld, b.viewsAsHeld, b.still = true, true, true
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
	if w == nil {
		return
	}
	if m, ok := w.(member); ok {
		m.joined(parent)
	}
	in := w.base()
	if h := in.holders; len(h) == cap(h) {
		// It would grow: the containers the program dropped make room first. It
		// doubles the room of those left, so that this is linear in all.
		h = slices.DeleteFunc(h, func(h weak.Pointer[core]) bool { return h.Value() == nil })
		in.holders = slices.Grow(h, len(h)+1)
	}
	in.holders = append(in.holders, weak.Make(parent))
	if in.fills {
		parent.held(1)
	}
	if in.scrolls() && !in.hidden {
		parent.heldViewport(1)
	}
}

func orphan(parent *core, w Control) {
	if w == nil {
		return
	}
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
			if in.scrolls() && !in.hidden {
				parent.heldViewport(-1)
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
	was := b.scrolls()
	b.fills = on
	b.changed()
	b.tellHolders(on, (*core).held)
	b.scrollsNow(was)
}

// tellHolders tells the containers holding the control that it counts among
// what tell counts, or no more. Under mu.
func (b *core) tellHolders(on bool, tell func(*core, int)) {
	n := 1
	if !on {
		n = -1
	}
	b.holders = slices.DeleteFunc(b.holders, func(h weak.Pointer[core]) bool {
		p := h.Value()
		if p != nil {
			tell(p, n)
		}
		return p == nil // the program dropped the container
	})
}

// scrolls reports whether the control, as a page, scrolls itself (buildPage):
// what stretches of itself (setFills), and a Custom control, whose element is
// opaque, as a ui.List in it would be laid out unbounded; a box, a group box or
// a card do while something they hold that shows does. Under mu.
func (b *core) scrolls() bool { return b.viewport || b.fills && !b.fillsAsHeld }

// scrollsNow tells the containers holding the control that it scrolls itself,
// or no more, where it did not as was says. Under mu.
func (b *core) scrollsNow(was bool) {
	if on := b.scrolls(); on != was && !b.hidden { // a hidden list asks for nothing
		b.tellHolders(on, (*core).heldViewport)
	}
}

// heldViewport tells a container that n more of what it holds scroll
// themselves, or fewer. Under mu.
func (b *core) heldViewport(n int) {
	b.viewports += n
	if on := b.viewports > 0; b.viewsAsHeld && on != b.viewport {
		was := b.scrolls()
		b.viewport = on
		b.changed()
		b.scrollsNow(was)
	}
}

// setHidden is SetVisible's. Under mu.
func (b *core) setHidden(v bool) {
	if b.hidden == v {
		return
	}
	b.hidden = v
	if b.scrolls() {
		b.tellHolders(!v, (*core).heldViewport)
	}
}

func (b *BoxWidget) add(it boxItem) {
	id := it.w.base().id
	if _, ok := b.in[id]; ok {
		return
	}
	if b.in == nil {
		b.in = map[int]boxItem{}
	}
	b.in[id] = it
	b.items = append(b.items, it)
	adopt(&b.core, it.w)
}

// Remove takes w out of the box.
func (b *BoxWidget) Remove(w Control) *BoxWidget {
	b.change(func() {
		id := w.base().id
		if _, ok := b.in[id]; !ok {
			return
		}
		delete(b.in, id)
		b.items = slices.DeleteFunc(b.items, func(it boxItem) bool { return it.w.base().id == id })
		b.repacks++
		orphan(&b.core, w)
	})
	return b
}

// Clear takes every widget out of the box.
func (b *BoxWidget) Clear() *BoxWidget {
	b.change(func() {
		for _, it := range b.items {
			orphan(&b.core, it.w)
		}
		b.items, b.in = nil, nil
		b.repacks++
	})
	return b
}

// boxRow is a row of a box: a widget, or the free room between those at the
// start and those at the end, for the zero boxRow.
//
// A row is keyed by its widget and says nothing else of how it is packed, which
// a binding reads (grows): a widget packed anew keeps its element, with all
// that ui keeps of it. Only coming to sit in a room of its own (expand without
// fill), or leaving it, makes the row anew, as an element cannot change the one
// it is in; the widget then keeps what it does across any move (keep).
type boxRow struct {
	w    *Control
	room bool
}

func (r boxRow) id() int {
	if r.w == nil {
		return 0
	}
	return (*r.w).base().id
}

// laidOut returns the rows as they stand in the box, from its start. Under mu.
func (b *BoxWidget) laidOut() []boxRow {
	rows := make([]boxRow, 0, len(b.items)+1)
	ends, grows := 0, false
	for _, it := range b.items {
		if it.end && !b.buttons {
			ends++
			continue
		}
		rows = append(rows, boxRow{it.w.base().boxed(it.w), it.expand && !it.fill})
		grows = grows || it.expand
	}
	if ends == 0 {
		return rows
	}
	if !grows {
		rows = append(rows, boxRow{})
	}
	for _, it := range slices.Backward(b.items) {
		if it.end {
			rows = append(rows, boxRow{it.w.base().boxed(it.w), it.expand && !it.fill})
		}
	}
	return rows
}

func (b *BoxWidget) build(c *ui.Context) ui.Element {
	line := ui.Row
	if b.dir == vertical {
		line = ui.Column
	}
	repacks := ui.NewMemo(read(&b.core, func() int { return b.repacks }))
	items := func() {
		ui.For(read(&b.core, b.laidOut), boxRow.id, func(r boxRow) { b.row(r, repacks) })
	}
	return line().BaseStyle(b.baseStyle(), style.Gap(b.spacing)).Children(func() {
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

func (b *BoxWidget) row(r boxRow, repacks *ui.Memo[int]) {
	switch {
	case r.w == nil:
		ui.Spacer()
	case !r.room:
		render(*r.w, b.dir, ui.NewMemo(func() grow {
			repacks.Get()
			mu.Lock()
			defer mu.Unlock()
			if it := b.in[r.id()]; it.expand && it.fill {
				return always
			}
			return asStyled
		}).Get)
	default:
		// The room is a box of the box's own direction, so that what it holds
		// stretches across the box, not along it.
		in := (*r.w).base()
		line := ui.Column
		if b.dir == horizontal {
			line = ui.Row
		}
		room := line()
		room.Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center),
			style.Dynamic(read(in, in.stretch)))
		room.Hidden(read(in, func() bool { return in.hidden })) // a hidden widget takes no room
		room.Children(func() {
			if b.dir == horizontal {
				render(*r.w, b.dir, func() grow { return never }) // it keeps its width, centred in the room
			} else {
				render(*r.w, b.dir, nil)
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
