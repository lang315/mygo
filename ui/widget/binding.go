package widget

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// binding is what a control keeps of its binding, under mu.
type binding struct {
	write  func(v any) // gives the source the value the user entered, a T
	reload func()      // gives the source's value to the control
	value  func() any  // if set, the value write gets, under mu: a control of several values gives them all
}

// edited returns ui's OnChange callback for m, a control's value, edited in s:
// it commits what the user entered, and runs *h, the control's OnChange of the
// moment, then the binding's write of that value, on the event goroutine. The
// value is taken as it is committed, under mu, so a setter that runs after it,
// in h or on another goroutine, is not what the source gets.
func edited[T comparable](b *core, m *mirror[T], s *ui.Signal[T], h *func()) func() {
	return func() {
		var (
			v       any
			fn      func()
			write   func(any)
			changed bool
		)
		locked(func() {
			if changed = m.commit(b, s); changed {
				v, fn, write = m.value, *h, b.bound.write // the binding of the moment of the edit
				if b.bound.value != nil {
					v = b.bound.value()
				}
			}
		})
		if changed && (fn != nil || write != nil) {
			Post(func() {
				if fn != nil {
					fn()
				}
				if write != nil {
					write(v)
				}
			})
		}
	}
}

// pressed returns ui's OnPress callback for an element that chooses a value: ui
// tells no change when the user presses what the window showed as chosen, which
// a setter may have changed since, so the window takes that first.
func pressed(c *ui.Context) func(down bool) {
	win := windowOf(c)
	return func(bool) { win.catchUp() }
}

// toggled is edited for a value the user turns on or off. A click turns the
// value of now: when a setter ran while ui handled the click, s went from the
// value before it to the setter's, and goes to the other.
func toggled(b *core, m *mirror[bool], s *ui.Signal[bool], h *func()) func() {
	commit := edited(b, m, s, h)
	return func() {
		mu.Lock()
		v := m.value
		mu.Unlock()
		if s.Peek() == v {
			s.Set(!v)
		}
		commit()
	}
}

// Bind binds c to a value kept elsewhere, as a config is, and returns c.
// The control takes get()'s value at once, and after each edit of the
// user, get's counterpart set runs with the new value on the event
// goroutine, after the control's own OnChange (Bind does not replace it)
// and off the package's lock, so set may call the control's getters.
//
// A program setter (SetText, SetChecked, SetValue) does not call set: the
// program knows the value it gave. Nor does Reload, nor a value the control
// takes from get that is not the control's to keep: a ComboBox with no
// option of that value stays empty, as SetValue leaves it, and a
// NumericUpDown clamps it to its range; neither is written back. Binding a
// control again replaces its binding.
//
//	widget.Bind(name, func() string { return config.Get("name") }, func(v string) { config.Set("name", v) })
func Bind[C Bindable[T], T comparable](c C, get func() T, set func(T)) C {
	reload := func() { c.bindApply(get()) }
	c.base().change(func() {
		c.base().bound = binding{write: func(v any) { set(v.(T)) }, reload: reload}
	})
	reload()
	return c
}

// Reload gives c the value of its binding's source again, as Bind did, for
// a source that changed elsewhere. It does nothing for a control that is
// not bound, and does not call set.
func Reload(c Control) {
	mu.Lock()
	reload := c.base().bound.reload
	mu.Unlock()
	if reload != nil {
		reload()
	}
}

func (e *TextBoxWidget) bindValue() string  { return e.Text() }
func (e *TextBoxWidget) bindApply(v string) { e.SetText(v) }

func (v *MultilineTextBoxWidget) bindValue() string  { return v.Text() }
func (v *MultilineTextBoxWidget) bindApply(s string) { v.SetText(s) }

func (b *CheckBoxWidget) bindValue() bool  { return b.Checked() }
func (b *CheckBoxWidget) bindApply(v bool) { b.SetChecked(v) }

// BindBool binds a ComboBox to a bool the source keeps, as a setting shown
// as "Yes" and "No": the combo gets the two options, yes first (SetOptions
// replaces the ones it had outside sections), and is on yes while get
// returns true. Their values must differ. set gets true after the user
// chooses yes, and false after no, with Bind's rules: the choice is taken as
// it is made, a program setter and Reload do not call set, and the last
// binding wins. The combo is made a plain choice, not Editable, since it
// holds a bool; if it is made Editable after, or has options in sections,
// set is called only for yes and no, never for other text or options.
//
//	widget.BindBool(combo, widget.Option{Value: "1", Text: "Có"}, widget.Option{Value: "0", Text: "Không"},
//		func() bool { return config.Bool("sync") }, func(v bool) { config.SetBool("sync", v) })
func BindBool(c *ComboBoxWidget, yes, no Option, get func() bool, set func(bool)) *ComboBoxWidget {
	c.change(func() { c.editable, c.bindsText = false, false })
	c.SetOptions(yes, no)
	return Bind(c, func() string {
		if get() {
			return yes.Value
		}
		return no.Value
	}, func(v string) {
		switch v {
		case yes.Value:
			set(true)
		case no.Value:
			set(false)
		}
	})
}

func (c *ComboBoxWidget) bindValue() string {
	mu.Lock()
	defer mu.Unlock()
	return c.boundValue()
}

func (c *ComboBoxWidget) bindApply(v string) {
	mu.Lock()
	text := c.editable && c.bindsText
	mu.Unlock()
	if text {
		c.SetText(v)
		return
	}
	c.SetValue(v)
}

// BindValues is Bind for a CheckBoxGroup, whose checked values the source
// keeps: the group checks get()'s values at once, and after the user checks
// or unchecks a box, set gets the checked values in option order, as they
// are at that click. A value of get's that is no option's is ignored, as
// SetValues ignores it, and is absent from the next set. Bind's rules hold:
// set runs after OnChange, off the lock; a program setter and Reload do not
// call set; binding again replaces the binding.
func BindValues(c *CheckBoxGroupWidget, get func() []string, set func([]string)) *CheckBoxGroupWidget {
	reload := func() { c.SetValues(get()...) }
	c.change(func() {
		c.bound = binding{write: func(v any) { set(v.([]string)) }, reload: reload, value: func() any { return c.values() }}
	})
	reload()
	return c
}

// BindInt is Bind for a NumericUpDown whose value the source keeps as an
// int: the control's value is rounded to the nearest int for set.
func BindInt(c *NumericUpDownWidget, get func() int, set func(int)) *NumericUpDownWidget {
	return Bind(c, func() float64 { return float64(get()) }, func(v float64) { set(int(math.Round(v))) })
}

// BindRange is Bind for a RangeSpin, whose two numbers the source keeps:
// after the user edits either, set gets both, as they are at that edit. Bind's
// rules hold: set runs after OnChange, off the lock; a program setter and
// Reload do not call set; binding again replaces the binding. As with a
// NumericUpDown, get's numbers are clamped to their ranges, and a clamped
// number is not written back.
func BindRange(c *RangeSpinWidget, get func() (lo, hi float64), set func(lo, hi float64)) *RangeSpinWidget {
	reload := func() {
		lo, hi := get()
		c.lo.bindApply(lo)
		c.hi.bindApply(hi)
	}
	b := binding{
		write:  func(v any) { r := v.([2]float64); set(r[0], r[1]) },
		reload: reload,
		value:  func() any { return [2]float64{c.lo.value.value, c.hi.value.value} },
	}
	c.change(func() { c.bound, c.lo.bound, c.hi.bound = b, b, b })
	reload()
	return c
}

func (s *NumericUpDownWidget) bindValue() float64 { return s.Value() }
func (s *NumericUpDownWidget) bindApply(v float64) {
	s.SetValue(min(max(v, s.min), s.max))
}

// BindTokens is Bind for a TokenEdit, whose tokens the source keeps.
//
// The field takes get()'s tokens at once, as SetTokens does: trimmed, blanks
// and repeats left out. After each change of the user (Enter, a comma, a
// pick, Backspace, a remove button, a paste of lines), set gets the tokens in
// order, as they are after that change, in a slice of its own. Bind's rules
// hold: set runs after OnChange, off the lock; a program setter and Reload do
// not call set; binding again replaces the binding. With SetSuggestionsOnly,
// an entry the field refuses changes nothing and calls no set.
//
//	widget.BindTokens(te, func() []string { return cfg.Tags }, func(v []string) { cfg.Tags = v; cfg.Save() })
func BindTokens(c *TokenEditWidget, get func() []string, set func([]string)) *TokenEditWidget {
	reload := func() { c.SetTokens(get()...) }
	c.change(func() {
		c.bound = binding{write: func(v any) { set(v.([]string)) }, reload: reload}
	})
	reload()
	return c
}
