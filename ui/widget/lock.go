package widget

import (
	"sync"
	"sync/atomic"
	"time"
	"weak"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/ui"
)

// mu guards the state of every widget of the package: setters hold it while
// they change a widget, and the bindings of the windows showing it while
// they read it. No ui call is made under it, nor any function of the
// program's that builds: ui runs a new binding at once, and one that reads a
// widget takes mu.
//
// shortcut: one lock for all windows, as contention is UI-scale; split it
// per window if a profile shows waits.
var mu sync.Mutex

// customMu guards the state of the program's own that the builds of Custom
// controls read: Change's function holds it, and the outermost build. Both
// may call the methods of controls, so it is taken before mu, never under it.
var customMu sync.Mutex

var lastID atomic.Int64

// newID returns a widget id, unique in the process.
func newID() int { return int(lastID.Add(1)) }

// window is a window with views of the package in it. Its signals are
// written on its thread alone, in take.
type window struct {
	c     *ui.Context
	views int
	// owner owns what follows the skin: the window's, as the view that came
	// first may go before the others.
	owner *reactive.Owner
	skin  *ui.Signal[int] // moves as the skin changes: the looks read it
	state *ui.Signal[int] // moves at a change that is no widget's (Change)
	// builds counts the builds of Custom controls running, one inside another:
	// the outermost holds customMu. The window's thread alone reads it.
	builds int
	// keyed are the wizards' Enter and Escape, which they take before the
	// form's buttons, on the window's thread (takenKey).
	keyed    []*func(k ui.Key, act bool) bool
	focus    focusState
	arrivals []*arrival // what shows anew since the last take (keep)
	kept     []weak.Pointer[kept]
	// mnemonics are the keys the controls shown answer with Alt, on the window's
	// thread alone (registerMnemonic).
	mnemonics []*mnemonic
	// ribbons are the views of the ribbons that answer F10 in a form's
	// window, on the window's thread alone (keyTips).
	ribbons []*ribbonView
	// strips are those of the TabControls shown, the outer before what its
	// pages hold, on the window's thread alone.
	strips []tabStrip
	// form is the form whose view this is, nil for any other view. Under mu.
	form *Form
	// measuring says that the view is made to be measured, in no window: it
	// does nothing that a window is to do once.
	measuring bool
	// titled is the strip of tabs its title bar shows, nil for none.
	titled *ui.Signal[*titleStrip]
	// pages moves as a kept page of a TabControl or a Sidebar hides or shows,
	// for what follows whether an element shows (Element.Available); nil
	// until a ribbon's toolbar asks for it (shows).
	pages *ui.Signal[int]

	// When the last take ended, when the streak of takes it is in began, and
	// how many that has (come), on the window's thread alone.
	took, streak time.Time
	takes        int

	// What changed since the window last took its changes: posted says that it
	// was asked to. Under mu.
	posted                bool
	skinMoved, stateMoved bool
	dirty                 []*place
}

// place is a widget in a window that shows it or reads it: however many
// changes a window takes at once, what reads the widget there runs once.
type place struct {
	win *window
	// ver moves on the window's thread as the widget changed: the bindings
	// reading the widget follow it.
	ver   *ui.Signal[int]
	uses  int          // the views and bindings that follow it, under mu
	moved bool         // it is in win.dirty, under mu
	at    []ui.Element // the widget's own that can have the focus, on the window's thread
	// field is what takesFocus gave in the build of the widget's element, which
	// bind takes, on the window's thread.
	field ui.Element
	// focusAt is what takesFocusAt gave, nil for a widget with one element that
	// takes the focus, on the window's thread.
	focusAt func() ui.Element
	// stripped says the widget is a control of a ToolStrip, whose overflow
	// menu may hide it, on the window's thread.
	stripped bool
	// d is how the box holding the widget lays out, set by bind, on the
	// window's thread: a FlyoutPanel places its box as its owner.
	d direction
}

// building holds customMu until the function it returns runs, for a build of a
// Custom control: one inside another's holds it already.
func (w *window) building() (done func()) {
	if w.builds++; w.builds == 1 {
		customMu.Lock()
	}
	return func() {
		if w.builds--; w.builds == 0 {
			customMu.Unlock()
		}
	}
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
		w = &window{c: c, owner: reactive.NewDetached(), skin: ui.NewSignal(0), state: ui.NewSignal(0), titled: ui.NewSignal[*titleStrip](nil)}
		windows[c] = w
	}
	w.views++
	first := w.views == 1
	mu.Unlock()
	ui.OnCleanup(func() {
		mu.Lock()
		w.views--
		last := w.views == 0
		if last {
			delete(windows, c)
		}
		mu.Unlock()
		if last {
			w.forget()
			w.owner.Dispose()
		}
	})
	if first {
		c.BeforeInput(w.catchUp)
		c.CommitCompositions()
		w.owner.Run(func() { followSkin(c, w) })
	}
	return w
}

// windowOf returns the window of c, which a view of the package entered.
func windowOf(c *ui.Context) *window {
	mu.Lock()
	defer mu.Unlock()
	return windows[c]
}

// marked are the windows that changed and were not asked yet to take their
// changes, which locked does as it lets mu go. Under mu.
var marked []*window

// mark notes that w has changes to take. Under mu.
func (w *window) mark() {
	if !w.posted {
		w.posted = true
		marked = append(marked, w)
	}
}

// locked runs fn under mu, then asks the windows fn marked to take their
// changes, each on its own thread: one that was asked and did not come to it
// yet takes them all at once.
//
// fn may panic, as a callback of the program's does (UpdateRow's, a key
// func): the lock is released all the same, and nothing is told.
func locked(fn func()) {
	ws := func() []*window {
		mu.Lock()
		defer mu.Unlock()
		fn()
		ws := marked
		marked = nil
		return ws
	}()
	for _, w := range ws {
		tell(w)
	}
}

// tell asks a window to take its changes; tests replace it to see which ones a
// change tells.
var tell = func(w *window) { w.c.Post(w.come) }

// A window that took changes without a pause for streakTime, or streakTakes
// times where the clock stands still, as in a Tester, has breath for the user's
// input and its frames before it takes more.
const (
	streakTime  = 8 * time.Millisecond
	streakTakes = 8
	breath      = 4 * time.Millisecond
)

// come takes the changes, unless w has done nothing else for a while: a
// goroutine that calls setters without a pause has the next ones ready as each
// take ends, and the main thread, which runs what is posted until nothing is,
// would never come to anything else. posted stays set until the take, so that
// no setter asks again.
func (w *window) come() {
	now := w.c.Now()
	if now.Sub(w.took) >= breath {
		w.streak, w.takes = now, 0
	} else if w.takes >= streakTakes || now.Sub(w.streak) >= streakTime {
		w.c.After(breath, w.catchUp)
		return
	}
	w.takes++
	w.take()
}

// take has what follows the changes made so far run, on w's thread. It
// forgets them before anything reads: a setter called meanwhile marks w again.
func (w *window) take() {
	mu.Lock()
	skin, state, dirty := w.skinMoved, w.stateMoved, w.dirty
	w.posted, w.skinMoved, w.stateMoved, w.dirty = false, false, false, nil
	for _, p := range dirty {
		p.moved = false
	}
	mu.Unlock()
	if skin {
		bump(w.skin)
	}
	if state {
		bump(w.state)
	}
	for _, p := range dirty {
		bump(p.ver)
	}
	ui.Flush() // what they show is done: what was kept, and the focus, go by it
	w.restoreKept()
	w.giveFocus()
	w.took = w.c.Now()
}

// catchUp has w take at once the changes it was asked to take and did not come
// to yet, before the user's input reaches the widgets: what the user does then
// starts from the value a setter just gave, as a step of a number does.
func (w *window) catchUp() {
	mu.Lock()
	behind := w.posted
	mu.Unlock()
	if behind {
		w.take()
	}
}

// bump moves a signal that counts changes on, on its window's thread.
func bump(s *ui.Signal[int]) { s.Set(s.Peek() + 1) }

// change runs fn under mu, then tells every window: for a change that is no
// widget's.
func change(fn func()) { locked(func() { fn(); stateChanged() }) }

// stateChanged tells every window of a change that is no widget's. Under mu.
func stateChanged() {
	for _, w := range windows {
		w.stateMoved = true
		w.mark()
	}
}

// change runs fn under mu, then tells the windows showing the widget, whose
// bindings that read it run again. A widget no window shows yet is read whole
// when one mounts it.
func (b *core) change(fn func()) { locked(func() { fn(); b.changed() }) }

// changed tells the windows showing the widget that it changed. Under mu.
func (b *core) changed() {
	if b.row != nil {
		b.row.follow()
	}
	for _, p := range b.views {
		if !p.moved {
			p.moved = true
			p.win.dirty = append(p.win.dirty, p)
			p.win.mark()
		}
	}
}

// follow returns the place of the widget in the window of c, whose version
// what is made in the current scope may read until it goes.
func (b *core) follow(c *ui.Context) *place {
	mu.Lock()
	p := b.views[c]
	if p == nil {
		p = &place{win: windows[c], ver: ui.NewSignal(0)}
		if b.views == nil {
			b.views = map[*ui.Context]*place{}
		}
		b.views[c] = p
	}
	p.uses++
	mu.Unlock()
	ui.OnCleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		if p.uses--; p.uses == 0 {
			delete(b.views, c)
		}
	})
	return p
}

// read returns what f reads of the widget, for a binding made in the current
// view: it follows the widget's version, and reads under mu.
func read[T any](b *core, f func() T) func() T {
	p := b.follow(ui.Current())
	return func() T {
		p.ver.Get()
		mu.Lock()
		defer mu.Unlock()
		return f()
	}
}
