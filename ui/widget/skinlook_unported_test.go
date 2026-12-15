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

// skinToolForm is a form with a tool strip of three buttons, a separator
// between the second and the third, an SVG icon button and a PNG one, red
// and blue.
func skinToolForm(t *testing.T) *Form {
	return NewForm("Shell", 800, 600).SetContent(Label("content")).ToolStrip(ToolStrip(
		ToolButton("Cut"), ToolButton("Copy"), Separator(), ToolButton("Paste"),
		ToolButton("").SetIcon(skinIcon).SetTooltip("Icon"),
		ToolButton("").SetIconPNG(twoColorPNG(t, 34)).SetTooltip("Picture")))
}

// The tool strip: with a skin, Chrome, padded 10 above and 12 below, 10
// between controls and 22 across a separator with its line in the middle,
// icons of 17 and a line of BorderStrong under it; without, as before skins.
func TestSkinToolStrip(t *testing.T) {
	tt := formTester(t, skinToolForm(t))
	var plainSVGW, plainPNGW float32
	check := func(on bool, tk *skinhook.Tokens) {
		t.Helper()
		bar := nodeOf(t, tt, ui.RoleToolbar, "").Bounds
		cut, cp, paste := nodeOf(t, tt, ui.RoleButton, "Cut").Bounds, nodeOf(t, tt, ui.RoleButton, "Copy").Bounds, nodeOf(t, tt, ui.RoleButton, "Paste").Bounds
		top, bottom, gap, across := space(1), space(1), space(1), 2*space(1)+1
		fill := ui.LightTheme().Background
		if on {
			top, bottom, gap, across, fill = 10, 12+1, 10, 22, tk.Chrome
		}
		if got := cut.Y - bar.Y; !sameSize(got, top) {
			t.Errorf("skin %v: %v above the controls, want %v", on, got, top)
		}
		if got := bar.Y + bar.H - (cut.Y + cut.H); !sameSize(got, bottom) {
			t.Errorf("skin %v: %v below the controls, want %v", on, got, bottom)
		}
		if got := cp.X - (cut.X + cut.W); !sameSize(got, gap) {
			t.Errorf("skin %v: %v between two controls, want %v", on, got, gap)
		}
		if got := paste.X - (cp.X + cp.W); !sameSize(got, across) {
			t.Errorf("skin %v: %v across the separator, want %v", on, got, across)
		}
		// The separator's line, in the theme's Border, in the middle.
		line, y := ui.LightTheme().Border, cut.Y+cut.H/2
		if on {
			line = tk.Border
		}
		lx := float32(-1)
		for x := int(cp.X + cp.W); x < int(paste.X); x++ {
			if near(tt.Image().RGBAAt(x, int(y)), line) {
				lx = float32(x) + 0.5
			}
		}
		if mid := (cp.X + cp.W + paste.X) / 2; lx < 0 || lx-mid > 1 || mid-lx > 1 {
			t.Errorf("skin %v: the separator's line is at %v, want it at %v", on, lx, mid)
		}
		if c := skinPx(tt, bar.X+bar.W-4, bar.Y+2); !near(c, fill) {
			t.Errorf("skin %v: the strip is %v, want %v", on, c, fill)
		}
		under := skinPx(tt, bar.X+bar.W-4, bar.Y+bar.H-0.5)
		if on && !near(under, tk.BorderStrong) {
			t.Errorf("the strip's bottom line is %v, want BorderStrong %v", under, tk.BorderStrong)
		}
		if !on && near(under, ui.LightTheme().Border) {
			t.Errorf("without a skin, the strip has a bottom line %v", under)
		}
		if on {
			// The icons' boxes: a plain icon is FontSize, the rest of its
			// button padding.
			svgW, pngW := iconButtonWidths(t, tt)
			if svg, png := svgW-(plainSVGW-ui.LightTheme().FontSize), pngW-(plainPNGW-ui.LightTheme().FontSize); !sameSize(svg, 17) || !sameSize(png, 17) {
				t.Errorf("the SVG and PNG icons' boxes are %v and %v, want 17", svg, png)
			}
			if svg, png := iconHeights(t, tt, tk.Text); !inkFits(svg, 17) || !inkFits(png, 17) {
				t.Errorf("the SVG and PNG icons' ink is %v and %v rows, want what a box of 17 draws", svg, png)
			}
		}
	}
	plainSVGW, plainPNGW = iconButtonWidths(t, tt)
	check(false, nil)
	plainSVG, plainPNG := iconHeights(t, tt, ui.LightTheme().Text)
	tk := useSkin(t)
	tt.Frame()
	check(true, tk)
	offSkin()
	tt.Frame()
	check(false, nil)
	if svg, png := iconHeights(t, tt, ui.LightTheme().Text); svg != plainSVG || png != plainPNG || plainSVG == 17 {
		t.Errorf("after the skin, the icons are %v and %v high, want their plain %v and %v (not 17)", svg, png, plainSVG, plainPNG)
	}
}

// The tool strip's sizes grow with the text size.
func TestSkinToolStripFollowsTextScale(t *testing.T) {
	tk := useSkin(t)
	tt := formTester(t, skinToolForm(t))
	svg1, png1 := iconButtonWidths(t, tt) // icons of 17 (TestSkinToolStrip)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	bar := nodeOf(t, tt, ui.RoleToolbar, "").Bounds
	cut, cp, paste := nodeOf(t, tt, ui.RoleButton, "Cut").Bounds, nodeOf(t, tt, ui.RoleButton, "Copy").Bounds, nodeOf(t, tt, ui.RoleButton, "Paste").Bounds
	if got := cut.Y - bar.Y; !sameSize(got, 15) {
		t.Errorf("at 150 %%, %v above the controls, want 15", got)
	}
	if got := bar.Y + bar.H - (cut.Y + cut.H); !sameSize(got, 18+1) {
		t.Errorf("at 150 %%, %v below the controls, want 18 and the line", got)
	}
	// The padding stays, so each button grows by what its icon grows: 17 to
	// 25.5.
	svgW, pngW := iconButtonWidths(t, tt)
	if svg, png := svgW-svg1+17, pngW-png1+17; !sameSize(svg, 25.5) || !sameSize(png, 25.5) {
		t.Errorf("at 150 %%, the SVG and PNG icons' boxes are %v and %v, want 25.5", svg, png)
	}
	if svg, png := iconHeights(t, tt, tk.Text); !inkFits(svg, 25.5) || !inkFits(png, 25.5) {
		t.Errorf("at 150 %%, the SVG and PNG icons' ink is %v and %v rows, want what a box of 25.5 draws", svg, png)
	}
	if got := cp.X - (cut.X + cut.W); !sameSize(got, 15) {
		t.Errorf("at 150 %%, %v between two controls, want 15", got)
	}
	if got := paste.X - (cp.X + cp.W); !sameSize(got, 33) {
		t.Errorf("at 150 %%, %v across the separator, want 33", got)
	}
}

// skinStatusForm is a form with a status strip, and a view that keeps the
// theme in *th.
func skinStatusForm(th *ui.Theme) *Form {
	return NewForm("Shell", 800, 600).SetContent(Custom(func(c *ui.Context) ui.Element {
		*th = *c.Theme()
		return ui.Text("content")
	})).StatusStrip(StatusStrip(StatusLabel("Ready")))
}

// The status strip: with a skin, Chrome under its line of the theme's
// Border; without, as before skins.
func TestSkinStatusStrip(t *testing.T) {
	var th ui.Theme
	tt := formTester(t, skinStatusForm(&th))
	check := func(on bool, tk *skinhook.Tokens) {
		t.Helper()
		r := find(t, tt, "Ready")
		fill := ui.LightTheme().Background
		if on {
			fill = tk.Chrome
		}
		if c := skinPx(tt, 700, r.Y+r.H/2); !near(c, fill) {
			t.Errorf("skin %v: the strip is %v, want %v", on, c, fill)
		}
		if c, ok := statusLine(t, tt, fill); !ok || !near(c, th.Border) {
			t.Errorf("skin %v: the line above the strip is %v (found %v), want the theme's Border %v", on, c, ok, th.Border)
		}
	}
	check(false, nil)
	tk := useSkin(t)
	tt.Frame()
	check(true, tk)
	offSkin()
	tt.Frame()
	check(false, nil)
}

// Under High Contrast, the status strip's line is the theme's strengthened
// Border, and the tool strip's bottom BorderStrong mixed with Text.
func TestSkinLinesUnderHighContrast(t *testing.T) {
	tk := useSkin(t)
	var th ui.Theme
	f := skinStatusForm(&th).ToolStrip(ToolStrip(ToolButton("Cut")))
	tt := formTester(t, f)
	tt.SetPreferences(ui.Preferences{HighContrast: true, TextScale: 1})
	tt.Frame()
	if want := tk.Border.Mix(tk.Text, 0.45); th.Border != want {
		t.Fatalf("under High Contrast the theme's Border is %v, want %v", th.Border, want)
	}
	if c, ok := statusLine(t, tt, tk.Chrome); !ok || !near(c, th.Border) {
		t.Errorf("the status strip's line is %v (found %v), want the strengthened Border %v", c, ok, th.Border)
	}
	bar := nodeOf(t, tt, ui.RoleToolbar, "").Bounds
	if c, want := skinPx(tt, bar.X+bar.W-4, bar.Y+bar.H-0.5), tk.BorderStrong.Mix(tk.Text, 0.45); !near(c, want) {
		t.Errorf("the tool strip's bottom line is %v, want %v", c, want)
	}
}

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
