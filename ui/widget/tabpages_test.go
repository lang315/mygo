package widget

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// pageHosts are a TabControl and a Sidebar of three pages, with what shows
// page i of each.
var pageHosts = []struct {
	name string
	make func(pages ...Control) (Control, func(i int))
}{
	{"TabControl", func(pages ...Control) (Control, func(int)) {
		n := TabControl()
		for i, p := range pages {
			n.AddPage(fmt.Sprint("Tab ", i), p)
		}
		return n, func(i int) { n.SetPage(i) }
	}},
	{"Sidebar", func(pages ...Control) (Control, func(int)) {
		s := Sidebar()
		for i, p := range pages {
			s.Add(fmt.Sprint("p", i), fmt.Sprint("Page ", i), p)
		}
		return s, func(i int) { s.Select(fmt.Sprint("p", i)) }
	}},
}

// A TabControl and a Sidebar make a page as it first shows and keep it made,
// hidden, as another shows: a page never shown is never made, one shown again
// is not made anew, and a hidden page's field is no stop of Tab and nothing
// assistive technology finds.
func TestPagesAreMadeOnceAsTheyShow(t *testing.T) {
	for _, h := range pageHosts {
		t.Run(h.name, func(t *testing.T) {
			var builds [3]int
			page := func(i int) Control {
				return VBox(4).Add(Custom(func(c *ui.Context) ui.Element {
					builds[i]++
					return ui.Text(fmt.Sprint("text ", i))
				}), TextBox().SetAccessibleName(fmt.Sprint("field ", i)))
			}
			w, show := h.make(page(0), page(1), page(2))
			tt := NewTester(t, w, 500, 300)
			tt.Settle()
			if builds != [3]int{1, 0, 0} {
				t.Fatalf("first shown: made %v, want only the first page, once", builds)
			}
			for _, i := range []int{1, 0, 1, 0} {
				show(i)
				tt.Settle()
			}
			if builds != [3]int{1, 1, 0} {
				t.Errorf("shown 1, 0, 1, 0: made %v, want the first two once each and the third never", builds)
			}
			if len(tt.FindAll(ByLabel("field 1"))) != 0 {
				t.Error("the hidden page's field is in the tree of assistive technology")
			}
			tt.Find(ByLabel("field 0")).Focus()
			for range 8 {
				tt.Key(0, ui.KeyTab)
				if tt.Find(ByLabel("field 0")).Focused() {
					continue
				}
				for _, n := range tt.Nodes() {
					if n.Focused && n.Label == "field 1" {
						t.Fatal("Tab reached the hidden page's field")
					}
				}
			}
		})
	}
}

// A field keeps its history of edits as its page goes and comes back, by
// clicks on the tabs, which take the focus from it first.
func TestPageFieldKeepsItsUndoAcrossTabClicks(t *testing.T) {
	fa, fb := TextBox().SetAccessibleName("fa"), TextBox().SetAccessibleName("fb")
	nb := TabControl().AddPage("A", VBox(4).Add(fa)).AddPage("B", VBox(4).Add(fb))
	tt := NewTester(t, nb, 400, 300)
	tt.Find(ByLabel("fa")).Click()
	tt.Type("abc")
	tt.Find(ByLabel("B")).Click()
	tt.Find(ByLabel("A")).Click()
	tt.Find(ByLabel("fa")).Click()
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Settle()
	if got := fa.Text(); got != "" {
		t.Fatalf("Cmd+Z after the tabs B and A left %q, want \"\"", got)
	}
}

// A page shown by the program while the focus is in another leaves the focus
// nowhere, as the fork: typing reaches no field of either page.
func TestShownPageTakesNoFocusItWasNotGiven(t *testing.T) {
	for _, h := range pageHosts {
		t.Run(h.name, func(t *testing.T) {
			fa, fb := TextBox().SetAccessibleName("fa"), TextBox().SetAccessibleName("fb")
			w, show := h.make(VBox(4).Add(fa), VBox(4).Add(fb), Label("c"))
			tt := NewTester(t, w, 500, 300)
			tt.Find(ByLabel("fa")).Click()
			show(1)
			tt.Settle()
			tt.Type("q")
			tt.Settle()
			if fa.Text() != "" || fb.Text() != "" {
				t.Fatalf("typing after the page changed went to fa %q, fb %q", fa.Text(), fb.Text())
			}
		})
	}
}

// A page made and then hidden answers no access key, and its button, the
// form's accept button, is no default of Enter; shown, both work.
func TestHiddenPageAnswersNoKeys(t *testing.T) {
	withMac(t, false)
	saves, oks := 0, 0
	save := Button("&Save").OnClick(func() { saves++ })
	ok := Button("OK").OnClick(func() { oks++ })
	nb := TabControl().AddPage("A", VBox(4).Add(TextBox().SetAccessibleName("field"))).AddPage("B", VBox(4).Add(save, ok))
	f := NewForm("Hidden page keys", 400, 300).SetContent(nb).SetAcceptButton(ok)
	tt := TestForm(t, f)
	nb.SetPage(1)
	tt.Settle()
	nb.SetPage(0)
	tt.Settle()
	tt.Find(ByLabel("field")).Click()
	tt.Key(ui.Alt, ui.KeyS)
	tt.Key(0, ui.KeyEnter)
	tt.Settle()
	<-posted()
	if saves != 0 || oks != 0 {
		t.Errorf("on page A, Alt+S and Enter clicked the hidden page's Save %d and OK %d times", saves, oks)
	}
	nb.SetPage(1)
	tt.Settle()
	tt.Key(ui.Alt, ui.KeyS)
	tt.Settle()
	<-posted()
	if saves != 1 {
		t.Errorf("on page B, Alt+S clicked Save %d times, want 1", saves)
	}
}

// One control on two pages, both made: it answers the user on the page
// shown, which is the one control's state.
func TestControlOnTwoPages(t *testing.T) {
	tb := TextBox().SetAccessibleName("tb")
	lb := newListBox().SetItems([]litem{{"a", "A"}, {"b", "B"}, {"c", "C"}})
	page := VBox(4).Add(tb, lb.SetSize(200, 100))
	nb := TabControl().AddPage("One", page).AddPage("Two", page)
	tt := NewTester(t, nb, 400, 300)
	for _, i := range []int{1, 0, 1} {
		nb.SetPage(i)
		tt.Settle()
	}
	tt.Find(ByLabel("tb")).Click()
	tt.Type("xy")
	tt.Find(ByRole(ui.RoleListItem).Label("B")).Click()
	tt.Key(0, ui.KeyDown)
	tt.Settle()
	if got := lb.Selected(); tb.Text() != "xy" || len(got) != 1 || got[0] != "c" {
		t.Errorf("on page Two: text %q, chosen %v; want xy and c", tb.Text(), got)
	}
	nb.SetPage(0)
	tt.Settle()
	tt.Find(ByLabel("tb")).Click()
	tt.Type("z")
	tt.Find(ByRole(ui.RoleListItem).Label("A")).Click()
	tt.Settle()
	if got := lb.Selected(); tb.Text() != "xyz" || len(got) != 1 || got[0] != "a" {
		t.Errorf("on page One: text %q, chosen %v; want xyz and a", tb.Text(), got)
	}
}
