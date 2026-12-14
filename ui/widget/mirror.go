package widget

import (
	"weak"

	"github.com/egoist/mygo/ui"
)

// mirror is a value the user edits in a widget. value is the widget's, under
// mu, for getters and setters; each window that shows the widget has a signal
// of its own that its elements edit (signal), which follows value, and which
// the window's OnChange of the user's edits gives back (commit). Nothing else
// writes value from the signal: an app's setter and the user's edit never feed
// each other.
type mirror[T comparable] struct {
	value T
}

// set changes the value. Under mu.
func (m *mirror[T]) set(v T) { m.value = v }

// signal returns the signal the elements of b, being built in the current
// window, edit as m, part naming it among the widget's values. It is the same
// signal each time the widget shows in that window, so that a text input made
// anew goes on with the caret, the selection and the history of edits of the
// one before (ui.FocusPlace carries them only to an input editing the same
// signal), and the window forgets it as it closes: what was typed, as a
// password, does not outlive it. It holds no lock, as a build.
func (m *mirror[T]) signal(b *core, part string) *ui.Signal[T] {
	win := windowOf(ui.Current())
	cur := read(b, func() T { return m.value })
	var s *ui.Signal[T]
	key := keptKey{"value:" + part, weak.Make(win)}
	if k := b.kept[key]; k != nil && !win.measuring {
		s = k.v.(*ui.Signal[T])
	} else {
		mu.Lock()
		v := m.value
		mu.Unlock()
		s = ui.NewSignal(v)
		if !win.measuring {
			if b.kept == nil {
				b.kept = map[keptKey]*kept{}
			}
			k := &kept{b, key, s}
			b.kept[key] = k
			win.keeps(k)
		}
	}
	// The first apply sets what the window kept to the value of now, which a
	// setter changed meanwhile.
	ui.Watch(cur, func(v, _ T) { s.Set(v) })
	return s
}

// commit takes what the user entered in s, in ui's OnChange, and reports
// whether it changed the value: the windows showing the widget follow. The edit
// started from what the setters before it gave (window.catchUp); it wins over
// one that runs while ui makes it. Under mu.
func (m *mirror[T]) commit(b *core, s *ui.Signal[T]) bool {
	v := s.Peek()
	if v == m.value {
		return false
	}
	m.value = v
	b.changed()
	return true
}
