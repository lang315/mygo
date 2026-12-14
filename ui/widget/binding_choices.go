//go:build widget_unported

package widget

import "math"

// TEMPORARY: goes back into binding.go as choices.go and tokenedit.go are ported.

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

func (s *NumericUpDownWidget) bindValue() float64 { return s.Value() }
func (s *NumericUpDownWidget) bindApply(v float64) {
	s.SetValue(min(max(v, s.min), s.max))
}
