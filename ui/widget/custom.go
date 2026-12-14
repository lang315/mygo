package widget

import "github.com/egoist/mygo/ui"

// CustomWidget is a control that draws itself with ui, made by Custom.
// Embed a *CustomWidget in a type of your own to make that type a Control,
// as a WinForms UserControl derives from Control: its setters change the
// state the build reads within Change.
type CustomWidget struct {
	common[CustomWidget]
	fn func(c *ui.Context) ui.Element
}

// Custom makes a control that build draws with ui: once as it shows, and
// again at each Change and as a signal build read changes, which makes its
// elements anew. build runs on the thread that draws frames, and never while
// a Change runs its function: read the control's own state there. It may call
// the methods of any control, and show one (View), a Custom too, but not call
// Change, which would wait for the build forever.
//
// A function build gives ui, as a binding, runs again later, on the same
// thread but with nothing holding a Change back: have it read controls, whose
// methods are safe, and signals, and what build read of the control's own
// state. A nil build, or one that returns a zero Element, shows nothing.
func Custom(build func(c *ui.Context) ui.Element) *CustomWidget {
	w := &CustomWidget{fn: build}
	w.init(w)
	return w
}

func (w *CustomWidget) build(c *ui.Context) ui.Element {
	if w.fn == nil {
		return ui.Element{}
	}
	defer windowOf(c).building()()
	return w.fn(c)
}

func (w *CustomWidget) remake(c *ui.Context, place func()) {
	win := windowOf(c)
	ui.Dynamic(func() {
		win.state.Get()
		place()
	})
}

// Change runs fn while no control builds, then has every Custom control on
// screen build again, as it does not know which one changed. Change the state a
// Custom control's build reads within it, from any goroutine but never from a
// build. fn may call the methods of controls, but no Change, and must not wait
// for the main thread, which may wait for fn.
func Change(fn func()) {
	func() {
		customMu.Lock()
		defer customMu.Unlock()
		fn()
	}()
	tellWindows(func(w *window) { bump(w.state) })
}
