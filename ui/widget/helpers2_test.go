package widget

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
	_ "github.com/egoist/mygo/locales/vi"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// posted returns a channel that closes once the event goroutine has run
// everything posted before the call.
func posted() <-chan struct{} {
	done := make(chan struct{})
	Post(func() { close(done) })
	return done
}

// nodeOf returns the node of role r labelled label in the last frame.
func nodeOf(t *testing.T, tt *ui.Tester, r ui.AccessRole, label string) TestNode {
	t.Helper()
	for _, n := range nodesOf(tt) {
		if n.Role == r && n.Label == label {
			return n
		}
	}
	t.Fatalf("no node of role %v labelled %q", r, label)
	return TestNode{}
}

// look is the colors of a button left of its text at rest, hovered and
// pressed.
type look struct{ rest, hover, pressed color.RGBA }

// buttonLook shows w, a Button or a ToolButton in a ToolStrip, in the light
// or the dark theme and returns its look.
func buttonLook(t *testing.T, w Control, text string, dark bool) look {
	t.Helper()
	tt := tester(t, w)
	tt.SetDark(dark)
	tt.Frame()
	l := look{rest: pixelLeft(t, tt, text)}
	x, y := centerOf(t, tt, text)
	tt.MoveTo(ui.Point{X: x, Y: y})
	l.hover = pixelLeft(t, tt, text)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	l.pressed = pixelLeft(t, tt, text)
	return l
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// nodesOf are the elements tt shows as assistive technology sees them.
func nodesOf(tt *ui.Tester) []TestNode { return (&Tester{Tester: tt}).Nodes() }

func point(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

// clickWith clicks the element labeled s with mods held.
func clickWith(tt *ui.Tester, mods ui.Modifiers, s string) error {
	tt.HoldModifiers(mods)
	defer tt.HoldModifiers(0)
	return tt.Click(s)
}

// clickAtWith clicks at x, y with mods held.
func clickAtWith(tt *ui.Tester, mods ui.Modifiers, x, y float32) {
	tt.Press(point(x, y), mods)
	tt.Release(point(x, y))
}

// shows reports whether an element labeled text shows.
func shows(tt *ui.Tester, text string) bool {
	_, ok := tt.Find(text)
	return ok
}

// inLocale makes the app show tag until the test ends.
func inLocale(t *testing.T, tag string) {
	t.Helper()
	i18n.SetLocaleFunc(func() string { return tag })
	t.Cleanup(func() { i18n.SetLocaleFunc(nil) })
}

// frameAllocs returns the allocations of a frame of n controls of a kind.
func frameAllocs(make func(i int) Control, n int) float64 {
	box := VBox(2)
	for i := range n {
		box.Add(make(i))
	}
	tt := ui.NewTester(content(box), 1280, 800)
	for range 10 {
		tt.Frame()
	}
	return allocrun.Least(30, tt.Frame)
}

// drained waits until the handlers posted before it have run: the event
// goroutine runs them one at a time, in order.
func drained(t *testing.T) {
	t.Helper()
	done := make(chan struct{}, 1)
	Post(func() { done <- struct{}{} })
	received(t, done)
}

func withinDIP(a, b, tol float32) bool { return a-b <= tol && b-a <= tol }

// tcFind returns what assistive technology sees of the element of role r
// named name in the last frame, failing without one.
func tcFind(t *testing.T, tt *ui.Tester, r ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	a, ok := tt.AccessByRole(r, name)
	if !ok {
		t.Fatalf("no %v named %q in %q", r, name, tt.Texts())
	}
	return a
}

func tcHas(tt *ui.Tester, r ui.AccessRole, name string) bool {
	_, ok := tt.AccessByRole(r, name)
	return ok
}

// tcContrast returns the highest contrast of a pixel inside r against bg.
func tcContrast(tt *ui.Tester, r ui.Rect, bg color.RGBA) float64 {
	img := tt.Image()
	best := 1.0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			best = math.Max(best, ratio(style.RGB(p.R, p.G, p.B), style.RGB(bg.R, bg.G, bg.B)))
		}
	}
	return best
}

// tcTree is what a test compares of two element trees: their roles, names
// and bounds.
func tcTree(tt *ui.Tester) []string {
	var s []string
	for _, a := range tt.AccessAll() {
		s = append(s, fmt.Sprintf("%v %q %v", a.Role, a.Name, a.Bounds))
	}
	return s
}

// lockHeld reports whether the package lock is held, by the caller.
func lockHeld() bool {
	if mu.TryLock() {
		mu.Unlock()
		return false
	}
	return true
}

func followItems(from, n int) []litem {
	items := make([]litem, n)
	for i := range items {
		items[i] = litem{fmt.Sprint("k", from+i), fmt.Sprintf("r%04d", from+i)}
	}
	return items
}

func dist(c color.RGBA, u style.Color) int {
	a := func(x, y uint8) int {
		d := int(x) - int(y)
		return d * d
	}
	return a(c.R, u.R) + a(c.G, u.G) + a(c.B, u.B)
}

// settleFake draws the frames fw's view asks for.
func settleFake(fw *fake.Window) {
	mygo.RunOnMain(func() {
		for range 10 {
			if !fw.FakeSurface().Frame() {
				return
			}
		}
	})
}

// pressFake presses and releases the first button at x, y in fw's view.
func pressFake(fw *fake.Window, x, y float32) {
	mygo.RunOnMain(func() {
		s := fw.FakeSurface()
		s.Send(platform.SurfaceEvent{Kind: platform.PointerDown, X: float64(x), Y: float64(y)})
		s.Send(platform.SurfaceEvent{Kind: platform.PointerUp, X: float64(x), Y: float64(y)})
		s.Frame()
	})
}

// countNodes counts the nodes of role r labelled label.
func countNodes(tt *ui.Tester, r ui.AccessRole, label string) int {
	n := 0
	for _, x := range nodesOf(tt) {
		if x.Role == r && x.Label == label {
			n++
		}
	}
	return n
}
