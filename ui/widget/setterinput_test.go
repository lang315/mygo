package widget

import (
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/uihook"
	"github.com/egoist/mygo/ui"
)

// What the user does starts from the value a setter just gave the widget,
// before the window drew it: neither the setter's value nor the user's action
// is lost. No frame runs between the two.
func TestInputStartsFromWhatASetterJustSet(t *testing.T) {
	keys := func(ks ...ui.Key) func(tt *ui.Tester) {
		return func(tt *ui.Tester) {
			for _, k := range ks {
				tt.Key(0, k)
				tt.Frame()
			}
		}
	}
	text := func(s string) func(tt *ui.Tester) { return func(tt *ui.Tester) { tt.Type(s) } }
	click := func(name string) func(tt *ui.Tester) {
		return func(tt *ui.Tester) {
			if err := tt.Click(name); err != nil {
				t.Error(err)
			}
		}
	}
	opts := []Option{{"a", "Apple"}, {"b", "Banana"}, {"c", "Cherry"}, {"d", "Date"}}
	type row struct {
		name   string
		w      Control
		first  func(tt *ui.Tester) // what the user did before the setter
		set    func()
		do     func(tt *ui.Tester)
		got    func() any
		want   any
		nofoci bool // no focus first
	}
	num := func(name string, side bool, first func(*ui.Tester), v float64, do func(*ui.Tester), want float64) row {
		n := NumericUpDown(0, 100, 1).SetValue(5)
		if side {
			n.SideButtons()
		}
		return row{name: "NumericUpDown " + name, w: n, first: first, set: func() { n.SetValue(v) }, do: do, got: func() any { return n.Value() }, want: want}
	}
	tokens := func(name string, first func(*ui.Tester), set []string, do func(*ui.Tester), want ...string) row {
		k := TokenEdit("gamma").SetTokens("a", "b")
		return row{name: "TokenEdit " + name, w: k, first: first, set: func() { k.SetTokens(set...) }, do: do,
			got: func() any { return fmt.Sprintf("%q", k.Tokens()) }, want: fmt.Sprintf("%q", want)}
	}
	box := func(name string, do func(*ui.Tester), want string) row {
		b := TextBox().SetText("abc")
		return row{name: "TextBox " + name, w: b, first: keys(ui.KeyEnd), set: func() { b.SetText("xyz") }, do: do, got: func() any { return b.Text() }, want: want}
	}
	combo := func(name string, editable bool, first func(*ui.Tester), v string, do func(*ui.Tester), want string) row {
		c := ComboBox(opts...)
		if editable {
			c.Editable()
		}
		c.SetValue("a")
		return row{name: "ComboBox " + name, w: c, first: first, set: func() { c.SetValue(v) }, do: do, got: func() any { return c.Text() }, want: want}
	}
	menu := ComboBox(opts...).AddSubmenu("More", nil, Option{"m", "Mango"}).SetValue("a")
	titled := ComboBox(opts...).AddSection("Citrus", nil, Option{"l", "Lemon"}).SetSectionValue("Citrus", "ci").SetValue("ci")
	lines := MultilineTextBox().SetText("abc")
	item := func(name string, l *ListBoxWidget[litem, string], set func(*ListBoxWidget[litem, string]), do func(*ui.Tester), want string) row {
		return row{name: "ListBox " + name, w: l, set: func() { set(l) }, do: do, got: func() any { return fmt.Sprint(l.Selected(), l.Checked()) }, want: want}
	}
	node := func(name string, tv *TreeViewWidget[tnode, string], set func(*TreeViewWidget[tnode, string]), do func(*ui.Tester), want string) row {
		return row{name: "TreeView " + name, w: tv, set: func() { set(tv) }, do: do, got: func() any {
			k, _ := tv.Selected()
			return fmt.Sprint(k, " ", tv.Checked(), " ", tv.Expanded())
		}, want: want}
	}
	group, flat := RadioGroup(false, opts...), RadioGroup(false, opts...)
	one, two := RadioButton("One").SetChecked(true), RadioButton("Two")
	heard, other := RadioButton("One").SetChecked(true), RadioButton("Two")
	left, elsewhere := NumericUpDown(0, 100, 1).SetValue(5), TextBox().SetText("elsewhere")
	span := RangeSpin(0, 100, 0, 100, 1, "", "")
	pages := func(name string, do func(*ui.Tester), want int) row {
		n := TabControl().AddPage("A", Label("a")).AddPage("B", Label("b")).AddPage("C", Label("c"))
		return row{name: "TabControl " + name, w: n, set: func() { n.SetPage(1) }, do: do, got: func() any { return n.Page() }, want: want}
	}
	side := func(name string, do func(*ui.Tester), want string) row {
		s := Sidebar().Add("a", "A", Label("a")).Add("b", "B", Label("b")).Add("c", "C", Label("c"))
		return row{name: "Sidebar " + name, w: s, set: func() { s.Select("b") }, do: do, got: func() any { return s.Selected() }, want: want}
	}
	track, paged := TrackBar(0, 100).SetStep(10).SetValue(10), TrackBar(0, 100).SetStep(10).SetValue(10)
	twin := RangeTrackBar(0, 100).SetStep(1).SetValues(10, 90)
	stars := Rating(5).SetValue(1)
	bold, italic := CheckButton("Bold"), CheckButton("Italic")
	segs, shown := Segmented("A", "B", "C"), Segmented("A", "B", "C")
	find, clear := SearchBox().SetText("abc"), SearchBox()
	accKey := threeSections()
	navKey, navClick := mailBar(), mailBar()
	toolKey, toolClick := ToolButton("Bold").SetToggle(true), ToolButton("Wrap").SetToggle(true)
	split := SplitContainer(Label("a"), Label("b"))
	at := func(h int) time.Time { return time.Date(2026, 1, 5, h, 30, 0, 0, time.UTC) }
	clock := DateTimePicker().SetFormat(TimeOnly).SetValue(at(14))
	cal := MonthCalendar().SetValue(at(14))
	day := DateTimePicker().SetFormat(DateOnly).SetValue(at(14))
	updown := func(name string, do func(*ui.Tester), want string) row {
		d := DomainUpDown("Mon", "Tue", "Wed", "Thu", "Fri").SetSelectedIndex(1)
		return row{name: "DomainUpDown " + name, w: d, set: func() { d.SetSelectedIndex(3) }, do: do, got: func() any { return d.SelectedItem() }, want: want}
	}
	masked := MaskedTextBox("000-000")
	edit := ButtonEdit(EditButton{Kind: EditEllipsis}).SetText("abc")
	spanKey, spanClick := TimeSpanEdit().SetValue(time.Hour), TimeSpanEdit().SetValue(time.Hour)
	calc := CalcEdit().SetValue(5)
	pop := PopupEdit(CheckBox("Inside")).SetText("Columns")
	mru := TextBox().SetText("old").SetMRU(3)
	look, lookFind, lookLeft, lookRow := custLookUp().SetSelected(1), searchLookUp(), custLookUp(), searchLookUp()
	fontKey, fontClick, fontHold := newFontEdit(fontFamilies), newFontEdit(fontFamilies), newFontEdit(fontFamilies)
	lookHold := searchLookUp()
	fly := FlyoutPanel(Button("Owner").SetSize(200, 100), Label("Panel text"))
	reversed := func() []cust { c := custs(); return []cust{c[2], c[1], c[0]} }
	for _, r := range []row{
		num("Up", false, nil, 50, keys(ui.KeyUp), 51),
		num("Up twice", false, nil, 50, func(tt *ui.Tester) { tt.Key(0, ui.KeyUp); tt.Key(0, ui.KeyUp) }, 52),
		num("arrow", false, nil, 50, click("Increase"), 51),
		num("side button", true, nil, 50, click("Increase"), 51),
		num("Enter over a number out of range", false, text("420"), 50, keys(ui.KeyEnter), 50),
		tokens("Backspace", nil, []string{"x", "y", "z"}, keys(ui.KeyBackspace), "x", "y"),
		tokens("remove of a token gone", nil, []string{"x", "y", "z"}, click("Remove a"), "x", "y", "z"),
		tokens("Enter", text("q"), []string{"x", "y"}, keys(ui.KeyEnter), "x", "y", "q"),
		tokens("comma", text("q"), []string{"x", "y"}, text(","), "x", "y", "q"),
		tokens("pick", text("gam"), []string{"x", "y"}, click("gamma"), "x", "y", "gamma"),
		tokens("paste of lines", func(tt *ui.Tester) { tt.SetClipboard("l\nm") }, []string{"x"}, func(tt *ui.Tester) { tt.Command("paste") }, "x", "l", "m"),
		box("typing", text("1"), "xyz1"),
		box("Backspace", keys(ui.KeyBackspace), "xy"),
		box("composition", func(tt *ui.Tester) { tt.Compose("ê", 1); tt.Type("ê") }, "xyzê"),
		box("paste", func(tt *ui.Tester) { tt.SetClipboard("1"); tt.Command("paste") }, "xyz1"),
		{name: "MultilineTextBox typing", w: lines, first: keys(ui.KeyRight), set: func() { lines.SetText("xyz") }, do: text("1"), got: func() any { return lines.Text() }, want: "xyz1"},
		{name: "TextBox MRU", w: mru, set: func() { mru.SetText("new") }, do: keys(ui.KeyEnter), got: func() any { return fmt.Sprint(mru.suggestions) }, want: "[new]"},
		combo("keys of its list", false, nil, "c", keys(ui.KeyDown, ui.KeyDown, ui.KeyEnter), "Date"),
		combo("pick of what it showed", false, keys(ui.KeyDown), "c", keys(ui.KeyEnter), "Apple"),
		combo("click on what it showed", false, keys(ui.KeyDown), "c", click("Apple"), "Apple"),
		{name: "ComboBox with a submenu, click on what it showed", w: menu, first: keys(ui.KeyDown), set: func() { menu.SetValue("c") }, do: click("Apple"), got: func() any { return menu.Text() }, want: "Apple"},
		{name: "ComboBox, click on the section it showed", w: titled, first: keys(ui.KeyDown), set: func() { titled.SetValue("c") }, do: click("Citrus"), got: func() any { return titled.Text() }, want: "Citrus"},
		combo("editable, click on what it showed", true, keys(ui.KeyDown), "c", click("Apple"), "Apple"),
		combo("editable, typing", true, keys(ui.KeyEnd), "d", text("1"), "Date1"),
		{name: "RadioGroup", w: group, set: func() { group.SetValue("c") }, do: click("Apple"), got: func() any { return group.Value() }, want: "a", nofoci: true},
		{name: "RadioGroup key", w: flat, set: func() { flat.SetValue("c") }, do: func(tt *ui.Tester) { tt.Key(0, ui.KeyTab); tt.Key(0, ui.KeyDown) }, got: func() any { return flat.Value() }, want: "d", nofoci: true},
		{name: "RadioButton", w: VBox(0).Add(one, two), set: func() { two.SetChecked(true) }, do: click("One"), got: func() any { return one.Checked() }, want: true, nofoci: true},
		{name: "RadioButton by assistive technology", w: VBox(0).Add(heard, other), set: func() { other.SetChecked(true) }, do: func(tt *ui.Tester) {
			for _, n := range uihook.AccessTree(tt).Nodes {
				if n.Label == "One" {
					tt.AccessAction(n.ID, platform.AccessPress)
				}
			}
		}, got: func() any { return heard.Checked() }, want: true, nofoci: true},
		{name: "NumericUpDown left over a number out of range", w: VBox(0).Add(left, elsewhere), first: text("420"), set: func() { left.SetValue(50) }, do: func(tt *ui.Tester) {
			tt.ClickAt(ui.Point{X: 20, Y: 40})
		}, got: func() any { return left.Value() }, want: 50.0},
		pages("arrow", keys(ui.KeyRight), 2),
		pages("click on the tab it showed", click("A"), 0),
		side("arrow", keys(ui.KeyDown), "c"),
		side("click on the item it showed", click("A"), "a"),
		item("arrow", fruitBox(), func(l *ListBoxWidget[litem, string]) { l.SetSelected("c") }, keys(ui.KeyDown), "[d] []"),
		item("click on the item it showed", fruitBox().SetSelected("a"), func(l *ListBoxWidget[litem, string]) { l.SetSelected("c") }, click("Apple"), "[a] []"),
		item("Space", newChecked().SetItems(fruit).SetSelected("a"), func(l *ListBoxWidget[litem, string]) { l.SetChecked([]string{"a"}, true) }, keys(ui.KeySpace), "[a] []"),
		item("Cmd-click", fruitBox().Multi().SetSelected("a"), func(l *ListBoxWidget[litem, string]) { l.SetSelected("c") }, func(tt *ui.Tester) { clickWith(tt, ui.Cmd, "Date") }, "[c d] []"),
		node("arrow", fileTree().Expand("A"), func(tv *TreeViewWidget[tnode, string]) { tv.SetSelected("A1") }, keys(ui.KeyDown), "A2 [] [A]"),
		node("click on the node it showed", fileTree().SetSelected("A"), func(tv *TreeViewWidget[tnode, string]) { tv.SetSelected("B") }, click("Alpha"), "A [] []"),
		node("Space", fileTree().CheckBoxes().SetSelected("A"), func(tv *TreeViewWidget[tnode, string]) { tv.SetChecked([]string{"A"}, true) }, keys(ui.KeySpace), "A [] []"),
		node("Right after Collapse", fileTree().Expand("A").SetSelected("A"), func(tv *TreeViewWidget[tnode, string]) { tv.Collapse("A") }, keys(ui.KeyRight), "A [] [A]"),
		node("in columns, arrow", fileTree().SetColumns("Name", Column[tnode]{Title: "Key", Text: func(n *tnode) string { return n.id }}).Expand("A"), func(tv *TreeViewWidget[tnode, string]) { tv.SetSelected("A1") }, keys(ui.KeyDown), "A2 [] [A]"),
		node("in columns, click on the node it showed", fileTree().SetColumns("Name", Column[tnode]{Title: "Key", Text: func(n *tnode) string { return n.id }}).SetSelected("A"), func(tv *TreeViewWidget[tnode, string]) { tv.SetSelected("B") }, click("Alpha"), "A [] []"),
		{name: "DateTimePicker hours", w: clock, set: func() { clock.SetValue(at(9)) }, do: keys(ui.KeyUp), got: func() any { return clock.Value() }, want: at(10)},
		{name: "MonthCalendar click on a day", w: cal, set: func() { cal.SetValue(at(9)) }, do: click("January 12, 2026"), got: func() any { return cal.Value() }, want: at(9).AddDate(0, 0, 7), nofoci: true},
		{name: "DateTimePicker click on a day", w: day, first: keys(ui.KeyEnter), set: func() { day.SetValue(at(9)) }, do: click("January 12, 2026"), got: func() any { return day.Value() }, want: at(9).AddDate(0, 0, 7)},
		updown("Up", keys(ui.KeyUp), "Wed"),
		updown("arrow", click("Decrement"), "Fri"),
		{name: "MaskedTextBox typing", w: masked, first: text("12"), set: func() { masked.SetText("45") }, do: text("1"), got: func() any { return masked.Text() }, want: "451"},
		{name: "TimeSpanEdit Up", w: spanKey, first: keys(ui.KeyHome), set: func() { spanKey.SetValue(2 * time.Hour) }, do: keys(ui.KeyUp), got: func() any { return spanKey.Value() }, want: 3 * time.Hour},
		{name: "TimeSpanEdit Increase", w: spanClick, first: keys(ui.KeyHome), set: func() { spanClick.SetValue(2 * time.Hour) }, do: click("Increase"), got: func() any { return spanClick.Value() }, want: 3 * time.Hour},
		{name: "CalcEdit calculator", w: calc, set: func() { calc.SetValue(7) }, do: func(tt *ui.Tester) { tt.Key(ui.Alt, ui.KeyDown); tt.Frame(); tt.Type("+1=") }, got: func() any { return calc.Value() }, want: 8.0},
		{name: "PopupEdit click on the field", w: pop, set: func() { pop.ShowPopup() }, do: click("Columns"), got: func() any { return pop.IsOpen() }, want: false, nofoci: true},
		{name: "LookUpEdit typing", w: look, first: keys(ui.KeyEnd), set: func() { look.SetSelected(2) }, do: text("x"), got: func() any { mu.Lock(); defer mu.Unlock(); return look.input.value }, want: "Betax"},
		{name: "LookUpEdit search, Enter after SetItems", w: lookFind, first: keys(ui.KeyDown, ui.KeyDown), set: func() { lookFind.SetItems(reversed()) }, do: keys(ui.KeyDown, ui.KeyEnter), got: func() any { k, _ := lookFind.Selected(); return k }, want: 3},
		{name: "LookUpEdit left by a click", w: VBox(0).Add(lookLeft, Button("Other")), set: func() { lookLeft.SetSelected(1) }, do: click("Other"), got: func() any { return fmt.Sprint(lookLeft.Selected()) }, want: "1 true"},
		{name: "LookUpEdit search, click on a row after SetItems", w: lookRow, first: keys(ui.KeyDown), set: func() { lookRow.SetItems(reversed()) }, do: click("Acme"), got: func() any { return fmt.Sprint(lookRow.Selected()) }, want: "3 true"},
		{name: "FontEdit Enter after SetFixedPitchOnly", w: fontKey, first: keys(ui.KeyDown, ui.KeyDown, ui.KeyDown), set: func() { fontKey.SetFixedPitchOnly(true) }, do: keys(ui.KeyDown, ui.KeyEnter), got: func() any { return fontKey.Family() }, want: "Arcade Mono"},
		{name: "FontEdit click on a row after SetFixedPitchOnly", w: fontClick, first: keys(ui.KeyDown), set: func() { fontClick.SetFixedPitchOnly(true) }, do: click("Arcade Mono"), got: func() any { return fontClick.Family() }, want: "Arcade Mono"},
		{name: "FontEdit Enter after SetFamily keeps the highlight", w: fontHold, first: keys(ui.KeyDown, ui.KeyDown, ui.KeyDown), set: func() { fontHold.SetFamily("Gamma") }, do: keys(ui.KeyEnter), got: func() any { return fontHold.Family() }, want: "Arial"},
		{name: "LookUpEdit search, Enter after SetSelected keeps the highlight", w: lookHold, first: keys(ui.KeyDown, ui.KeyDown, ui.KeyDown), set: func() { lookHold.SetSelected(1) }, do: keys(ui.KeyEnter), got: func() any { k, _ := lookHold.Selected(); return k }, want: 2},
		{name: "FlyoutPanel Escape after ShowPopup", w: fly, set: func() { fly.ShowPopup() }, do: keys(ui.KeyEscape), got: func() any { return fly.IsOpen() }, want: false, nofoci: true},
		{name: "ButtonEdit typing", w: edit, first: keys(ui.KeyEnd), set: func() { edit.SetText("xyz") }, do: text("1"), got: func() any { return edit.Text() }, want: "xyz1"},
		{name: "SplitContainer", w: split, set: func() { split.SetSplitterPercent(30) }, do: keys(ui.KeyRight), got: func() any { return split.SplitterPercent() > 30 && split.SplitterPercent() < 40 }, want: true},
		{name: "TrackBar arrow", w: track, set: func() { track.SetValue(50) }, do: keys(ui.KeyRight), got: func() any { return track.Value() }, want: 60.0},
		{name: "TrackBar Page Up", w: paged, set: func() { paged.SetValue(50) }, do: keys(ui.KeyPageUp), got: func() any { return paged.Value() }, want: 60.0},
		{name: "RangeTrackBar arrow", w: twin, set: func() { twin.SetValues(30, 80) }, do: keys(ui.KeyRight), got: func() any { lo, hi := twin.Values(); return [2]float64{lo, hi} }, want: [2]float64{31, 80}},
		{name: "Rating arrow", w: stars, set: func() { stars.SetValue(3) }, do: keys(ui.KeyRight), got: func() any { return stars.Value() }, want: 4},
		{name: "CheckButton Space", w: bold, set: func() { bold.SetChecked(true) }, do: keys(ui.KeySpace), got: func() any { return bold.Checked() }, want: false},
		{name: "CheckButton click", w: italic, set: func() { italic.SetChecked(true) }, do: click("Italic"), got: func() any { return italic.Checked() }, want: false, nofoci: true},
		{name: "Segmented arrow", w: segs, set: func() { segs.SetSelected(1) }, do: keys(ui.KeyRight), got: func() any { return segs.Selected() }, want: 2},
		{name: "Segmented click on the segment it showed", w: shown, set: func() { shown.SetSelected(2) }, do: click("A"), got: func() any { return shown.Selected() }, want: 0, nofoci: true},
		{name: "SearchBox typing", w: find, first: keys(ui.KeyEnd), set: func() { find.SetText("xyz") }, do: text("1"), got: func() any { return find.Text() }, want: "xyz1"},
		{name: "SearchBox Escape", w: clear, set: func() { clear.SetText("xyz") }, do: keys(ui.KeyEscape), got: func() any { return clear.Text() }, want: ""},
		{name: "Accordion Enter", w: accKey, set: func() { accKey.SetOpen(0) }, do: keys(ui.KeyEnter), got: func() any { return accKey.Open() }, want: -1},
		{name: "NavBar Enter on a header", w: navKey, set: func() { navKey.SetGroupOpen(0, false) }, do: keys(ui.KeyEnter), got: func() any { return navKey.GroupOpen(0) }, want: true},
		{name: "NavBar click on the header it showed", w: navClick, set: func() { navClick.SetGroupOpen(0, false) }, do: click("Mail"), got: func() any { return navClick.GroupOpen(0) }, want: true, nofoci: true},
		{name: "ToolButton toggle Space", w: ToolStrip(toolKey), set: func() { toolKey.SetChecked(true) }, do: keys(ui.KeySpace), got: func() any { return toolKey.Checked() }, want: false},
		{name: "ToolButton toggle click", w: ToolStrip(toolClick), set: func() { toolClick.SetChecked(true) }, do: click("Wrap"), got: func() any { return toolClick.Checked() }, want: false, nofoci: true},
		{name: "RangeSpin", w: span, set: func() { span.SetValues(10, 20) }, do: click("maximum Increase"), got: func() any { lo, hi := span.Values(); return [2]float64{lo, hi} }, want: [2]float64{10, 21}, nofoci: true},
	} {
		t.Run(r.name, func(t *testing.T) {
			tt := ui.NewTester(content(r.w), 400, 400)
			tt.Frame()
			if !r.nofoci {
				tt.Key(0, ui.KeyTab)
			}
			if r.first != nil {
				r.first(tt)
			}
			tt.Frame()
			r.set()
			r.do(tt)
			tt.Frame()
			if got := r.got(); got != r.want {
				t.Errorf("got %v, want %v", got, r.want)
			}
		})
	}
}

// The setter's value reaches the program's handlers as the user's action does:
// one OnChange, with both in it.
func TestInputAfterASetterRunsOnChangeOnce(t *testing.T) {
	k := TokenEdit().SetTokens("a", "b")
	var seen [][]string
	k.OnChange(func() { seen = append(seen, k.Tokens()) })
	tt := tester(t, k)
	tt.Key(0, ui.KeyTab)
	k.SetTokens("x", "y", "z")
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	Update(func() {})
	if len(seen) != 1 || !slices.Equal(seen[0], []string{"x", "y"}) {
		t.Errorf("OnChange saw %q, want [x y] once", seen)
	}
}

// Setters in other goroutines while the user types, steps and picks: run under
// -race. Once all is done the window shows the widgets' values.
func TestInputWhileSettersRun(t *testing.T) {
	n, b, k := NumericUpDown(0, 1000, 1), TextBox(), TokenEdit().SetTokens("a")
	tt := NewTester(t, VBox(0).Add(n, b, k), 400, 300)
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range 2000 { // ends by itself: a Tester's frame runs what is posted until nothing is
			n.SetValue(float64(i % 500))
			b.SetText(strconv.Itoa(i))
			k.SetTokens("t"+strconv.Itoa(i), "last")
		}
	})
	for range 10 {
		tt.Key(0, ui.KeyTab)
		tt.Tester.Key(0, ui.KeyUp)
		tt.Tester.Type("7")
		tt.Tester.Key(0, ui.KeyBackspace)
		if err := tt.Tester.Click("Increase"); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	tt.Settle()
	fields := tt.FindAll(ByRole(ui.RoleTextField))
	if v := fields[0].Value(); v != strconv.Itoa(n.Int()) {
		t.Errorf("the number shows %s, its value is %v", v, n.Value())
	}
	if v := fields[1].Value(); v != b.Text() {
		t.Errorf("the box shows %q, its text is %q", v, b.Text())
	}
	for _, tok := range k.Tokens() {
		if !tt.Has(ByLabel("Remove " + tok)) {
			t.Errorf("no chip shows %s of %q", tok, k.Tokens())
		}
	}
}
