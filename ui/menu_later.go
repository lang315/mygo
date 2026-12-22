package ui

import "github.com/egoist/mygo/internal/platform"

// Later is for a context menu whose items are not known when the user asks
// for it, such as ones read from a database. On the build that opens the menu
// it returns a function, and a build that adds no items shows nothing yet;
// the function, which any goroutine may call once the items are known, opens
// the menu again, where the user asked for it, and the same build fills it,
// now with the items: Later returns nil for that build. Calling the function
// does nothing if the user has pressed a key or a button, scrolled, left the
// window or asked for another menu since: the menu they asked for is no
// longer wanted.
func (m *Menu) Later() (open func()) {
	show, e := m.later, m.e
	if show == nil {
		return nil
	}
	if e.menuAsked == nil {
		e.menuAsked = new(int)
		e.watch(func(ev *platform.SurfaceEvent) {
			switch ev.Kind {
			case platform.PointerDown, platform.WebViewPress, platform.PointerScroll, platform.KeyPressed, platform.SurfaceBlur:
				*e.menuAsked++
			}
		})
	}
	asked := *e.menuAsked
	return func() {
		e.host.post(func() {
			if *e.menuAsked == asked && e.n(m.owner).flags&flagDisabled == 0 {
				e.handle(show)
			}
		})
	}
}
