package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Selected wins over Hover; Pressed and Disabled win over Selected.
func TestSelectedOrder(t *testing.T) {
	red, blue, gray := style.Hex("#ff0000"), style.Hex("#0000ff"), style.Hex("#888888")
	style := NewStyle().Padding(3).
		Hover(NewStyle().Background(Fixed(red))).
		Selected(NewStyle().Background(Fixed(selGreen))).
		Pressed(NewStyle().Background(Fixed(blue))).
		Disabled(NewStyle().Background(Fixed(gray)))

	cb := CheckBox("order").SetChecked(true).Apply(style)
	tt := tester(t, VBox(0).Add(cb, Label("away")))
	x, y := centerOf(t, tt, "order")
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Frame()
	if !paints(tt, selGreen) || pixelsOf(tt, red) > 0 {
		t.Errorf("checked and hovered: %d green and %d red pixels, want the Selected green only", pixelsOf(tt, selGreen), pixelsOf(tt, red))
	}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	if !paints(tt, blue) || pixelsOf(tt, selGreen) > 0 {
		t.Errorf("checked and pressed: %d blue and %d green pixels, want the Pressed blue only", pixelsOf(tt, blue), pixelsOf(tt, selGreen))
	}

	dis := CheckBox("off").SetChecked(true).Apply(style)
	tt = tester(t, VBox(0).Add(dis, Label("away")))
	dis.SetDisabled(true)
	tt.Frame()
	// ui draws a disabled element at 50% opacity, over the page.
	want := mix(gray, page(tt), 0.5)
	if !paints(tt, want) || pixelsOf(tt, mix(selGreen, page(tt), 0.5)) > 0 {
		t.Errorf("checked and disabled: %d pixels of %v and %d of the faded green, want the Disabled gray only",
			pixelsOf(tt, want), want, pixelsOf(tt, mix(selGreen, page(tt), 0.5)))
	}
	if c := tt.Image().RGBAAt(int(find(t, tt, "off").X+4), int(centerY(t, tt, "off"))); !near(c, want) {
		t.Errorf("the padding at the start is %v, want %v", c, want)
	}
}

// A Selected variant's Dark applies in the dark theme.
func TestSelectedDark(t *testing.T) {
	x, y := style.Hex("#ff00ff"), style.Hex("#00ffff")
	cb := CheckBox("dark").SetChecked(true).Apply(NewStyle().Padding(3).
		Selected(NewStyle().Background(Fixed(x)).Dark(NewStyle().Background(Fixed(y)))))
	tt := tester(t, cb)
	tt.SetDark(true)
	tt.Frame()
	if !paints(tt, y) || pixelsOf(tt, x) > 0 {
		t.Errorf("dark and checked: %d pixels of the dark %v and %d of the light %v", pixelsOf(tt, y), y, pixelsOf(tt, x), x)
	}
}
