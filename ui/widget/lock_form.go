//go:build widget_unported

package widget

import "github.com/egoist/mygo"

// shown are the windows on screen, with the Form each shows, which a
// change redraws if it holds the widget. Guarded by mu.
var shown = map[*mygo.Window]*Form{}

// invalidate redraws a window; tests replace it to see which ones change
// redraws.
var invalidate = func(w *mygo.Window) { w.Invalidate() }

// change runs fn under mu, then redraws the window, if shown.
func (w *Form) change(fn func()) {
	n := func() *mygo.Window {
		mu.Lock()
		defer mu.Unlock()
		fn()
		return w.win
	}()
	if n != nil {
		invalidate(n)
	}
}
