package widget

import (
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// skinTestTokens are tokens with Calm's sizes and colors far from the plain
// themes' and from each other, which near tells apart: Calm's own chrome
// and hover are 1 apart, and its card shadow 4 % black.
func skinTestTokens() *skinhook.Tokens {
	return &skinhook.Tokens{
		Chrome:         style.Hex("#ffd54f"),
		Background:     style.Hex("#ffffff"),
		Surface:        style.Hex("#ffffff"),
		Border:         style.Hex("#e91e63"),
		BorderStrong:   style.Hex("#3f51b5"),
		Text:           style.Hex("#202020"),
		SurfaceHover:   style.Hex("#4dd0e1"),
		SurfacePressed: style.Hex("#ff8a65"),
		CardShadow:     skinhook.Shadow{Y: 6, Blur: 2, Color: style.RGBA(0, 0, 0, 0.6)},

		ControlHeight: 36, RowHeight: 30, HeaderHeight: 30, TabHeight: 40,
		MenuBarStripHeight: 34, MenuBarItemHeight: 28, RadiusControl: 6, RadiusCard: 10,
		ToolbarPadTop: 10, ToolbarPadBottom: 12, ToolbarGap: 10, ToolbarGroupGap: 12,
		Icon: 16, ToolbarIcon: 17, CheckSize: 15, SwitchWidth: 40, SwitchHeight: 22,
		Caption: skinhook.Type{Size: 11, Weight: 400}, Label: skinhook.Type{Size: 12, Weight: 600},
		Heading: skinhook.Type{Size: 15, Weight: 600}, Title: skinhook.Type{Size: 20, Weight: 600},
	}
}

// inspected is the font size and weight the text label draws with, as the
// inspector shows them (to one decimal): its own, else the nearest
// ancestor's; 0 where none is set. ui 1.0's inspector has no computed
// values: it shows what a text draws with under "Drawn with", FontWeight
// only where something sets it.
func inspected(t *testing.T, tt *Tester, label string) (size float32, weight int) {
	t.Helper()
	if err := tt.Inspect(label); err != nil {
		t.Fatal(err)
	}
	texts := tt.Texts()
	i := slices.Index(texts, "Drawn with")
	if i < 0 {
		t.Fatalf("the inspector shows no text style: %q", texts)
	}
	for _, s := range texts[i:] {
		if v, ok := strings.CutPrefix(s, "FontSize: "); ok && size == 0 {
			f, err := strconv.ParseFloat(v, 32)
			if err != nil {
				t.Fatalf("font-size %q: %v", v, err)
			}
			size = float32(f)
		}
		if v, ok := strings.CutPrefix(s, "FontWeight: "); ok && weight == 0 {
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

// useSkin turns on the test tokens, in the hook and in the default themes as
// skin.Use does, until the test ends.
func useSkin(t *testing.T) *skinhook.Tokens {
	t.Helper()
	tk := skinTestTokens()
	th := ui.LightTheme()
	th.Background, th.Surface, th.Border, th.Text = tk.Background, tk.Surface, tk.Border, tk.Text
	skinhook.Set(tk, tk)
	skinhook.SetThemes(th, th)
	skinhook.Changed()
	t.Cleanup(offSkin)
	return tk
}

// offSkin turns the test tokens off.
func offSkin() {
	skinhook.Set(nil, nil)
	skinhook.SetThemes(nil, nil)
	skinhook.Changed()
}

// space is the plain theme's Space(n).
func space(n float32) float32 { return ui.LightTheme().Space(n) }

func sameSize(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }

func skinPx(tt *ui.Tester, x, y float32) color.RGBA { return tt.Image().RGBAAt(int(x), int(y)) }

// lineOf is the height of a line of text at the text size scale, on this
// platform: a label's.
func lineOf(t *testing.T, scale float32) float32 {
	t.Helper()
	tt := tester(t, Label("Xy"))
	tt.SetPreferences(ui.Preferences{TextScale: scale})
	tt.Frame()
	return find(t, tt, "Xy").H
}

// darkRows returns the first and the last pixel row of box holding a dark
// pixel: the ink of its text.
func darkRows(tt *ui.Tester, box ui.Rect) (first, last int) {
	first, last = -1, -1
	img := tt.Image() // ui 1.0's Image draws the frame again on each call
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X); x < int(box.X+box.W); x++ {
			if c := img.RGBAAt(x, y); int(c.R)+int(c.G)+int(c.B) < 300 {
				if first < 0 {
					first = y
				}
				last = y
				break
			}
		}
	}
	return first, last
}

// labeled returns the node labeled label, whatever its role.
func labeled(t *testing.T, tt *ui.Tester, label string) TestNode {
	t.Helper()
	for _, n := range nodesOf(tt) {
		if n.Label == label {
			return n
		}
	}
	t.Fatalf("no node labeled %q", label)
	return TestNode{}
}

// skinIcon is a square icon whose ink fills its box.
var skinIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><rect width="10" height="10" fill="currentColor"/></svg>`))

// iconHeights returns how high the SVG and the PNG icons of skinToolForm
// are, by their ink: the text's color, and red.
func iconHeights(t *testing.T, tt *ui.Tester, text style.Color) (svg, png int) {
	t.Helper()
	return inkHeight(tt, nodeOf(t, tt, ui.RoleButton, "Icon").Bounds, text), inkHeight(tt, nodeOf(t, tt, ui.RoleButton, "Picture").Bounds, style.RGB(255, 0, 0))
}

// iconButtonWidths returns the widths of skinToolForm's icon-only buttons:
// their padding, which Spacing sets and no skin or text size changes, and
// their square icon's laid-out box, as wide as it is high.
func iconButtonWidths(t *testing.T, tt *ui.Tester) (svg, png float32) {
	t.Helper()
	return nodeOf(t, tt, ui.RoleButton, "Icon").Bounds.W, nodeOf(t, tt, ui.RoleButton, "Picture").Bounds.W
}

// inkFits reports whether n rows of ink are what a box side high draws: a
// row counts only when the box covers it all (near is within 8), so at a
// sub-pixel offset the box fully covers floor(side)-1 to ceil(side) rows.
func inkFits(n int, side float32) bool {
	return float64(n) >= math.Floor(float64(side))-1 && float64(n) <= math.Ceil(float64(side))
}

// inkHeight is how many pixel rows of box hold ink of color c.
func inkHeight(tt *ui.Tester, box ui.Rect, c style.Color) int {
	n := 0
	img := tt.Image()
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X); x < int(box.X+box.W); x++ {
			if near(img.RGBAAt(x, y), c) {
				n++
				break
			}
		}
	}
	return n
}

// statusLine returns the color of the status strip's top line, the last row
// above its text that is not the strip's fill, scanning up from the text.
func statusLine(t *testing.T, tt *ui.Tester, fill style.Color) (color.RGBA, bool) {
	t.Helper()
	r := find(t, tt, "Ready")
	for y := int(r.Y) - 1; y > int(r.Y)-16; y-- {
		if c := tt.Image().RGBAAt(700, y); !near(c, fill) {
			return c, true
		}
	}
	return color.RGBA{}, false
}

// hasColor reports whether a pixel of color c is in the column x between y0
// and y1.
func hasColor(tt *ui.Tester, x float32, y0, y1 float32, c style.Color) bool {
	for y := int(y0); y <= int(y1); y++ {
		if near(tt.Image().RGBAAt(int(x), y), c) {
			return true
		}
	}
	return false
}

type skinRow struct{ ID, Name string }

var skinRows = []skinRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}

func skinRowKey(r *skinRow) string  { return r.ID }
func skinRowName(r *skinRow) string { return r.Name }

// skinMenuBar is a menu bar of two menus.
func skinMenuBar() *MenuBarWidget {
	return MenuBar(MenuItem{Text: "File", Children: []MenuItem{{Text: "Open"}}}, MenuItem{Text: "Edit", Children: []MenuItem{{Text: "Undo"}}})
}

// The header bar: with a skin, on Chrome, its height unchanged; without, as
// before skins.
func TestSkinHeaderBar(t *testing.T) {
	f := NewForm("Shell", 800, 600).SetContent(Label("content"))
	f.UseHeaderBar("")
	tt := formTester(t, f)
	plain := find(t, tt, "content").Y
	check := func(on bool, tk *skinhook.Tokens) {
		t.Helper()
		title := find(t, tt, "Shell")
		fill := ui.LightTheme().Background
		if on {
			fill = tk.Chrome
		}
		if c := skinPx(tt, 8, title.Y+title.H/2); !near(c, fill) {
			t.Errorf("skin %v: the header bar is %v, want %v", on, c, fill)
		}
		if y := find(t, tt, "content").Y; !sameSize(y, plain) {
			t.Errorf("skin %v: the content starts at %v, want %v: the bar's height changed", on, y, plain)
		}
	}
	check(false, nil)
	if plain < 32 {
		t.Fatalf("the content starts at %v, inside the header bar's least height of 32", plain)
	}
	tk := useSkin(t)
	tt.Frame()
	check(true, tk)
	offSkin()
	tt.Frame()
	check(false, nil)
}

// The menu bar: with a skin, the strip at least 34 on Chrome, its items at
// least 28 with their text centered, hovered in SurfacePressed (SurfaceHover
// is too near Calm's Chrome to show); without, as
// before skins.
func TestSkinMenuBar(t *testing.T) {
	tt := tester(t, skinMenuBar())
	line := lineOf(t, 1)
	var inkOff float32
	inkSet := false
	check := func(on bool, tk *skinhook.Tokens) {
		t.Helper()
		strip, item := nodeOf(t, tt, ui.RoleMenuBar, "").Bounds, nodeOf(t, tt, ui.RoleMenuItem, "File").Bounds
		wantItem, wantStrip, fill := line+2*space(1), line+2*space(1)+2*space(0.5), ui.LightTheme().Background
		if on {
			wantItem = max(28, line)
			wantStrip = max(34, wantItem+2*space(0.5))
			fill = tk.Chrome
		}
		if !sameSize(item.H, wantItem) || !sameSize(strip.H, wantStrip) {
			t.Errorf("skin %v: item %v and strip %v high, want %v and %v (line %v)", on, item.H, strip.H, wantItem, wantStrip, line)
		}
		// The text's ink is as far from the item's middle as without a skin,
		// where padding centers it: the font puts it a little off.
		first, last := darkRows(tt, item)
		d := float32(first+last+1)/2 - (item.Y + item.H/2)
		if !inkSet {
			inkOff, inkSet = d, true
		}
		if d-inkOff > 1 || inkOff-d > 1 {
			t.Errorf("skin %v: the text's ink (rows %d to %d) is %v off the item's middle, %v without a skin", on, first, last, d, inkOff)
		}
		if c := skinPx(tt, strip.X+strip.W-4, strip.Y+strip.H/2); !near(c, fill) {
			t.Errorf("skin %v: the strip is %v past its items, want %v", on, c, fill)
		}
		hover := ui.LightTheme().SurfaceHover
		if on {
			hover = tk.SurfacePressed
		}
		tt.MoveTo(ui.Point{X: item.X + item.W/2, Y: item.Y + item.H/2})
		tt.Frame()
		if c := skinPx(tt, item.X+3, item.Y+item.H/2); !near(c, hover) {
			t.Errorf("skin %v: the hovered item is %v, want %v", on, c, hover)
		}
		tt.MoveTo(ui.Point{X: strip.X + strip.W - 2, Y: strip.Y + strip.H + 100})
		tt.Frame()
	}
	check(false, nil)
	tk := useSkin(t)
	tt.Frame()
	check(true, tk)
	offSkin()
	tt.Frame()
	check(false, nil)
}

// The menu bar's strip and items grow with the text size.
func TestSkinMenuBarFollowsTextScale(t *testing.T) {
	useSkin(t)
	tt := tester(t, skinMenuBar())
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	strip, item := nodeOf(t, tt, ui.RoleMenuBar, "").Bounds, nodeOf(t, tt, ui.RoleMenuItem, "File").Bounds
	if want := max(42, lineOf(t, 1.5)); !sameSize(item.H, want) {
		t.Errorf("at 150 %%, the item is %v high, want %v", item.H, want)
	}
	if strip.H < 51-0.01 || strip.H < item.H {
		t.Errorf("at 150 %%, the strip is %v high around an item of %v, want at least 51", strip.H, item.H)
	}
}

// The tab strip: with a skin and no StripStyle, Chrome across the control
// and a line under it; an app's StripStyle replaces both; without a skin,
// as before skins.
func TestSkinTabStrip(t *testing.T) {
	nb := TabControl().AddPage("A", Label("page A")).AddPage("B", Label("page B"))
	tt := tester(t, nb)
	check := func(on bool, tk *skinhook.Tokens, fill style.Color, line bool) {
		t.Helper()
		b, p := find(t, tt, "B"), find(t, tt, "page A")
		x := b.X + b.W + 40
		if c := skinPx(tt, x, b.Y+b.H/2); !near(c, fill) {
			t.Errorf("skin %v: the strip past the last tab is %v, want %v", on, c, fill)
		}
		border := ui.LightTheme().Border
		if tk != nil {
			border = tk.Border
		}
		if got := hasColor(tt, x, b.Y+b.H/2, p.Y-1, border); got != line {
			t.Errorf("skin %v: a line under the strip is %v, want %v", on, got, line)
		}
	}
	plain := ui.LightTheme().Background
	check(false, nil, plain, false)
	tk := useSkin(t)
	tt.Frame()
	check(true, tk, tk.Chrome, true)
	red := style.RGB(200, 0, 0)
	nb.StripStyle(NewStyle().Background(Fixed(red)))
	tt.Frame()
	check(true, tk, red, false)
	nb.StripStyle()
	offSkin()
	tt.Frame()
	check(false, nil, plain, false)
}

// The card: with a skin, rounded by RadiusCard, CardShadow under
// it and a line of 1 around it; without, as before skins.
func TestSkinCard(t *testing.T) {
	card := Card().SetTitle(Label("title")).SetBody(Label("body"))
	card.SetAccessibleName("card")
	tt := tester(t, VBox(0).Add(card).SetSize(300, 0))
	check := func(on bool, tk *skinhook.Tokens) {
		t.Helper()
		r := nodeOf(t, tt, ui.RoleGroup, "card").Bounds
		page, surface, border := ui.LightTheme().Background, ui.LightTheme().Surface, ui.LightTheme().Border
		if on {
			page, surface, border = tk.Background, tk.Surface, tk.Border
		}
		// On the left edge, 3.5 down: outside a radius of 10, on the line of
		// the plain radius.
		corner := skinPx(tt, r.X+0.5, r.Y+3.5)
		if on && !near(corner, page) || !on && near(corner, page) {
			t.Errorf("skin %v: the left edge 3.5 down is %v (page %v)", on, corner, page)
		}
		if c := skinPx(tt, r.X+r.W/2, r.Y+0.5); !near(c, border) {
			t.Errorf("skin %v: the card's top line is %v, want %v", on, c, border)
		}
		if c := skinPx(tt, r.X+r.W/2, r.Y+r.H/2-1); !near(c, surface) && !hasColor(tt, r.X+r.W-6, r.Y+4, r.Y+r.H-4, surface) {
			t.Errorf("skin %v: the card is %v inside, want %v", on, c, surface)
		}
		below := skinPx(tt, r.X+r.W/2, r.Y+r.H+3)
		if shadow := !near(below, page); shadow != on {
			t.Errorf("skin %v: 3 under the card is %v, a shadow %v", on, below, shadow)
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

// The rows of list boxes and checked list boxes: with a skin, exactly
// Metrics.RowHeight, 45 at 150 %; without, as before skins.
func TestSkinListBoxRows(t *testing.T) {
	box := ListBox(skinRowKey, skinRowName).SetItems(skinRows).SetSize(200, 150)
	checked := CheckedListBox(skinRowKey, skinRowName).SetItems(skinRows).SetSize(200, 150)
	tt := tester(t, HBox(8).Add(box, checked))
	line := lineOf(t, 1)
	rows := func() (a, b TestNode) {
		t.Helper()
		for _, n := range nodesOf(tt) {
			if n.Role == ui.RoleListItem && n.Label == "Grace" {
				if a.ID == 0 {
					a = n
				} else {
					b = n
				}
			}
		}
		if a.ID == 0 || b.ID == 0 {
			t.Fatalf("no two list items Grace in %v", tt.Texts())
		}
		return a, b
	}
	check := func(on bool, want float32) {
		t.Helper()
		a, b := rows()
		if !on {
			want = line + 2*space(1)
			if !sameSize(a.Bounds.H, want) {
				t.Errorf("without a skin, the list box's row is %v, want %v", a.Bounds.H, want)
			}
			if b.Bounds.H < want-0.01 {
				t.Errorf("without a skin, the checked list box's row is %v, want at least %v", b.Bounds.H, want)
			}
			return
		}
		if !sameSize(a.Bounds.H, want) || !sameSize(b.Bounds.H, want) {
			t.Errorf("with a skin, the rows are %v and %v, want %v", a.Bounds.H, b.Bounds.H, want)
		}
	}
	check(false, 0)
	_, plainChecked := rows()
	useSkin(t)
	tt.Frame()
	check(true, 30)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	check(true, 45)
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	offSkin()
	tt.Frame()
	check(false, 0)
	if _, b := rows(); !sameSize(b.Bounds.H, plainChecked.Bounds.H) {
		t.Errorf("after the skin, the checked list box's row is %v, want its plain %v", b.Bounds.H, plainChecked.Bounds.H)
	}
}

// The rows of a list view in details and list modes: with a skin,
// max(Metrics.RowHeight, image + 8); the icon views keep their sizes;
// without, as before skins.
func TestSkinListViewRows(t *testing.T) {
	cols := []Column[skinRow]{{Title: "Name", Text: skinRowName}}
	views := map[ViewMode]*ListViewWidget[skinRow, string]{}
	box := HBox(8)
	for _, m := range []ViewMode{ViewDetails, ViewList, ViewSmallIcon, ViewLargeIcon} {
		lv := ListView(skinRowKey, cols...).SetRows(skinRows).SetView(m).SetSize(180, 200)
		lv.SetAccessibleName(m.String())
		views[m] = lv
		box.Add(lv)
	}
	tt := tester(t, box)
	// heights returns the height of the item Grace in each view, by its x.
	heights := func() map[ViewMode]float32 {
		t.Helper()
		out := map[ViewMode]float32{}
		var xs []TestNode
		for _, n := range nodesOf(tt) {
			if (n.Role == ui.RoleRow || n.Role == ui.RoleListItem) && n.Label == "Grace" {
				xs = append(xs, n)
			}
		}
		if len(xs) != 4 {
			t.Fatalf("%d items Grace, want 4", len(xs))
		}
		for _, m := range []ViewMode{ViewDetails, ViewList, ViewSmallIcon, ViewLargeIcon} {
			v := labeled(t, tt, m.String()).Bounds
			for _, n := range xs {
				if n.Bounds.X >= v.X && n.Bounds.X < v.X+v.W {
					out[m] = n.Bounds.H
				}
			}
		}
		return out
	}
	plain := heights()
	if !sameSize(plain[ViewList], 30) || !sameSize(plain[ViewSmallIcon], 30) || plain[ViewDetails] < space(8)-0.01 {
		t.Errorf("without a skin, the rows are %v, want list and small icons 30, details at least %v", plain, space(8))
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	plain15 := heights()
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	useSkin(t)
	tt.Frame()
	got := heights()
	for m, want := range map[ViewMode]float32{ViewDetails: 30, ViewList: 30, ViewSmallIcon: 30, ViewLargeIcon: plain[ViewLargeIcon]} {
		if !sameSize(got[m], want) {
			t.Errorf("with a skin, the %v row is %v, want %v", m, got[m], want)
		}
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	got = heights()
	// A skin's icons grow with the text: a small icon's item is the icon, 16
	// at 150 %, and its margin of 8.
	for m, want := range map[ViewMode]float32{ViewDetails: 45, ViewList: 45, ViewSmallIcon: 16*1.5 + 8, ViewLargeIcon: plain15[ViewLargeIcon]} {
		if !sameSize(got[m], want) {
			t.Errorf("with a skin at 150 %%, the %v row is %v, want %v", m, got[m], want)
		}
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	offSkin()
	tt.Frame()
	if after := heights(); after[ViewList] != plain[ViewList] || after[ViewDetails] != plain[ViewDetails] || after[ViewLargeIcon] != plain[ViewLargeIcon] {
		t.Errorf("after the skin, the rows are %v, want their plain %v", after, plain)
	}
}

// A list view's list mode with images of 48: its rows are image + 8, past
// Metrics.RowHeight, with a skin and without.
func TestSkinListViewRowsWithImages(t *testing.T) {
	lv := ListView(skinRowKey, Column[skinRow]{Title: "Name", Text: skinRowName}).SetRows(skinRows).
		SetView(ViewList).SetImageList(ImageList(48), skinRowKey).SetSize(180, 300)
	tt := tester(t, lv)
	if h := nodeOf(t, tt, ui.RoleListItem, "Grace").Bounds.H; !sameSize(h, 56) {
		t.Errorf("without a skin, the row is %v, want 56", h)
	}
	useSkin(t)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	if h := nodeOf(t, tt, ui.RoleListItem, "Grace").Bounds.H; !sameSize(h, 56) {
		t.Errorf("with a skin at 150 %%, the row is %v, want 56, past 45", h)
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
