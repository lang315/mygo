package widget

import "github.com/egoist/mygo/ui"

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
