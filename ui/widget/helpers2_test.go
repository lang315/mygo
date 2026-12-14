package widget

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/i18n"
	_ "github.com/egoist/mygo/locales/vi"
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
