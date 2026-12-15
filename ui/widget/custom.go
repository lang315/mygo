package widget

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/customhook"
)

// CustomWidget is a control that draws itself with ui, made by Custom.
// Embed a *CustomWidget in a type of your own to make that type a Control,
// as a WinForms UserControl derives from Control: its setters change the
// state the build reads within the control's Change.
type CustomWidget struct {
	common[CustomWidget]
	fn   func(c *ui.Context) ui.Element
	made int // the Changes of this control alone, under mu
}

// Custom makes a control that build draws with ui: once as it shows, and
// again at each Change and as a signal build read changes, which makes its
// elements anew: the keyboard focus stays in the same place of them, while a
// press or a scroll offset is lost. build runs on the thread that draws
// frames, and never while a Change runs its function: read the control's own
// state there. It may call the methods of any control, and show one (View), a
// Custom too, but not call Change, which would wait for the build forever.
//
// A function build gives ui, as a binding, runs again as a signal it reads
// changes, and for nothing else: the methods of controls, safe on any
// goroutine, track nothing, so one that shows another control's text goes on
// showing the first. Have what changes be a signal, or Change this control as
// it does. Nothing holds a Change back as a binding runs: have it read signals
// and what build read, not the control's own state. A nil build, or one that
// returns a zero Element, shows nothing.
func Custom(build func(c *ui.Context) ui.Element) *CustomWidget {
	w := &CustomWidget{fn: build}
	w.init(w)
	w.viewport = true // its element is opaque: a ui.List in it would be laid out unbounded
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
	made := ui.NewMemo(read(&w.core, func() int { return w.made })) // no other setter remakes it
	ui.Dynamic(func() {
		win.state.Get()
		made.Get()
		place()
	})
}

// Change runs fn while no control builds, then has the control build again
// where it shows. Change the state its build reads within it, from any
// goroutine but never from a build. fn may call the methods of controls, but no
// Change, and must not wait for the main thread, which may wait for fn.
func (w *CustomWidget) Change(fn func()) {
	changeCustom(fn)
	w.change(func() { w.made++ })
}

// Change is CustomWidget.Change for state that several Custom controls read:
// it has every Custom control on screen build again, which loses the press and
// the scroll offsets in all of them. Prefer the control's own Change where one
// control reads what changes.
func Change(fn func()) {
	changeCustom(fn)
	locked(stateChanged)
}

// changeCustom runs fn while no Custom control builds.
func changeCustom(fn func()) {
	customMu.Lock()
	defer customMu.Unlock()
	fn()
}

func init() {
	customhook.Changes = func(w any) func() int { return w.(*CustomWidget).follow(ui.Current()).ver.Get }
	customhook.Changed = func(w any) { w.(*CustomWidget).change(func() {}) }
}
