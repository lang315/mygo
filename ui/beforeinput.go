package ui

import "github.com/egoist/mygo/internal/platform"

// BeforeInput has fn run, on the window's thread, before the window handles
// what the user does with the focus: a key, text, a command
// of the Edit menu, an action of assistive technology. An app whose state other
// goroutines change, and which posts what its signals take of it, brings them
// up to date there: a key then starts from the state of now, and not from what
// the last frame showed. It does not run for the pointer, whose press goes to
// what the user saw: OnPress hears it. fn runs often: let it do nothing when
// nothing changed. The window has one: a later call replaces it.
func (c *Context) BeforeInput(fn func()) {
	e := c.e
	if e.beforeInput == nil {
		e.watch(func(ev *platform.SurfaceEvent) {
			switch ev.Kind {
			case platform.KeyPressed, platform.TextInput, platform.SurfaceCommand, platform.AccessAction:
				e.inputComes()
			}
		})
	}
	e.beforeInput = fn
}

// inputComes runs what BeforeInput set, and lays out what it made anew
// before the input goes to it, as a press after a layer went does
// (layer.go): a grid made in place of another knows its columns, whose rows
// its arrows move by.
func (e *engine) inputComes() {
	if e.beforeInput != nil {
		e.handle(e.beforeInput)
		if !e.closed && !e.closing && e.laidW > 0 && e.laidH > 0 && (e.needsLayout() || len(e.beforeLayout) > 0) {
			e.layout()
			// The focus in what a Dynamic made anew comes to the element
			// in its place (flow.go) before the input, which goes to it.
			e.laidOut()
		}
	}
}

// laidOut runs what waited for the frame's layout, as an element focusing
// itself as it shows (AutoFocus), and lays out what it changed.
func (e *engine) laidOut() {
	if len(e.beforeLayout) > 0 {
		fns := e.beforeLayout
		e.beforeLayout = nil
		for _, fn := range fns {
			fn()
		}
		e.layout()
	}
}

// BeforePress has fn run, on the window's thread, before a press of the pointer
// on a row, or on a tree's arrow, chooses or does anything: BeforeInput for
// the rows, whose click then starts from the rows chosen now. The press goes
// to the row the user saw, wherever fn moved it, and to none if fn took it
// away. Set it before the list shows.
func (l *ListElement[T, K]) BeforePress(fn func()) {
	l.v.pressing = fn
	x := l.c.e.x(l.id)
	menu := x.menuPress
	x.menuPress = func(target nodeID) { fn(); menu(target) }
}

// comes runs what BeforePress set, for the press ev of a row.
func (v *virtual[T, K]) comes(ev PointerEvent) {
	if ev.Kind == PointerPress && v.pressing != nil {
		v.pressing()
	}
}
