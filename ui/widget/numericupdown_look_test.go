package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Apply styles the number's box: its background shows behind the text.
func TestNumericUpDownApplyStylesTheNumberBox(t *testing.T) {
	red := style.RGB(200, 0, 0)
	n := NumericUpDown(0, 10, 1).SetValue(5).Apply(NewStyle().Background(Fixed(red)))
	tt := tester(t, n)
	var text ui.Rect
	for _, nd := range tt.AccessAll() {
		if nd.Role == ui.RoleTextField {
			text = nd.Bounds
		}
	}
	if c := tt.Image().RGBAAt(int(text.X+text.W-6), int(text.Y+text.H/2)); !near(c, red) {
		t.Fatalf("the number's box is %v, want %v", c, red)
	}
}

// The arrows are joined at the end of the box, the up one over the down
// one; SideButtons gives the look of before, − and + beside the box.
func TestNumericUpDownArrowsAndSideButtons(t *testing.T) {
	n := NumericUpDown(0, 10, 1).SetValue(5)
	tt := tester(t, n)
	up, _ := tt.Find("Increase")
	down, _ := tt.Find("Decrease")
	if up.X != down.X || up.Y >= down.Y {
		t.Fatalf("Increase %v is not over Decrease %v", up, down)
	}
	n.SideButtons()
	tt.Frame()
	up, _ = tt.Find("Increase")
	down, _ = tt.Find("Decrease")
	if up.Y != down.Y || up.X <= down.X {
		t.Fatalf("SideButtons: Increase %v is not after Decrease %v", up, down)
	}
	if _, buttons := spinNames(tt); !slices.Equal(buttons, []string{"Decrease", "Increase"}) {
		t.Fatalf("SideButtons: buttons %q", buttons)
	}
	if !tt.HasText("+") {
		t.Fatalf("SideButtons: no + in %q", tt.Texts())
	}
}

// The keys and the arrows step the number and run OnChange.
func TestNumericUpDownKeysAndArrowsStep(t *testing.T) {
	changed := make(chan float64, 8)
	var n *NumericUpDownWidget
	NumericUpDown(0, 10, 1).AssignTo(&n).SetValue(5).OnChange(func() { changed <- n.Value() })
	tt := tester(t, n)
	focus(tt, 1)
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if v := received(t, changed); v != 6 {
		t.Fatalf("Up: %v", v)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	received(t, changed)
	if v := received(t, changed); v != 4 {
		t.Fatalf("Down, Down from 6: %v", v)
	}
	if n.Value() != 4 {
		t.Fatalf("Down, Down from 6: %v", n.Value())
	}
	click(t, tt, "Increase")
	if v := received(t, changed); v != 5 {
		t.Fatalf("the up arrow: %v", v)
	}
}

// Padding from Apply, as tw's p-2, pads the text: the arrows stay joined
// at the end of the box, as high as it.
func TestNumericUpDownPaddingLeavesTheArrowsAtTheEdge(t *testing.T) {
	n := NumericUpDown(0, 10, 1).Apply(NewStyle().Padding(2)).SetAccessibleName("Count")
	tt := tester(t, HBox(0).Add(VBox(0).Add(n).SetAccessibleName("Box"))) // as large as the number's box, which has no name
	box, _ := tt.Find("Box")
	// The arrows' own names hold the number's: ui 1.0 joins none.
	up, _ := tt.Find("Count Increase")
	down, _ := tt.Find("Count Decrease")
	if end := box.X + box.W; up.X+up.W < end-1.5 {
		t.Fatalf("up arrow %v ends before the box %v", up, box)
	}
	if up.Y > box.Y+1.5 || down.Y+down.H < box.Y+box.H-1.5 {
		t.Fatalf("arrows %v, %v not as high as the box %v", up, down, box)
	}
	var text ui.Rect
	for _, nd := range tt.AccessAll() {
		if nd.Role == ui.RoleTextField {
			text = nd.Bounds
		}
	}
	if text.X < box.X+7.5 {
		t.Fatalf("text %v not padded 8 in the box %v", text, box)
	}
}

// A negative step steps by its absolute value.
func TestNumericUpDownNegativeStep(t *testing.T) {
	n := NumericUpDown(0, 10, -1).SetValue(5)
	tt := tester(t, n)
	if up, down := find(t, tt, "Increase"), find(t, tt, "Decrease"); up.Y >= down.Y {
		t.Fatalf("Increase %v is not over Decrease %v", up, down)
	}
	click(t, tt, "Increase")
	if n.Value() != 6 {
		t.Fatalf("Increase with step -1: %v, want 6", n.Value())
	}
}

// An arrow held steps again until it is let go, and the keyboard is in the
// number then.
func TestNumericUpDownArrowHeldStepsAgain(t *testing.T) {
	n := NumericUpDown(0, 100, 1).SetValue(5)
	tt := tester(t, VBox(0).Add(TextBox(), n))
	at := find(t, tt, "Increase").Center()
	tt.Press(at, 0)
	tt.Frame()
	if v := n.Int(); v != 6 {
		t.Fatalf("pressed: %d, want 6", v)
	}
	tt.Advance(350 * time.Millisecond)
	if v := n.Int(); v != 6 {
		t.Fatalf("held 350 ms: %d, want 6 still", v)
	}
	for range 4 {
		tt.Advance(80 * time.Millisecond)
	}
	held := n.Int()
	if held < 9 {
		t.Fatalf("held 670 ms: %d, want 9 at least", held)
	}
	tt.Release(at)
	tt.Frame()
	tt.Advance(time.Second)
	if v := n.Int(); v != held {
		t.Fatalf("let go: %d, want %d still", v, held)
	}
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if v := n.Int(); v != held-1 {
		t.Fatalf("Down after the arrow: %d, want %d", v, held-1)
	}
}

// An arrow held waits while the pointer is off it, as Windows' spin boxes, and
// starts as a new press when it comes back: a step, then more after a while.
func TestNumericUpDownArrowHeldWaitsOffIt(t *testing.T) {
	n := NumericUpDown(0, 1000, 1)
	tt := tester(t, n)
	up, down := find(t, tt, "Increase").Center(), find(t, tt, "Decrease").Center()
	off := ui.Point{X: up.X - 100, Y: up.Y}
	want := func(step string, v int) {
		t.Helper()
		if n.Int() != v {
			t.Fatalf("%s: %d, want %d", step, n.Int(), v)
		}
	}
	tt.Press(up, 0)
	want("pressed", 1)
	tt.MoveTo(off)
	tt.Advance(time.Second)
	want("a second off the arrow", 1)
	tt.MoveTo(down)
	tt.Advance(time.Second)
	want("a second on the other arrow", 1)
	tt.MoveTo(up)
	want("back on it", 2)
	tt.Advance(350 * time.Millisecond)
	want("350 ms after it came back", 2)
	tt.Advance(60 * time.Millisecond)
	want("410 ms after it came back", 3)
	tt.MoveTo(ui.Point{X: up.X + 1, Y: up.Y})
	want("moved on it", 3)
	tt.Release(up)
	tt.Advance(time.Second)
	want("let go on it", 3)
	tt.MoveTo(off)
	tt.MoveTo(up)
	want("the pointer passing with nothing pressed", 3)
	tt.Press(up, 0)
	tt.MoveTo(off)
	tt.Release(off)
	tt.MoveTo(up)
	tt.Advance(time.Second)
	want("let go off it, then over it", 4)
	click(t, tt, "Increase")
	want("a click", 5)
}

// A line in the controls' outline parts the arrows from the text, on their left or,
// right to left, on their right.
func TestNumericUpDownLineBeforeTheArrows(t *testing.T) {
	tt := tester(t, HBox(0).Add(NumericUpDown(0, 10, 1)))
	for _, rtl := range []bool{false, true} {
		if rtl {
			tt.SetDirection(ui.RightToLeft)
		}
		up := find(t, tt, "Increase")
		at, beside, y := int(up.X)-1, int(up.X)-4, int(up.Y+up.H/2)
		if rtl {
			at, beside = int(up.X+up.W), int(up.X+up.W)+3
		}
		img := tt.Image()
		line, fill := img.RGBAAt(at, y), img.RGBAAt(beside, y)
		if border := plainOutline; !near(line, border) || near(fill, border) { // the fork's Outline()
			t.Errorf("right to left %v: before the arrows %v beside %v, want a line in %v", rtl, line, fill, border)
		}
	}
	controlBorderColors(t, HBox(0).Add(NumericUpDown(0, 10, 1)), ui.RoleButton)
}

// What a setter gave is the number until the user edits it, even where it
// has more decimals than the step shows or is out of the range.
func TestNumericUpDownKeepsTheSettersValue(t *testing.T) {
	changes := 0
	n := NumericUpDown(0, 10, 1).OnChange(func() { changes++ })
	tt := tester(t, n)
	for _, v := range []float64{2.5, 50} {
		n.SetValue(v)
		tt.Frame()
		Update(func() {})
		if n.Value() != v || changes != 0 {
			t.Fatalf("after SetValue(%v): %v, %d changes", v, n.Value(), changes)
		}
	}
	// Typed past the range, it is its end once Enter confirms it.
	focus(tt, 1)
	tt.Command("selectAll")
	tt.Type("99")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if n.Value() != 10 {
		t.Fatalf("99 and Enter: %v, want 10", n.Value())
	}
}
