package widget

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// formShortcut is a Form.Shortcut.
type formShortcut struct {
	mods ui.Modifiers
	key  ui.Key
	fn   func()
}

// Shortcut runs fn, on the event goroutine, when the user presses key with
// exactly mods, whichever control has the keyboard focus, unless that
// control takes the key itself: a focused button takes Enter and Space, a
// check box Space, an open drop-down Escape and the arrows, a text field
// what it types. The same mods and key again replace the handler; a nil fn
// removes it. A form behind a modal dialog gets no shortcuts, and a key
// of the menu strip's accelerators goes to the menu.
func (w *Form) Shortcut(mods ui.Modifiers, key ui.Key, fn func()) *Form {
	w.change(func() {
		for i, s := range w.shortcuts {
			if s.mods == mods && s.key == key {
				if fn == nil {
					w.shortcuts = append(w.shortcuts[:i:i], w.shortcuts[i+1:]...)
				} else {
					w.shortcuts[i].fn = fn
				}
				return
			}
		}
		if fn != nil {
			w.shortcuts = append(w.shortcuts, formShortcut{mods, key, fn})
		}
	})
	return w
}

// SetAcceptButton makes Enter click b, from wherever the focus is, as
// WinForms' AcceptButton: unless the control with the focus takes Enter
// (another button, a multiline text box, a text box with OnEnter, which runs
// instead). A disabled or hidden b gets no Enter. nil clears it.
func (w *Form) SetAcceptButton(b *ButtonWidget) *Form {
	w.change(func() { w.accept = b })
	return w
}

// SetCancelButton makes Escape click b, as WinForms' CancelButton: after an
// open drop-down took the key, and instead of a dialog's request to close
// (OnClose is not asked), so b's OnClick decides: one that does not close
// leaves the dialog open. A disabled or hidden b, or none, leaves Escape as
// it is. nil clears it.
func (w *Form) SetCancelButton(b *ButtonWidget) *Form {
	w.change(func() { w.cancel = b })
	return w
}

// canClick reports whether b may get the form's Enter or Escape in window win:
// it is enabled and shown there, which leaves out one in a hidden or disabled
// container, and one of another form. It runs on the window's thread.
func (b *ButtonWidget) canClick(win *window) bool {
	if b == nil {
		return false
	}
	mu.Lock()
	p := b.views[win.c]
	mu.Unlock()
	return p != nil && slices.ContainsFunc(p.at, ui.Element.Available)
}

// formKeys binds the keys of the form's default buttons, then its shortcuts,
// which win as the later ones, and post their handlers.
func (w *Form) formKeys(win *window) {
	for _, k := range []struct {
		key ui.Key
		b   **ButtonWidget
	}{{ui.KeyEnter, &w.accept}, {ui.KeyEscape, &w.cancel}} {
		when, act := defaultKey(win, k.key, k.b)
		ui.ShortcutWhen(0, k.key, when, act)
	}
	type chord struct {
		mods ui.Modifiers
		key  ui.Key
	}
	ui.For(read(&w.core, func() []chord {
		keys := make([]chord, len(w.shortcuts))
		for i, s := range w.shortcuts {
			keys[i] = chord{s.mods, s.key}
		}
		return keys
	}), func(k chord) chord { return k }, func(k chord) {
		ui.Shortcut(k.mods, k.key, func() {
			mu.Lock()
			fn := w.shortcut(k.mods, k.key)
			mu.Unlock()
			if fn != nil {
				Post(fn)
			}
		})
	})
}

// defaultKey returns when the key of a default button, *b, is the button's in
// win, and what it does then. Each reads the button once: a setter on another
// goroutine may take it away between the two.
func defaultKey(win *window, key ui.Key, b **ButtonWidget) (when func() bool, act func()) {
	button := func() *ButtonWidget { mu.Lock(); defer mu.Unlock(); return *b }
	return func() bool { return !win.takenKey(key, false) && button().canClick(win) }, func() {
		if b := button(); b != nil {
			b.onClicked()
		}
	}
}

// shortcut returns the handler of the form's Shortcut with mods and key, nil
// for none. Under mu.
func (w *Form) shortcut(mods ui.Modifiers, key ui.Key) func() {
	for _, s := range w.shortcuts {
		if s.mods == mods && s.key == key {
			return s.fn
		}
	}
	return nil
}

// takenKey reports whether a wizard of the window takes key, Enter or Escape,
// before the form's buttons, and with act, posts what it does with it. It
// runs on the window's thread.
func (w *window) takenKey(key ui.Key, act bool) bool {
	for _, f := range w.keyed {
		if (*f)(key, act) {
			return true
		}
	}
	return false
}
