package widget

import (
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
	// sets counts the setters' calls: one that gives back the value from before
	// the user's edit, which no window took yet, is news to the window.
	sets uint32
}

// set changes the value. Under mu.
func (m *mirror[T]) set(v T) {
	m.value = v
	m.sets++
}

// signal returns the signal the elements of b, being built in the current
// window, edit as m, part naming it among the widget's values. It is the same
// signal each time the widget shows in that window, so that a text input made
// anew goes on with the caret, the selection and the history of edits of the
// one before (ui.FocusPlace carries them only to an input editing the same
// signal), also in the window it moves to, and the window forgets it as it
// closes: what was typed, as a password, does not outlive it. It holds no lock,
// as a build.
func (m *mirror[T]) signal(b *core, part string) *ui.Signal[T] {
	s, _ := m.signalUser(b, part)
	return s
}

// signalUser is signal, with a check, for a Watch of the signal, of whether
// the change it just took is the user's: not while a setter's value is on its
// way to it, which follows. A setter's value coming back is the user's too, to
// that check, and commit finds it changes nothing. For values ui edits
// without an OnChange, as a popover's open state. The check runs under mu.
func (m *mirror[T]) signalUser(b *core, part string) (*ui.Signal[T], func() bool) {
	win := windowOf(ui.Current())
	type now struct {
		value T
		sets  uint32
	}
	cur := read(b, func() now { return now{m.value, m.sets} })
	var s *ui.Signal[T]
	if !win.measuring {
		s, _ = win.claim(b, "value:"+part).(*ui.Signal[T])
	}
	if s == nil {
		mu.Lock()
		v := m.value
		mu.Unlock()
		s = ui.NewSignal(v)
	}
	if !win.measuring {
		win.hold(b, "value:"+part, s)
	}
	// The first apply sets what the window kept to the value of now, which a
	// setter changed meanwhile. applied counts the setters whose value s took,
	// also one it held already, which changes nothing in s.
	var applied uint32
	ui.Watch(cur, func(v, _ now) {
		applied = v.sets
		s.Set(v.value)
	})
	return s, func() bool { return m.sets == applied }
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
