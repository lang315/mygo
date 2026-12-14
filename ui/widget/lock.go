package widget

import (
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
)

// mu guards the state of every widget of the package: setters hold it while
// they change a widget, and the bindings of the windows showing it while
// they read it. No ui call is made under it, but by the build of a Custom:
// a binding that runs at once would take it again.
//
// shortcut: one lock for all windows, as contention is UI-scale; split it
// per window if a profile shows waits.
var mu sync.Mutex

var lastID atomic.Int64

// newID returns a widget id, unique in the process.
func newID() int { return int(lastID.Add(1)) }

// window is a window with views of the package in it. Its signals are
// written on its thread alone.
type window struct {
	views int
	skin  *ui.Signal[int] // moves as the skin changes: the looks read it
	state *ui.Signal[int] // moves at a change that is no widget's (Change)
}

// windows are the windows with views of the package, by their Context.
// Under mu.
var windows = map[*ui.Context]*window{}

// enterWindow counts a view of the package in c, until its scope goes, and
// returns its window.
func enterWindow(c *ui.Context) *window {
	mu.Lock()
	w := windows[c]
	if w == nil {
		w = &window{skin: ui.NewSignal(0), state: ui.NewSignal(0)}
		windows[c] = w
	}
	w.views++
	first := w.views == 1
	mu.Unlock()
	ui.OnCleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		if w.views--; w.views == 0 {
			delete(windows, c)
		}
	})
	if first {
		followSkin(c, w)
	}
	return w
}

// windowOf returns the window of c, which a view of the package entered.
func windowOf(c *ui.Context) *window {
	mu.Lock()
	defer mu.Unlock()
	return windows[c]
}

// tellWindows runs fn for each window on its thread.
func tellWindows(fn func(w *window)) {
	mu.Lock()
	ws := make(map[*ui.Context]*window, len(windows))
	for c, w := range windows {
		ws[c] = w
	}
	mu.Unlock()
	for c, w := range ws {
		c.Post(func() { fn(w) })
	}
}

// bump moves a signal that counts changes on, on its window's thread.
func bump(s *ui.Signal[int]) { s.Set(s.Peek() + 1) }

// change runs fn under mu, then tells every window: for a change that is no
// widget's, as the state a Custom control's build reads.
//
// fn may panic, as a callback of the program's does (UpdateRow's, a key
// func): the lock is released all the same, and nothing is told.
func change(fn func()) {
	func() {
		mu.Lock()
		defer mu.Unlock()
		fn()
	}()
	tellWindows(func(w *window) { bump(w.state) })
}

// change runs fn under mu, then tells the windows showing the widget: each
// moves the widget's version on, on its own thread, and the bindings that
// read it run again. A widget no window shows yet is read whole when one
// mounts it.
func (b *core) change(fn func()) {
	views := func() []*ui.Context {
		mu.Lock()
		defer mu.Unlock()
		fn()
		views := make([]*ui.Context, 0, len(b.views))
		for c := range b.views {
			views = append(views, c)
		}
		return views
	}()
	for _, c := range views {
		c.Post(func() { bump(b.ver) })
	}
}

// read returns what f reads of the widget, for a binding: it follows the
// widget's version, and reads under mu.
func read[T any](b *core, f func() T) func() T {
	return func() T {
		b.ver.Get()
		mu.Lock()
		defer mu.Unlock()
		return f()
	}
}
