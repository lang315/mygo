//go:build widget_unported

package widget

// TEMPORARY: goes back into binding.go as tokenedit.go is ported.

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
