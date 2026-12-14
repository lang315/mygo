//go:build widget_unported

package widget

import "math"

// TEMPORARY: goes back into binding.go as choices.go and tokenedit.go are ported.

// BindInt is Bind for a NumericUpDown whose value the source keeps as an
// int: the control's value is rounded to the nearest int for set.
func BindInt(c *NumericUpDownWidget, get func() int, set func(int)) *NumericUpDownWidget {
	return Bind(c, func() float64 { return float64(get()) }, func(v float64) { set(int(math.Round(v))) })
}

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

func (c *ComboBoxWidget) bindValue() string {
	mu.Lock()
	defer mu.Unlock()
	if c.editable && c.bindsText {
		return c.text.value
	}
	o, _ := c.chosen()
	return o.Value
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

func (s *NumericUpDownWidget) bindValue() float64 { return s.Value() }
func (s *NumericUpDownWidget) bindApply(v float64) {
	s.SetValue(min(max(v, s.min), s.max))
}
