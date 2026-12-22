package ui

import (
	"time"

	"github.com/egoist/mygo/internal/reactive"
)

// MeasureHeight returns the height the content takes laid out width DIPs wide
// on a display of the scale (0 for 1), for a window to open at the size of its
// content (mygo.WindowOptions.UseContentSize): the view is made once, without a
// window, and laid out. An element that grows or fills takes the height of its
// content, and one that scrolls that of all it holds. What the view posts or
// asks for later, as a timer, never runs. Call it on the main thread once a
// window shows, as windows make their views there. It takes turns at the
// signals' graph with Recorders and Testers, which may use it on other
// goroutines.
func (v *Content) MeasureHeight(width, scale float32) float32 {
	if scale <= 0 {
		scale = 1
	}
	if turn := graphTurns.Load(); turn != nil {
		defer (*turn)()()
	}
	// Recorders on other goroutines use the graph under this lock.
	recording.Lock()
	defer recording.Unlock()
	now := time.Now()
	e := newEngine(&recordHost{clock: now})
	defer e.close()
	e.setSize(width, 600, scale)
	reactive.Batch(func() { e.mount(v.view) })
	e.frame(now)
	root := e.style(e.root)
	l, t, r, b := root.edges()
	_, h := e.content(e.root, root, max(width-l-r, 0), inf, false)
	return h + t + b
}
