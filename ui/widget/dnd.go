package widget

import (
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// dragDrop is what a control keeps of drag and drop, under mu.
type dragDrop struct {
	value    any // DragSource's
	hasValue bool
	data     func() transfer.Data // DragData's
	dataOpts []transfer.DragOptions
	dataGen  int // DragData's calls, for the elements to take its options again
	// targets are OnDrop's and OnDragOver's, in the order they were first
	// set: removed, a target stays, without handlers, as ui keeps what an
	// element takes.
	targets []*dropTarget
	files   func([]string)      // OnDropFiles's
	dropped func(transfer.Data) // OnDropData's
	formats []transfer.Format   // OnDropData's
	dropGen int                 // OnDropData's calls
}

// dropTarget is a drop or hover handler of a type: key says what it
// replaces, takes whether a value is of its type, register declares it on
// an element. drop and over are its handlers, nil for none.
type dropTarget struct {
	key      any
	takes    func(any) bool
	register func(b *core, e ui.Element)
	drop     func(v any)
	over     func(on bool, v any)
	hovering bool // over told the handler true last
	hv       any  // the value over it
}

// dndParts says what an element has of its control's drag and drop.
type dndParts struct {
	source, files, data bool
	dataGen, targets    int
}

// applyDnD declares on e, the element of b, the sources and targets of b it
// does not have yet, set by the setters: an app with none links nothing of
// drag and drop. Under no lock, in the scope of the element.
var applyDnD func(b *core, e ui.Element, has *dndParts)

// useDnD has the elements take drag and drop. Under mu.
func useDnD() { applyDnD = declareDnD }

func declareDnD(b *core, e ui.Element, has *dndParts) {
	mu.Lock()
	d := &b.dnd
	source := !has.source && d.hasValue
	data := d.data != nil && has.dataGen != d.dataGen
	opts := d.dataOpts
	has.dataGen = d.dataGen
	targets := d.targets[has.targets:]
	has.targets = len(d.targets)
	files := !has.files && d.files != nil
	dropped := !has.data && d.dropped != nil
	first := has.targets == len(targets) && len(targets) > 0
	mu.Unlock()
	if source {
		has.source = true
		e.DragFrom(func() any {
			mu.Lock()
			defer mu.Unlock()
			return d.value
		})
	}
	if data {
		e.DragDataFrom(func() transfer.Data {
			mu.Lock()
			fn := d.data
			mu.Unlock()
			if fn == nil {
				// shortcut: ui keeps a data source once set, so DragData(nil)
				// drags empty data; let ui take it back to drag nothing.
				return transfer.Data{}
			}
			return fn() // with no lock of ours held, so fn may read widgets
		}, opts...)
	}
	for _, t := range targets {
		t.register(b, e)
	}
	if first {
		// A hover ends as the control hides, or its element goes.
		ui.Watch(read(b, b.isHidden), func(hidden, _ bool) {
			if hidden {
				locked(d.endHovers)
			}
		})
		ui.OnCleanup(func() { locked(d.endHovers) })
	}
	if files {
		has.files = true
		ui.Watch(read(b, func() bool { return d.files != nil }), func(on, _ bool) {
			if !on {
				e.OnFileDrop(nil)
				return
			}
			e.OnFileDrop(func(paths []string) {
				mu.Lock()
				fn := d.files
				mu.Unlock()
				if fn != nil {
					Post(func() { fn(paths) })
				}
			})
		})
	}
	if dropped {
		has.data = true
		ui.Watch(read(b, func() int {
			if d.dropped == nil {
				return -1
			}
			return d.dropGen
		}), func(gen, _ int) {
			mu.Lock()
			formats := d.formats
			mu.Unlock()
			if gen < 0 {
				e.OnDataDrop(transfer.DropOptions{}, nil) // takes nothing
				return
			}
			e.OnDataDrop(transfer.DropOptions{Formats: formats}, func(drop transfer.Drop) {
				mu.Lock()
				fn := d.dropped
				mu.Unlock()
				if fn != nil {
					Post(func() { fn(drop.Data) })
				}
			})
		})
	}
}

// setTarget sets the handlers of the target of key, made by mk the first
// time. A hover showing goes to the new handler: the old one sees it end,
// the new one see it start. Under mu.
func (d *dragDrop) setTarget(key any, mk func() *dropTarget, drop func(any), over func(bool, any)) {
	var t *dropTarget
	for _, o := range d.targets {
		if o.key == key {
			t = o
		}
	}
	if t == nil {
		if drop == nil && over == nil {
			return
		}
		t = mk()
		d.targets = append(d.targets, t)
		useDnD()
	}
	if t.hovering && t.over != nil {
		old := t.over
		Post(func() { old(false, nil) })
	}
	t.drop, t.over = drop, over
	if t.hovering {
		t.hovering = over != nil
		if over != nil {
			v := t.hv
			Post(func() { over(true, v) })
		}
	}
}

// endHovers ends the hovers the control shows, as when it is hidden. Under
// mu.
func (d *dragDrop) endHovers() {
	for _, t := range d.targets {
		if t.hovering {
			t.hovering, t.hv = false, nil
			if over := t.over; over != nil {
				Post(func() { over(false, nil) })
			}
		}
	}
}

// hover tells t's handler that a value comes over the control, or leaves.
func (d *dragDrop) hover(t *dropTarget, on bool, v any) {
	mu.Lock()
	defer mu.Unlock()
	if t.over == nil || t.hovering == on {
		return
	}
	t.hovering, t.hv = on, v
	if !on {
		v = nil
	}
	over := t.over
	Post(func() { over(on, v) })
}

// dropped gives v, dropped on the control, to the first of its targets
// whose type it is, or to the innermost container around it with one: ui
// gives the drop to the control as it hovers or took it once.
func (b *core) dropped(v any) {
	mu.Lock()
	defer mu.Unlock()
	for c := b; c != nil; c = c.holder() {
		for _, t := range c.dnd.targets {
			if t.drop != nil && t.takes(v) {
				drop := t.drop
				Post(func() { drop(v) })
				return
			}
		}
	}
}

// holder returns the container holding the control, nil for none. Under mu.
func (b *core) holder() *core {
	for _, h := range b.holders {
		if p := h.Value(); p != nil {
			return p
		}
	}
	return nil
}

// target returns the target of a type T of value.
func target[T any](key any) func() *dropTarget {
	return func() *dropTarget {
		t := &dropTarget{key: key, takes: func(v any) bool { _, ok := v.(T); return ok }}
		t.register = func(b *core, e ui.Element) {
			// Both, whichever the control has: a hover alone takes the drop
			// too, for the container around it (dropped).
			e.OnDrop[T](func(v T, _ ui.Point) { b.dropped(v) })
			e.OnDragOver[T](func(v T, on bool) { b.dnd.hover(t, on, v) })
		}
		return t
	}
}

// DragSource makes the control the source of value, dragged within the
// window (a source hidden mid-drag cancels the drag silently): once the pointer pressing it moves a few DIPs, a copy of the
// control follows the pointer, and the OnDrop[T] target under it that takes
// value's type gets it when the pointer is released. A press that does not
// move still clicks, and a drag does not. nil stops it.
func (c *common[W]) DragSource(value any) *W {
	c.change(func() { c.dnd.value, c.dnd.hasValue = value, value != nil; useDnD() })
	return c.self
}

// DragData makes the control the source of a system drag: fn returns the
// data (text, files, URLs: package transfer) when the gesture starts, and
// other apps, or this window's OnDropData targets, can take it. fn runs on
// the main thread while the user's pointer waits, with no lock of the
// package held, so it may read widgets; it must be quick and must not wait
// for the event goroutine. nil stops it.
func (c *common[W]) DragData(fn func() transfer.Data, opts ...transfer.DragOptions) *W {
	if len(opts) > 1 {
		panic("widget: DragData takes at most one transfer.DragOptions")
	}
	c.change(func() {
		c.dnd.data, c.dnd.dataOpts = fn, opts
		c.dnd.dataGen++
		useDnD()
	})
	return c.self
}

type dropKey[T any] struct{}
type overKey[T any] struct{}

// OnDrop makes the control take values of type T dragged with DragSource
// within the window, and runs fn with the one dropped, on the event
// goroutine. A control takes several types with several OnDrop calls; a drop goes to the first registered one whose type matches, only. The
// innermost control under the pointer that takes the type gets it; values of
// other types do not drop. T is matched as a Go type assertion: for an
// interface T, a value whose pointer type has the methods does not match a
// value that is not a pointer, and OnDrop[any] takes everything. A nil fn removes the target.
// There is no WinForms AllowDrop: a control takes drops while it has a
// handler.
func OnDrop[T any](c Control, fn func(T)) {
	b := c.base()
	b.change(func() {
		var drop func(any)
		if fn != nil {
			drop = func(v any) { fn(v.(T)) }
		}
		b.dnd.setTarget(dropKey[T]{}, target[T](dropKey[T]{}), drop, nil)
	})
}

// OnDragOver runs fn, on the event goroutine, when a value of type T
// dragged with DragSource comes over the control or something inside it
// (over true, with the value) and when it leaves, is dropped, the drag is
// cancelled, or the control is hidden or its handler replaced (over false,
// with the zero value): for highlighting while a value is over. It does not
// make the control take the value, so a drop on it falls to the innermost
// control around with an OnDrop of the type, as under a drop zone with a
// highlighted child. The end of the hover always comes before OnDrop's
// handler. A nil fn removes it.
func OnDragOver[T any](c Control, fn func(over bool, v T)) {
	b := c.base()
	b.change(func() {
		var over func(bool, any)
		if fn != nil {
			over = func(on bool, v any) {
				var x T
				if on {
					x = v.(T)
				}
				fn(on, x)
			}
		}
		b.dnd.setTarget(overKey[T]{}, target[T](overKey[T]{}), nil, over)
	})
}

// OnDropData makes the control take drops of data in one of formats (text,
// files, ...: package transfer) from other apps or from DragData, and runs
// fn with the data, which can be read later, on the event goroutine. A nil
// fn removes it.
func (c *common[W]) OnDropData(formats []transfer.Format, fn func(transfer.Data)) *W {
	c.change(func() {
		c.dnd.dropped, c.dnd.formats = fn, formats
		c.dnd.dropGen++
		useDnD()
	})
	return c.self
}

// OnDropFiles runs fn with the paths of the files dropped on the control from
// the system's file manager, on the event goroutine. A nil fn removes it.
func (c *common[W]) OnDropFiles(fn func(paths []string)) *W {
	c.change(func() { c.dnd.files = fn; useDnD() })
	return c.self
}
