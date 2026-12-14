//go:build widget_unported

package widget

import "github.com/egoist/mygo/internal/l10n"

// InputString asks for a line of text, label above an entry holding value,
// and returns it with ok true for OK or Enter.
func InputString(parent *Form, kind Kind, title, label, value string) (s string, ok bool) {
	e := TextBox().SetText(value).Focus()
	n := message(parent, kind, 0, title, label, e, func(_ *ButtonWidget, choose func()) { e.OnEnter(choose) }, l10n.Cancel(), l10n.Ok())
	return e.Text(), n == 1
}

// InputInt asks for a whole number from min to max, stepping by step,
// starting at value.
func InputInt(parent *Form, kind Kind, title, label string, min, max, step, value int) (n int, ok bool) {
	s := NumericUpDown(float64(min), float64(max), float64(step)).SetValue(float64(value)).Focus()
	i := message(parent, kind, 0, title, label, s, func(_ *ButtonWidget, choose func()) { s.OnEnter(choose) }, l10n.Cancel(), l10n.Ok())
	return s.Int(), i == 1
}

// InputSelect asks to choose one of opts and returns its Value. OK stays
// disabled until a choice is made. Its dialog fits its content, no lower
// than 240 DIPs: the open list is drawn inside the window.
func InputSelect(parent *Form, kind Kind, title, label string, opts ...Option) (value string, ok bool) {
	c := ComboBox(opts...)
	n := message(parent, kind, 240, title, label, c, func(okButton *ButtonWidget, _ func()) {
		okButton.SetDisabled(true)
		c.OnChange(func() { okButton.SetDisabled(c.Value() == "") })
	}, l10n.Cancel(), l10n.Ok())
	return c.Value(), n == 1
}
