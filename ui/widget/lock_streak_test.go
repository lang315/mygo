package widget

import (
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A setter called at every take, as a goroutine's that never pauses is, leaves
// the main thread its frames: what is posted would never end otherwise. The
// last value set shows all the same.
func TestSettersWithoutAPauseLetTheFramesCome(t *testing.T) {
	l, n, stop := Label("0"), 0, false
	tt := tester(t, VBox(0).Add(l, Custom(func(c *ui.Context) ui.Element {
		p := l.follow(c)
		ui.Watch(func() int { return p.ver.Get() }, func(_, _ int) {
			if !stop {
				n++
				l.SetText(strconv.Itoa(n))
			}
		})
		return ui.Box()
	})))
	l.SetText("go")
	for i := range 10 {
		before := n
		tt.Frame() // hangs if every take has the next one run at once
		if n == before || n > before+2*streakTakes {
			t.Fatalf("frame %d: %d takes, want some, and at most %d", i, n-before, 2*streakTakes)
		}
	}
	stop = true
	tt.Frame()
	if want := strconv.Itoa(n); !tt.HasText(want) {
		t.Errorf("the label shows %q, want the last text set, %s", tt.Texts(), want)
	}
}
