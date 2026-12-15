//go:build widget_unported

package widget

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// The domain up-down: with a skin, Metrics.ControlHeight high; an app's
// SetSize wins; without, as before skins.
func TestSkinDomainUpDown(t *testing.T) {
	// Each control's height is the room between the labels around it: its
	// own node is the stepper's, the field has none.
	tt := tester(t, VBox(0).Add(Label("a"), DomainUpDown("North", "South"), Label("b"),
		DomainUpDown("East", "West").SetSize(0, 24), Label("c")))
	height := func(name string) float32 {
		t.Helper()
		above, below := map[string]string{"dom": "a", "sized": "b"}[name], map[string]string{"dom": "b", "sized": "c"}[name]
		a := find(t, tt, above)
		return find(t, tt, below).Y - (a.Y + a.H)
	}
	plain := height("dom")
	// The field: its line, padded by Space(1.5) above and below, and its
	// border; the stepper beside it may be taller.
	if want := lineOf(t, 1) + 2*space(1.5) + 2; plain < want-0.01 {
		t.Errorf("without a skin, the domain up-down is %v, want at least %v", plain, want)
	}
	useSkin(t)
	tt.Frame()
	if h := height("dom"); !sameSize(h, 36) {
		t.Errorf("with a skin, the domain up-down is %v, want 36", h)
	}
	if h := height("sized"); !sameSize(h, 24) {
		t.Errorf("with a skin, SetSize(0, 24) gives %v, want 24", h)
	}
	// The field fills the control's height: its outline is on the control's
	// first row.
	for _, c := range []struct{ above, item string }{{"a", "North"}, {"b", "East"}} {
		top, x := find(t, tt, c.above), find(t, tt, c.item).X
		if px := skinPx(tt, x, top.Y+top.H+0.5); near(px, ui.LightTheme().Background) {
			t.Errorf("with a skin, the field of %s does not reach the control's top: %v there", c.item, px)
		}
	}
	offSkin()
	tt.Frame()
	if h := height("dom"); !sameSize(h, plain) {
		t.Errorf("after the skin, the domain up-down is %v, want its plain %v", h, plain)
	}
}

// inspected is the font size and weight the text label draws with, as the
// inspector shows them (to one decimal): its own, else the nearest
// ancestor's; 0 where none is set.
func inspected(t *testing.T, tt *Tester, label string) (size float32, weight int) {
	t.Helper()
	if err := tt.Inspect(label); err != nil {
		t.Fatal(err)
	}
	texts := tt.Texts()
	i := slices.Index(texts, "Styles")
	if i < 0 {
		t.Fatalf("the inspector shows no styles: %q", texts)
	}
	for _, s := range texts[i:] {
		if v, ok := strings.CutPrefix(s, "Value of font-size: "); ok && size == 0 {
			f, err := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 32)
			if err != nil {
				t.Fatalf("font-size %q: %v", v, err)
			}
			size = float32(f)
		}
		if v, ok := strings.CutPrefix(s, "Value of font-weight: "); ok && weight == 0 {
			weight, _ = strconv.Atoi(v)
		}
	}
	return size, weight
}

// A dialog's title whose own text size is XL keeps it under a skin's Title,
// and takes the role's weight, which it does not set.
func TestOwnTextSizeWinsOverRole(t *testing.T) {
	tk := useSkin(t)
	tk.Title = skinhook.Type{Size: 23.5, Weight: 700}
	d := NewDialog(nil, "Dialog title", "", 500, 400, Label("body"))
	d.title.TextSize(XL)
	tt := TestForm(t, d.Form)
	tt.Frame()
	size, weight := inspected(t, tt, "Dialog title")
	if want := ui.LightTheme().FontSize * sizeScale[XL]; math.Abs(float64(size-want)) > 0.06 || weight != 700 {
		t.Errorf("the title is %v and %d, want the app's XL, %v, and the role's 700", size, weight, want)
	}
}
