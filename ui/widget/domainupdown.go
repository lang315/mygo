package widget

import (
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DomainUpDownWidget chooses one of a list of texts with a pair of arrows,
// as WinForms' DomainUpDown does: Up goes to the item before, Down to the
// next one, and with Wrap the ends lead to each other. The arrows are a
// stepper to assistive technology, whose value is the item, in one box
// with the text, as NumericUpDown's.
type DomainUpDownWidget struct {
	common[DomainUpDownWidget]
	items []string
	wrap  bool
	// pos is the stepper's value: n-1-index, so that Up, which raises it,
	// goes to the item before. With Wrap it may be -1 or n for a moment,
	// the step past an end, which the next commit turns into the other end.
	pos      mirror[float64]
	onChange func()
}

// DomainUpDown makes a chooser of items, at the first.
func DomainUpDown(items ...string) *DomainUpDownWidget {
	d := &DomainUpDownWidget{items: slices.Clone(items)}
	d.setIndex(0)
	d.init(d)
	d.control = true // as high as a TextBox
	return d
}

// setIndex selects item i, clamped; -1 where there are no items. Under mu.
func (d *DomainUpDownWidget) setIndex(i int) {
	n := len(d.items)
	if n == 0 {
		d.pos.set(0)
		return
	}
	d.pos.set(float64(n - 1 - min(max(i, 0), n-1)))
}

// index returns the selected item's index, -1 for none. Under mu.
func (d *DomainUpDownWidget) index() int {
	n := len(d.items)
	if n == 0 {
		return -1
	}
	return n - 1 - int(math.Round(min(max(d.pos.value, 0), float64(n-1))))
}

// wrapped turns a step past an end into the other end, and keeps any other
// value in range. Under mu.
func (d *DomainUpDownWidget) wrapped(s float64) float64 {
	n := float64(len(d.items))
	switch {
	case d.wrap && s < 0:
		return n - 1
	case d.wrap && s > n-1:
		return 0
	}
	return min(max(s, 0), max(n-1, 0))
}

// SelectedIndex returns the index of the selected item, -1 where there are
// no items; SelectedItem its text, "" for none.
func (d *DomainUpDownWidget) SelectedIndex() int {
	mu.Lock()
	defer mu.Unlock()
	return d.index()
}

func (d *DomainUpDownWidget) SelectedItem() string {
	mu.Lock()
	defer mu.Unlock()
	if i := d.index(); i >= 0 {
		return d.items[i]
	}
	return ""
}

// SetSelectedIndex selects item i, or the nearest end if i is out of range,
// without running OnChange.
func (d *DomainUpDownWidget) SetSelectedIndex(i int) *DomainUpDownWidget {
	d.change(func() { d.setIndex(i) })
	return d
}

// SetSelectedItem selects the item with this text, without running
// OnChange. A text that is not an item changes nothing.
func (d *DomainUpDownWidget) SetSelectedItem(s string) *DomainUpDownWidget {
	d.change(func() {
		if i := slices.Index(d.items, s); i >= 0 {
			d.setIndex(i)
		}
	})
	return d
}

// SetItems replaces the items. The selection stays at its index if the item
// there is the same, else it follows the selected item if that is among
// them, else the first is selected.
func (d *DomainUpDownWidget) SetItems(items ...string) *DomainUpDownWidget {
	d.change(func() {
		i, cur := d.index(), ""
		if i >= 0 {
			cur = d.items[i]
		}
		d.items = slices.Clone(items)
		if i >= 0 && i < len(d.items) && d.items[i] == cur {
			d.setIndex(i) // the item at its index is the same
			return
		}
		d.setIndex(max(slices.Index(d.items, cur), 0))
	})
	return d
}

// SetWrap makes Up at the first item lead to the last, and Down at the last
// to the first.
func (d *DomainUpDownWidget) SetWrap(wrap bool) *DomainUpDownWidget {
	d.change(func() { d.wrap = wrap })
	return d
}

// OnChange runs fn, on the event goroutine, after the user chose another
// item. A setter does not run it.
func (d *DomainUpDownWidget) OnChange(fn func()) *DomainUpDownWidget {
	d.change(func() { d.onChange = fn })
	return d
}

// lohi returns the stepper's ends, as the fork's ui.Stepper had them: with
// Wrap one step past each, which wrapped turns into the other end. Under mu.
func (d *DomainUpDownWidget) lohi() [2]float64 {
	n := float64(len(d.items))
	if d.wrap {
		return [2]float64{-1, n}
	}
	return [2]float64{0, max(n-1, 0)}
}

// item returns the selected item's text, "" for none. Under mu.
func (d *DomainUpDownWidget) item() string {
	if i := d.index(); i >= 0 {
		return d.items[i]
	}
	return ""
}

func (d *DomainUpDownWidget) build(c *ui.Context) ui.Element {
	p := d.pos.signal(&d.core, "pos")
	win := windowOf(c)
	item := read(&d.core, d.item)
	changed := d.edited(p)
	// move steps from the value of now, as a setter left it, to to's.
	move := func(to func(pos float64) float64) {
		win.catchUp()
		var next float64
		var ok bool
		locked(func() {
			if ok = len(d.items) > 0; ok {
				next = d.wrapped(to(p.Peek()))
			}
		})
		if ok && next != p.Peek() {
			p.Set(next)
			changed()
		}
	}
	// The arrows are off without items alone: at an end without Wrap they
	// still light under the pointer, as the fork's, and step nowhere.
	none := read(&d.core, func() bool { return len(d.items) == 0 })
	// One box of the field and the arrows, both as high as the taller: square
	// where they meet, and the field's end side is the line between them.
	return ui.Row().Style(style.Align(style.Stretch)).Children(func() {
		field := ui.Row().Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			r := t.Radius
			return style.Of(style.Grow(1), style.MinWidth(t.Space(20)), style.MinHeight(28), style.Align(style.Center),
				style.Padding(t.Space(1.5), t.Space(2)), style.BorderWidth(1), style.Radius(r, 0, 0, r),
				style.Background(t.Surface), style.BorderColor(t.Border))
		}))
		fieldLook(c, field, true)
		d.skinField(c, field)
		field.Children(func() { ui.Text(item).Style(style.SingleLine(true)) })
		var stepper ui.Element
		stepper = ui.Column().Role(ui.RoleStepper).Value(item).Focusable().Disabled(none)
		stepper.Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			r := t.Radius
			return style.Of(style.Width(t.Space(5)), style.NoShrink(true), style.BorderWidth(1, 1, 1, 0), style.Radius(0, r, r, 0), style.Overflow(style.Clip),
				style.Background(t.Surface), style.BorderColor(t.Border))
		}))
		fieldLook(c, stepper, true)
		// The range of ui.Stepper's, with the position: Range's ends are set
		// as it is called, so it is called again as they change.
		lohi := read(&d.core, d.lohi)
		ui.Watch(func() [3]float64 { r := lohi(); return [3]float64{r[0], r[1], p.Get()} },
			func(r, _ [3]float64) { stepper.Range(r[0], r[1], r[2]) })
		stepper.Step(1)
		d.takesFocus(stepper)
		// The keys of ui.Stepper's, which the fork's was: Up raises the
		// position, the item before.
		stepper.OnKey(func(k ui.KeyEvent) bool {
			if k.Mods != 0 {
				return false
			}
			switch k.Key {
			case ui.KeyUp, ui.KeyRight:
				move(func(pos float64) float64 { return pos + 1 })
			case ui.KeyDown, ui.KeyLeft:
				move(func(pos float64) float64 { return pos - 1 })
			case ui.KeyHome: // the stepper's low end: with Wrap one past it, the first item
				move(func(float64) float64 { return d.lohi()[0] })
			case ui.KeyEnd:
				move(func(float64) float64 { return d.lohi()[1] })
			default:
				return false
			}
			return true
		})
		stepper.Children(func() {
			for _, by := range []float64{1, -1} { // the up arrow over the down one
				label := map[bool]string{true: "Increment", false: "Decrement"}[by > 0]
				spinArrow(c, by > 0, none, func() string { return label },
					func() { move(func(pos float64) float64 { return pos + by }) }, func() { stepper.Focus() }).
					Style(style.Dynamic(func() style.Attr { return style.Hover(style.Background(c.Theme().SurfaceHover)) })).
					AccessHidden(true) // the stepper's, which steps: no buttons of their own, as ui.Stepper's
			}
		})
	})
}

// edited returns what commits the position the user stepped p to: it runs
// OnChange and the binding's write of the item, on the event goroutine, when
// the item changed.
func (d *DomainUpDownWidget) edited(p *ui.Signal[float64]) func() {
	return func() {
		var (
			item    string
			h       func()
			write   func(any)
			changed bool
		)
		locked(func() {
			old := d.index()
			if d.pos.commit(&d.core, p) && d.index() != old {
				changed, item, h, write = true, d.item(), d.onChange, d.bound.write
			}
		})
		if changed {
			Post(func() {
				if h != nil {
					h()
				}
				if write != nil {
					write(item)
				}
			})
		}
	}
}

func (d *DomainUpDownWidget) bindValue() string  { return d.SelectedItem() }
func (d *DomainUpDownWidget) bindApply(v string) { d.SetSelectedItem(v) }
