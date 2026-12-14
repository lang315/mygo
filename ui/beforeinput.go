package ui

import "github.com/egoist/mygo/internal/platform"

// BeforeInput has fn run, on the window's thread, before the window handles
// what the user does with the focus: a key, text typed or composed, a command
// of the Edit menu, an action of assistive technology. An app whose state other
// goroutines change, and which posts what its signals take of it, brings them
// up to date there: a key then starts from the state of now, and not from what
// the last frame showed. It does not run for the pointer, whose press goes to
// what the user saw: OnPress hears it. fn runs often: let it do nothing when
// nothing changed. The window has one: a later call replaces it, and nil takes
// it away.
func (c *Context) BeforeInput(fn func()) {
	e := c.e
	if e.beforeInput == nil {
		e.beforeInput = new(func())
		e.watch(func(ev *platform.SurfaceEvent) {
			switch ev.Kind {
			case platform.KeyPressed, platform.KeyReleased, platform.RawKeyPressed, platform.TextInput, platform.TextComposition,
				platform.SurfaceCommand, platform.AccessAction:
				e.inputComes()
			}
		})
	}
	*e.beforeInput = fn
}

// inputComes runs what BeforeInput set.
func (e *engine) inputComes() {
	if e.beforeInput != nil && *e.beforeInput != nil {
		e.handle(*e.beforeInput)
	}
}
