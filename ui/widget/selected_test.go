package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var selGreen = style.Hex("#00ff00")

// selectedStyle sets a green background while the control is selected,
// padded so the fill shows around its content.
func selectedStyle() Style {
	return NewStyle().Padding(3).Selected(NewStyle().Background(Hex("#00ff00")))
}

// pixelsOf is the number of pixels of tt within 8 of c on each channel.
func pixelsOf(tt *ui.Tester, c style.Color) int {
	img := tt.Image()
	n := 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if near(img.RGBAAt(x, y), c) {
				n++
			}
		}
	}
	return n
}

// paints says whether the fill c covers a control's padding: more pixels
// than a stray one.
func paints(tt *ui.Tester, c style.Color) bool { return pixelsOf(tt, c) >= 40 }

func centerY(t *testing.T, tt *ui.Tester, s string) float32 {
	_, y := centerOf(t, tt, s)
	return y
}

// The inspector names the Selected variant, in the state and in the layer a
// value came from.
func TestInspectorNamesSelected(t *testing.T) {
	layers := []styleLayer{{"Own methods", NewStyle().Selected(NewStyle().Background(Fixed(selGreen)))}}
	fs := inEffect(ui.LightTheme(), layers, frameState{selected: true})
	if len(fs) < 2 || fs[0].Name != "In effect (selected)" || fs[1].Value != "#00ff00   selected: Own methods" {
		t.Fatalf("fields %+v", fs)
	}
}

// The inspector shows a checked control's state as selected.
func TestInspectorSeesSelected(t *testing.T) {
	cb := CheckBox("seen").SetChecked(true).Apply(selectedStyle())
	tt := NewTester(t, cb, 600, 400)
	if err := tt.Inspect("seen"); err != nil {
		t.Fatal(err)
	}
	tt.Click("Widget")
	if !slices.Contains(tt.Texts(), "In effect (selected)") {
		t.Fatalf("the inspector shows %q, no \"In effect (selected)\"", tt.Texts())
	}
}

// The inspector names the roles a skin decides.
func TestInspectorNamesSkinRoles(t *testing.T) {
	for c, want := range map[Color]string{
		RoleChrome: "role chrome", RoleBorderStrong: "role border-strong", RoleControlBorder: "role control-border",
		RoleButtonBorder: "role button-border", RoleRowHover: "role row-hover", RoleRowSelected: "role row-selected",
		RoleInfo: "role info", RoleStatus: "role status", RoleStatusText: "role status-text", RoleStatusBorder: "role status-border",
	} {
		if got := c.inspectText(); got != want {
			t.Errorf("%+v reads %q, want %q", c, got, want)
		}
	}
}

// effective allocates nothing, every state on.
func TestEffectiveAllocs(t *testing.T) {
	v := NewStyle().Background(Fixed(selGreen)).Dark(NewStyle().Padding(1))
	s := NewStyle().Padding(2).Dark(v).Hover(v).Selected(v).Focused(v).Pressed(v).Disabled(v)
	var p props
	if n := allocrun.Least(100, func() { p = s.effective(true, true, true, true, true, true) }); n != 0 {
		t.Fatalf("effective allocates %v times", n)
	}
	if p.background.fixed != selGreen {
		t.Fatalf("background %v", p.background)
	}
}

// A Button, pressed, and a TextBox, focused, are never selected, so Selected
// never shows.
func TestSelectedNeverOnPlainControls(t *testing.T) {
	b := Button("button").Apply(selectedStyle())
	tt := tester(t, b)
	x, y := centerOf(t, tt, "button")
	tt.MoveTo(ui.Point{X: x, Y: y})
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	if n := pixelsOf(tt, selGreen); n > 0 {
		t.Errorf("a pressed Button paints %d pixels of the Selected green", n)
	}
	tt.Release(ui.Point{X: x, Y: y})

	tb := TextBox().SetText("text").Apply(selectedStyle())
	tt = tester(t, tb)
	tb.Focus()
	tt.Frame()
	tt.Frame()
	if n := pixelsOf(tt, selGreen); n > 0 {
		t.Errorf("a focused TextBox paints %d pixels of the Selected green", n)
	}
}
