//go:build widget_unported

package widget

import (
	"testing"
	"time"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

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

// actionList is an empty ListBox whose empty state has a button.
func actionList() *ListBoxWidget[litem, string] {
	return newListBox().SetEmptyState(EmptyState("Trống", "Thêm một mục.").SetAction("Thêm", func() {})).SetSize(300, 150)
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

// builtFrame returns the frame of c, built: drawn 10 times first.
func builtFrame(c Control) func() {
	tt := ui.NewTester(content(ScrollPanel(c)), 1280, 800)
	for range 10 {
		tt.Frame()
	}
	return tt.Frame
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
		Shadow(0, 1, 2, 0, Fixed(ui.RGBA(0, 0, 0, 0.1))).Hover(NewStyle().Background(RoleSurfaceHover))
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

// Case 2: a wide label longer than every other does not widen the label
// column: the text box is where it is without the wide row.
func TestWideLabelLeavesTheColumn(t *testing.T) {
	alone := fieldBox(NewTester(t, Fields().Row("Tên", TextBox()), 400, 400), 0)
	tt := NewTester(t, Fields().Row("Tên", TextBox()).Row(wideLong, ListBox(skinRowKey, skinRowName).SetItems(skinRows)).Wide(), 400, 400)
	if tb := fieldBox(tt, 0); !approx(tb.X, alone.X) || !approx(tb.W, alone.W) {
		t.Errorf("the text box is %v beside a long wide label, %v without it", tb, alone)
	}
}

// The label of a row names its control for assistive technology.
func TestFieldsNameTheirUnportedControls(t *testing.T) {
	for _, stacked := range []bool{false, true} {
		for _, c := range []struct {
			name string
			w    Control
			role ui.AccessRole
		}{
			{"MaskedTextBox", MaskedTextBox("00-00"), ui.RoleTextField},
			{"TrackBar", TrackBar(0, 10), ui.RoleSlider},
			{"DateTimePicker", DateTimePicker().SetValue(time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC)), ui.RolePopUpButton},
		} {
			name := c.name
			if stacked {
				name += "/stacked"
			}
			t.Run(name, func(t *testing.T) {
				f := Fields().Row("Subject", c.w)
				if stacked {
					f.Stacked()
				}
				tt := tester(t, f)
				found := false
				for _, n := range tt.AccessAll() {
					if n.Role == c.role && n.Name == "Subject" {
						found = true
					}
				}
				if !found {
					t.Fatalf("no %d node named Subject among %q", c.role, fieldNodes(tt))
				}
			})
		}
	}
}
