package widget

import (
	"math"
	"testing"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// bar is a control h DIPs high, red from edge to edge, with text at its top
// left: tt.Find gives where the control starts, and a pixel where it ends.
func bar(text string, h float32) *CustomWidget {
	return Custom(func(c *ui.Context) ui.Element {
		return ui.Column().Style(style.Height(h), style.Background(style.RGB(255, 0, 0))).Children(func() { ui.Text(text) })
	})
}

// ink returns the first and last row in r, grown by 2 DIPs, that has a pixel
// unlike the page: where a label's glyphs are, as tt.Find gives the whole
// box of the label, which a cell stretches. A pixel is ink when a channel
// differs from the page's by more than 24, not when it is dark: how much of
// a glyph's pixel is covered depends on the platform's text rendering.
func ink(t *testing.T, tt *ui.Tester, r ui.Rect) (top, bottom float32) {
	t.Helper()
	img, bg := tt.Image(), page(tt)
	b := img.Bounds()
	x0, x1 := max(int(r.X)-2, b.Min.X), min(int(r.X+r.W)+2, b.Max.X)
	y0, y1 := max(int(r.Y)-2, b.Min.Y), min(int(r.Y+r.H)+2, b.Max.Y)
	differs := func(a, b uint8) bool { d := int(a) - int(b); return d > 24 || d < -24 }
	top, bottom = -1, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if c := img.RGBAAt(x, y); differs(c.R, bg.R) || differs(c.G, bg.G) || differs(c.B, bg.B) {
				if top < 0 {
					top = float32(y)
				}
				bottom = float32(y + 1)
				break
			}
		}
	}
	if top < 0 {
		t.Fatalf("no text in %v", r)
	}
	return top, bottom
}

func approx(a, b float32) bool { return math.Abs(float64(a-b)) < 1.01 }

func threeRows() *FieldsWidget {
	return Fields().Row("Name", bar("c1", 24)).Row("Email address", bar("c2", 24)).Row("Age", bar("c3", 24))
}

func TestFieldsTwoColumns(t *testing.T) {
	tt := tester(t, threeRows())
	n, e, a := find(t, tt, "Name"), find(t, tt, "Email address"), find(t, tt, "Age")
	if n.X != e.X || e.X != a.X {
		t.Fatalf("labels at x %v %v %v: want one x", n.X, e.X, a.X)
	}
	c1, c2, c3 := find(t, tt, "c1"), find(t, tt, "c2"), find(t, tt, "c3")
	if c1.X != c2.X || c2.X != c3.X {
		t.Fatalf("controls at x %v %v %v: want one x", c1.X, c2.X, c3.X)
	}
	// The label column is as wide as the widest label, and the gap is the
	// theme's 3 units (12 DIPs).
	if want := e.X + e.W + 12; !approx(c1.X, want) {
		t.Fatalf("controls at x %v, want %v: widest label %v wide plus 12", c1.X, want, e.W)
	}
	// Labels sit at the middle of their control's height.
	if top, bottom := ink(t, tt, e); math.Abs(float64((top+bottom)/2-(c2.Y+12))) > 3 {
		t.Fatalf("label text spans y %v to %v, its control's middle is %v", top, bottom, c2.Y+12)
	}
	// The control column takes the rest of the width: red to the right edge.
	if px := tt.Image().RGBAAt(798, int(c1.Y)+20); px.R < 200 || px.G > 50 {
		t.Fatalf("pixel at the right edge %v: the control does not fill the column", px)
	}
}

func TestFieldsStacked(t *testing.T) {
	tt := tester(t, threeRows().Stacked())
	for i, name := range []string{"Name", "Email address", "Age"} {
		l, c := find(t, tt, name), find(t, tt, []string{"c1", "c2", "c3"}[i])
		if l.Y+l.H > c.Y+0.5 || l.X != c.X {
			t.Fatalf("%s at %v, its control at %v: want the label above, at the same x", name, l, c)
		}
	}
	if px := tt.Image().RGBAAt(798, int(find(t, tt, "c1").Y)+20); px.R < 200 || px.G > 50 {
		t.Fatalf("pixel at the right edge %v: the control does not fill the width", px)
	}
	if a, b := find(t, tt, "c1"), find(t, tt, "Email address"); b.Y <= a.Y {
		t.Fatalf("the second row at %v is not below the first control at %v", b, a)
	}
}

// A control much taller than its label: the label sits at its middle, and
// its own VAlign moves it.
func TestFieldsLabelsAreCenteredAgainstTheirControl(t *testing.T) {
	f := Fields().Row("Name", bar("tall", 80)).Row("Top", bar("tall2", 80))
	f.Label(1).VAlign(Start)
	tt := tester(t, f)
	tall := find(t, tt, "tall")
	if top, bottom := ink(t, tt, find(t, tt, "Name")); math.Abs(float64((top+bottom)/2-(tall.Y+40))) > 3 {
		t.Fatalf("label text spans y %v to %v, its control's middle is %v", top, bottom, tall.Y+40)
	}
	if top, _ := ink(t, tt, find(t, tt, "Top")); top > find(t, tt, "tall2").Y+8 {
		t.Fatalf("VAlign(Start) label's text starts at y %v, its control at %v", top, find(t, tt, "tall2").Y)
	}
}

func TestFieldsGap(t *testing.T) {
	tt := tester(t, threeRows().Gap(10, 20))
	e := find(t, tt, "Email address")
	if want := e.X + e.W + 20; !approx(find(t, tt, "c1").X, want) {
		t.Fatalf("controls at x %v, want %v: a column gap of 20", find(t, tt, "c1").X, want)
	}
	if step := find(t, tt, "c2").Y - find(t, tt, "c1").Y; !approx(step, 24+10) {
		t.Fatalf("rows %v apart, want the control's 24 plus the row gap 10", step)
	}
}

func TestFieldsHiddenRowTakesNoSpace(t *testing.T) {
	c2 := bar("c2", 24)
	f := Fields().Row("Name", bar("c1", 24)).Row("Email address", c2).Row("Age", bar("c3", 24)).Row("Nothing", nil)
	tt := tester(t, f)
	before := find(t, tt, "c3").Y
	if tt.HasText("Nothing") {
		t.Fatal("a row without a control is shown")
	}
	c2.SetVisible(false)
	tt.Frame()
	if tt.HasText("Email address") || tt.HasText("c2") {
		t.Fatalf("a hidden row shows: %q", tt.Texts())
	}
	// The row and its gap are gone: the third row moved up by both.
	if got := find(t, tt, "c3").Y; !approx(before-got, 24+8) {
		t.Fatalf("third row moved up by %v, want a row and its gap, 32", before-got)
	}
	c2.SetVisible(true)
	tt.Frame()
	if got := find(t, tt, "c3").Y; !approx(got, before) || !tt.HasText("Email address") {
		t.Fatalf("shown again: third row at %v, was %v; texts %q", got, before, tt.Texts())
	}
}

func TestFieldsLabelsStyleAsLabels(t *testing.T) {
	plain := find(t, tester(t, threeRows()), "Email address").W
	f := threeRows()
	f.Label(1).Bold()
	if got := find(t, tester(t, f), "Email address").W; got <= plain {
		t.Fatalf("a bold label is %v wide, plain %v", got, plain)
	}
	if f.Label(-1) != nil || f.Label(3) != nil || f.Label(0) == nil {
		t.Fatal("Label(i) must be nil out of range and a label inside")
	}
}

// A styled label is as wide as its text, not as its column.
func TestFieldsLabelsHugTheirText(t *testing.T) {
	red := style.RGB(255, 0, 0)
	for _, stacked := range []bool{false, true} {
		f := threeRows()
		if stacked {
			f.Stacked()
		}
		f.Label(2).Background(red) // "Age", narrower than "Email address"
		tt := tester(t, f)
		age, wide := find(t, tt, "Age"), find(t, tt, "Email address")
		y := int(age.Y) + 1
		if !near(tt.Image().RGBAAt(int(age.X)+1, y), red) {
			t.Fatalf("stacked %v: the label's own background is not drawn at its text", stacked)
		}
		x := int(wide.X + wide.W - 2) // the end of the column, or well past the text
		if stacked {
			x = 300
		}
		if near(tt.Image().RGBAAt(x, y), red) {
			t.Fatalf("stacked %v: the label's background reaches x %d, past its text", stacked, x)
		}
	}
}

func TestFieldsLabelAlignmentIsTheLabels(t *testing.T) {
	f := threeRows()
	f.Label(2).Align(End) // "Age", the shortest: right-aligned in the column
	tt := tester(t, f)
	if age, name := find(t, tt, "Age"), find(t, tt, "Name"); age.X <= name.X {
		t.Fatalf("Age at x %v, Name at %v: Align(End) must move it right", age.X, name.X)
	}
}

func TestFieldsHiddenLabelKeepsTheControlInItsColumn(t *testing.T) {
	f := threeRows()
	tt := tester(t, f)
	want, y := find(t, tt, "c1").X, find(t, tt, "c1").Y
	f.Label(0).SetVisible(false) // not the widest: the column keeps its width
	tt.Frame()
	if tt.HasText("Name") {
		t.Fatal("the label is still shown")
	}
	if c1, c2 := find(t, tt, "c1"), find(t, tt, "c2"); c1.X != want || c2.X != want || c1.Y != y {
		t.Fatalf("controls moved: c1 at %v, c2 at %v; want x %v and c1 still at y %v", c1, c2, want, y)
	}
}

func TestFieldsIsAControl(t *testing.T) {
	plain := find(t, tester(t, threeRows()), "Name").X
	styled := find(t, tester(t, threeRows().Apply(NewStyle().Padding(3))), "Name").X
	if styled < plain+11 {
		t.Fatalf("Apply(Padding(3)) moved the first label from %v to %v, want 12 right", plain, styled)
	}
	var _ Control = Fields()
	tt := tester(t, VBox(0).Add(threeRows().Align(Start), Label("after")))
	if !tt.HasText("after") || !tt.HasText("Name") {
		t.Fatalf("not shown in a box: %q", tt.Texts())
	}
}

func TestFieldsRowsAddedWhileFramesBuild(t *testing.T) {
	f := Fields()
	tt := tester(t, f)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 100 {
			f.Row("L", Label("x"))
		}
	}()
	for range 20 {
		tt.Frame()
	}
	<-done
	tt.Frame()
	if !tt.HasText("L") {
		t.Fatalf("not shown: %q", tt.Texts())
	}
}

// A row hidden when its window first draws, as an error row is until there
// is an error, still tells the window when it shows: Fields holds what it
// does not build, as a box does.
func TestShowingAFieldsRowHiddenFromTheStartRedrawsItsWindow(t *testing.T) {
	for _, stacked := range []bool{false, true} {
		for _, what := range []string{"control", "label"} {
			ctl := Label("error").SetVisible(what != "control")
			f := Fields().Row("Name", Label("shown")).Row("Err", ctl)
			if stacked {
				f.Stacked()
			}
			if what == "label" {
				f.Label(1).SetVisible(false)
			}
			_, w := showFrame(t, VBox(0).Add(f))
			redrawn := recordInvalidations(t)
			if what == "control" {
				ctl.SetVisible(true)
			} else {
				f.Label(1).SetVisible(true)
			}
			t.Logf("stacked %v, hidden %s", stacked, what)
			wantRedrawn(t, redrawn(), w)
		}
	}
}

// A stacked form lays its children out down a column, whatever the box
// around it: a control's Align(End) is at the end of the form's width.
func TestFieldsStackedInAnHBoxAlignsAcrossItsColumn(t *testing.T) {
	const long = "A much longer label here"
	tt := tester(t, HBox(0).Add(Fields().Stacked().Row(long, Label("x").Align(End))))
	l, x := find(t, tt, long), find(t, tt, "x")
	if x.X < l.X+l.W/2 {
		t.Fatalf("the control is at x %v, the label spans %v to %v: Align(End) must put it at the end", x.X, l.X, l.X+l.W)
	}
}

// In two columns a control's VAlign and expansion are along its row.
func TestFieldsGridControlsAlignDownTheirRow(t *testing.T) {
	f := Fields().Row("Tall", Label("v").VAlign(End))
	f.Label(0).TextSize(XXXL)
	tt := tester(t, f)
	l, v := find(t, tt, "Tall"), find(t, tt, "v")
	// The ink, not v's box: a control that is not placed is stretched over
	// the row, and its box reaches the bottom too.
	if top, _ := ink(t, tt, v); top < l.Y+l.H/2 {
		t.Fatalf("the control's text starts at y %v in a row from %v to %v: VAlign(End) must put it at the bottom", top, l.Y, l.Y+l.H)
	}
}

func TestFieldsStackedLabelIsOneUnitAboveItsControl(t *testing.T) {
	tt := tester(t, Fields().Stacked().Row("Name", bar("c1", 24)))
	if gap := find(t, tt, "c1").Y - (find(t, tt, "Name").Y + find(t, tt, "Name").H); !approx(gap, 4) {
		t.Fatalf("a stacked label is %v above its control, want the theme's unit, 4", gap)
	}
}

func TestFieldsRowWithAControlTheFormHasIsNotAdded(t *testing.T) {
	c := bar("c1", 24)
	f := Fields().Row("First", c).Row("Second", c)
	if f.Label(1) != nil {
		t.Fatal("a control in two rows")
	}
	if tt := tester(t, f); tt.HasText("Second") || !tt.HasText("First") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

const longLine = "The quick brown fox jumps over the lazy dog while the careful reader checks that every word of this sentence stays in view."

// Rounds 2 and 3: a TabControl is selectable, as in WinForms: its tab headers
// take the focus, so a key aimed at a box with a TabControl of only labels
// focuses the header, and not the later row of the same key.
func TestRowKeyOfABoxWithATabControlOfOnlyLabelsFocusesItsTab(t *testing.T) {
	withMac(t, false)
	panel := HBox(0).Add(TabControl().AddPage("p", Label("a")))
	tt := formOf(t, Fields().Row("&Kind", panel).Row("&Key", TextBox()))
	altKey(tt, ui.KeyK)
	if !tabFocused(tt) {
		t.Error("Alt+K did not focus the tab header")
	}
	if tt.Find(ByRole(ui.RoleTextField)).Focused() {
		t.Error("Alt+K focused the text box of the second row")
	}
}

// Round 3: the same TabControl as the row's control, in no box.
func TestRowKeyOfATabControlOfOnlyLabelsFocusesItsTab(t *testing.T) {
	withMac(t, false)
	tt := formOf(t, Fields().Row("&K", TabControl().AddPage("p", Label("a"))))
	altKey(tt, ui.KeyK)
	if !tabFocused(tt) {
		t.Error("Alt+K did not focus the tab header")
	}
}

// Round 3: a leaf in the TabControl's page comes first, as in a box. (WinForms
// would focus the TabControl itself; the leaf-first rule is the box's.)
func TestRowKeyOfATabControlWithATextBoxFocusesTheTextBox(t *testing.T) {
	withMac(t, false)
	tt := formOf(t, Fields().Row("&K", TabControl().AddPage("p", TextBox())))
	altKey(tt, ui.KeyK)
	if !tt.Find(ByRole(ui.RoleTextField)).Focused() {
		t.Error("Alt+K did not focus the text box in the page")
	}
	if tabFocused(tt) {
		t.Error("Alt+K focused the tab header")
	}
}

// Round 1, A: the empty state's button is inside the list, not a target of
// the box around it.
func TestRowKeyOfABoxWithAListWithAnEmptyStateActionFocusesTheList(t *testing.T) {
	calmOff()
	withMac(t, false)
	tt := formOf(t, Fields().Row("&K", HBox(0).Add(actionList())))
	altKey(tt, ui.KeyK)
	if !focusInList(tt.Tester) {
		t.Error("Alt+K did not focus the list")
	}
	if tt.Find(ByLabel("Thêm")).Focused() {
		t.Error("Alt+K focused the empty state's button")
	}
}

// Round 1, B: the same list as the row's control, in no box.
func TestRowKeyOfAListWithAnEmptyStateActionFocusesTheList(t *testing.T) {
	calmOff()
	withMac(t, false)
	tt := formOf(t, Fields().Row("&K", actionList()))
	altKey(tt, ui.KeyK)
	if !focusInList(tt.Tester) {
		t.Error("Alt+K did not focus the list")
	}
	if tt.Find(ByLabel("Thêm")).Focused() {
		t.Error("Alt+K focused the empty state's button")
	}
}

// B: a frame of rows whose labels have an Align beside an action allocates
// nothing.
func TestLabelAlignBesideAnActionAllocatesNothing(t *testing.T) {
	for range 300 {
		Label("")
	}
	for name, lay := range fieldsKinds {
		f := actionForm(lay, func() Control { return Button("+") })
		for i := range 20 {
			f.Label(i).Align(Center)
		}
		if n := allocrun.Least(30, builtFrame(f)); n != 0 {
			t.Errorf("%s: %v allocations in a frame, want 0", name, n)
		}
	}
}

// Case 1, the radius: with no skin a card's corner is drawn exactly as a
// Card's, which is rounded by the theme's Radius, with the same line and
// fill: their top left 12 by 12 pixels match.
func TestSettingsCardsTakeTheThemesRadius(t *testing.T) {
	f := NewTester(t, Fields().SettingsRows().Row("One", wbar("c1", 60, 24)), 400, 300)
	card := Card().SetBody(wbar("c1", 60, 24))
	card.SetAccessibleName("card")
	k := tester(t, VBox(0).Add(card).SetSize(400, 0))
	r := nodeOf(t, k, ui.RoleGroup, "card").Bounds
	if r.X != 0 || r.Y != 0 {
		t.Fatalf("the Card is at %v, want at the corner of its window", r)
	}
	ks := cardsOf(t, f.Tester, cardX, ui.LightTheme().Border)
	if len(ks) != 1 || ks[0].top != 0 {
		t.Fatalf("cards %+v, want one at the top", ks)
	}
	a, b := f.Image(), k.Image()
	for y := range 12 {
		for x := range 12 {
			if pa, pb := a.RGBAAt(x, y), b.RGBAAt(x, y); pa != pb {
				t.Fatalf("at (%d, %d) the settings card is %v, a Card %v: not rounded by the theme's Radius %v", x, y, pa, pb, ui.LightTheme().Radius)
			}
		}
	}
}

// Review Focus 4: a list in a settings row stays inside its card's padding.
func TestSettingsCardsListStaysInside(t *testing.T) {
	lb := ListBox(skinRowKey, skinRowName).SetItems(skinRows)
	f := Fields().SettingsRows().Section("People").Row("Members", lb)
	tt := NewTester(t, f, 400, 400)
	b := tt.Find(ByRole(ui.RoleList)).Bounds()
	if b.X < 1+space(3)-0.5 || b.X+b.W > 400-1-space(3)+0.5 {
		t.Errorf("the list %v leaves the card's padding, [%v, %v]", b, 1+space(3), 400-1-space(3))
	}
}

// A settings form, once built, allocates per row no more in a frame than a
// plain form of the same controls: the slope, 200 rows less 100, per row.
// With no skin, in sections of 5; under a skin with a SettingsRowHeight and
// a SettingsCard look of hover and shadow, in sections of one row, so that a
// card's own allocation would show.
func TestSettingsCardsAllocateNoMoreThanAPlainForm(t *testing.T) {
	slopes := func(per int) (plain, cards float64) {
		plain = (settingsAllocs(200, per, false) - settingsAllocs(100, per, false)) / 100
		cards = (settingsAllocs(200, per, true) - settingsAllocs(100, per, true)) / 100
		return
	}
	plain, cards := slopes(5)
	t.Logf("no skin: %.2f allocations per settings row in a frame, %.2f per plain row", cards, plain)
	if cards > plain+0.2 {
		t.Errorf("no skin: %.2f allocations per settings row in a frame, %.2f per plain row", cards, plain)
	}

	tk := useSkin(t)
	tk.SettingsRowHeight = 56
	look := NewStyle().Radius(2).BorderWidth(2).BorderColor(RoleBorderStrong).
		Shadow(0, 1, 2, 0, Fixed(style.RGBA(0, 0, 0, 0.1))).Hover(NewStyle().Background(RoleSurfaceHover))
	var looks [skinhook.NumKinds]any
	looks[skinhook.KindSettingsCard] = &look
	skinhook.SetLooks(&looks)
	t.Cleanup(func() { skinhook.SetLooks(nil) })
	plain, cards = slopes(1)
	t.Logf("skin and look, a card a row: %.2f allocations per settings row in a frame, %.2f per plain row", cards, plain)
	if cards > plain+0.2 {
		t.Errorf("skin and look, a card a row: %.2f allocations per settings row in a frame, %.2f per plain row", cards, plain)
	}
}

// Case 1: in the plain grid a wide row's label starts where the other
// labels do, and its control spans both columns, from the labels' edge to
// the controls'; the rows after it keep the shared label column.
func TestWideRowSpansTheGrid(t *testing.T) {
	f := Fields().Row("Tên", TextBox()).Row(wideKeys, ListBox(skinRowKey, skinRowName).SetItems(skinRows)).Wide().
		Row("Mã", TextBox())
	tt := NewTester(t, f, 400, 400)
	name, keys := find(t, tt.Tester, "Tên"), find(t, tt.Tester, wideKeys)
	tb, list, tb2 := fieldBox(tt, 0), wideList(tt), fieldBox(tt, 1)
	if !approx(keys.X, name.X) {
		t.Errorf("the wide label at x %v, %q at %v", keys.X, "Tên", name.X)
	}
	// The label is as wide as its text, as a stacked label, not the row.
	if keys.W > 100 {
		t.Errorf("the wide label %v is wider than its text", keys)
	}
	if !approx(list.X, 0) || !approx(list.X+list.W, 400) || !approx(list.X+list.W, tb.X+tb.W) {
		t.Errorf("the list %v, want from 0 to the text box's right edge %v (400)", list, tb.X+tb.W)
	}
	if list.Y < keys.Y+keys.H-0.5 {
		t.Errorf("the list %v is not under its label %v", list, keys)
	}
	if !approx(tb2.X, tb.X) || tb.X < name.X+name.W {
		t.Errorf("the text boxes at x %v and %v, want both beside the label column", tb.X, tb2.X)
	}
}

// Case 2: a wide label longer than every other does not widen the label
// column: the text box is where it is without the wide row.
func TestWideLabelLeavesTheColumn(t *testing.T) {
	alone := fieldBox(NewTester(t, Fields().Row("Tên", TextBox()), 400, 400), 0)
	tt := NewTester(t, Fields().Row("Tên", TextBox()).Row(wideLong, ListBox(skinRowKey, skinRowName).SetItems(skinRows)).Wide(), 400, 400)
	if tb := fieldBox(tt, 0); !approx(tb.X, alone.X) || !approx(tb.W, alone.W) {
		t.Errorf("the text box is %v beside a long wide label, %v without it", tb, alone)
	}
}

// A form of wide rows, once built, allocates per row no more in a frame than
// the same form without Wide: the slope, 200 rows less 100, per row.
func TestWideAllocatesNoMore(t *testing.T) {
	plain := (wideAllocs(200, false) - wideAllocs(100, false)) / 100
	wide := (wideAllocs(200, true) - wideAllocs(100, true)) / 100
	t.Logf("%.2f allocations per wide row in a frame, %.2f per ordinary row", wide, plain)
	if wide > plain+0.2 {
		t.Errorf("%.2f allocations per wide row in a frame, %.2f per ordinary row", wide, plain)
	}
	// testing.AllocsPerRun on a built form of wide rows: as few as without
	// (none, here), but for one of the runtime's or another goroutine's.
	build := func(wide bool) func() {
		f := Fields().SettingsRows()
		for range 20 {
			f.Row("Name", MultilineTextBox()).Describe("As the account shows it.")
			if wide {
				f.Wide()
			}
		}
		tt := ui.NewTester(content(ScrollPanel(f)), 1280, 800)
		for range 10 {
			tt.Frame()
		}
		return tt.Frame
	}
	p, w := allocrun.Least(20, build(false)), allocrun.Least(20, build(true))
	t.Logf("AllocsPerRun: %.1f with 20 wide rows, %.1f without", w, p)
	if w > p+1 {
		t.Errorf("AllocsPerRun: %.1f with 20 wide rows, %.1f without", w, p)
	}
}

// actionList is an empty ListBox whose empty state has a button.
func actionList() *ListBoxWidget[litem, string] {
	return newListBox().SetEmptyState(EmptyState("Trống", "Thêm một mục.").SetAction("Thêm", func() {})).SetSize(300, 150)
}

// builtFrame returns the frame of c, built: drawn 10 times first.
func builtFrame(c Control) func() {
	tt := ui.NewTester(content(ScrollPanel(c)), 1280, 800)
	for range 10 {
		tt.Frame()
	}
	return tt.Frame
}

// settingsAllocs returns the allocations of a frame of a form of n rows of
// text boxes with a tooltip, in sections of per rows: settings rows with a
// description each, or a plain form.
func settingsAllocs(n, per int, settings bool) float64 {
	f := Fields()
	if settings {
		f.SettingsRows()
	}
	for i := range n {
		if i%per == 0 {
			f.Section("Section")
		}
		f.Row("Name", TextBox().SetTooltip("Shown to others."))
		if settings {
			f.Describe("As the account shows it.")
		}
	}
	tt := ui.NewTester(content(ScrollPanel(f)), 1280, 800)
	for range 10 {
		tt.Frame()
	}
	return allocrun.Least(30, tt.Frame)
}

// tabFocused reports whether the tab headers (their list, or a tab) have the
// focus.
func tabFocused(tt *Tester) bool {
	for _, n := range tt.Tester.AccessAll() {
		if n.Focused && (n.Role == ui.RoleTabList || n.Role == ui.RoleTab) {
			return true
		}
	}
	return false
}

// wideAllocs returns the allocations of a frame of a form of n rows of
// multiline text boxes, in cards of 5, described, wide or not.
func wideAllocs(n int, wide bool) float64 {
	f := Fields().SettingsRows()
	for i := range n {
		if i%5 == 0 {
			f.Section("Section")
		}
		f.Row("Name", MultilineTextBox().SetTooltip("Shown to others.")).Describe("As the account shows it.")
		if wide {
			f.Wide()
		}
	}
	tt := ui.NewTester(content(ScrollPanel(f)), 1280, 800)
	for range 10 {
		tt.Frame()
	}
	return allocrun.Least(30, tt.Frame)
}

// Review Focus 4: a built form with actions allocates nothing in a frame, in
// each layout. A link allocates once a frame wherever it is (ui.Link's own,
// before P2h): in a form, the same as in a box.
func TestActionAllocatesNothingInAFrame(t *testing.T) {
	// Widget ids past 255, as in an app: Go boxes a smaller integer with no
	// allocation, a larger one with one.
	for range 300 {
		Label("")
	}
	button := func() Control { return Button("+") }
	for name, lay := range map[string]func(*FieldsWidget) *FieldsWidget{
		"grid":     func(f *FieldsWidget) *FieldsWidget { return f },
		"stacked":  func(f *FieldsWidget) *FieldsWidget { return f.Stacked() },
		"settings": func(f *FieldsWidget) *FieldsWidget { return f.SettingsRows() },
	} {
		for _, act := range []func() Control{nil, button} {
			frame := builtFrame(actionForm(lay, act))
			if n := allocrun.Least(30, frame); n != 0 {
				t.Errorf("%s, action %v: %v allocations in a frame, want 0", name, act != nil, n)
			}
			if n := allocrun.Least(20, frame); n >= 1 {
				t.Errorf("%s, action %v: AllocsPerRun %v, want 0", name, act != nil, n)
			}
		}
	}
	links := VBox(0)
	for range 20 {
		links.Add(LinkLabel("Help", "https://example.com"))
	}
	inBox := allocrun.Least(30, builtFrame(links))
	inForm := allocrun.Least(30, builtFrame(actionForm(fieldsKinds["grid"], func() Control { return LinkLabel("Help", "https://example.com") })))
	t.Logf("20 links: %v allocations a frame in a box, %v in a form", inBox, inForm)
	if inForm != inBox {
		t.Errorf("20 links: %v allocations a frame in a form, %v in a box", inForm, inBox)
	}
}

// Review Focus 3: a list in a wide row of a card fills the card's inside,
// not past its padding.
func TestWideListFillsTheCard(t *testing.T) {
	f := Fields().SettingsRows().Row("A", Switch()).Row("Members", ListBox(skinRowKey, skinRowName).SetItems(skinRows)).Wide()
	tt := NewTester(t, f, 400, 400)
	if b := wideList(tt); !approx(b.X, cardLeft) || !approx(b.X+b.W, cardRight) {
		t.Errorf("the list %v, want from %v to %v", b, cardLeft, cardRight)
	}
	lv := ListView(skinRowKey, Column[skinRow]{Title: "Name", Text: skinRowName}).SetRows(skinRows)
	g := Fields().SettingsRows().Row("A", Switch()).Row("People", lv).Wide()
	tg := NewTester(t, g, 400, 400)
	if b := nodeOf(t, tg.Tester, ui.RoleTable, "People").Bounds; !approx(b.X, cardLeft) || !approx(b.X+b.W, cardRight) {
		t.Errorf("the list view %v, want from %v to %v", b, cardLeft, cardRight)
	}
}
