package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// An open calculator goes on with what was typed in it as its CalcEdit
// moves, as the fork's.
func TestCalcSurvivesAMove(t *testing.T) {
	ce := CalcEdit()
	from, to := VBox(0).Add(Label("first"), ce), HBox(0).Add(Button("other"))
	tt := NewTester(t, VBox(0).Add(from, to), 400, 400)
	tt.Find(ByRole(ui.RoleTextField)).Key(ui.Alt, ui.KeyDown)
	calcType(tt, "12")
	from.Remove(ce)
	to.Add(ce)
	tt.Settle()
	if s := calcShows(ce); s != "12" || !calcOpen(tt) {
		t.Fatalf("after a move the calculator shows %q, open %v; want 12, open", s, calcOpen(tt))
	}
}

// What is typed in a TimeSpanEdit, not yet read, stays in its field as it
// moves.
func TestTimeSpanDraftSurvivesAMove(t *testing.T) {
	s := TimeSpanEdit()
	from, to := VBox(0).Add(Label("first"), s), HBox(0).Add(Button("other"))
	tt := NewTester(t, VBox(0).Add(from, to), 400, 400)
	spanRetype(tt.Find(ByRole(ui.RoleTextField)), "1:2")
	from.Remove(s)
	to.Add(s)
	tt.Settle()
	if v := tt.Find(ByRole(ui.RoleTextField)).Value(); v != "1:2" {
		t.Fatalf("after a move the field shows %q, want 1:2", v)
	}
}

// A LookUpEdit's typed text, not yet a choice, stays in its field as it
// moves; with the search panel, the open drop-down stays open.
func TestLookUpEditSurvivesAMove(t *testing.T) {
	l := custLookUp()
	from, to := VBox(0).Add(Label("first"), l), HBox(0).Add(Button("other"))
	tt := NewTester(t, VBox(0).Add(from, to), 400, 400)
	lookField(tt).Type("ac")
	from.Remove(l)
	to.Add(l)
	tt.Settle()
	if v := lookField(tt).Value(); v != "ac" {
		t.Fatalf("after a move the field shows %q, want ac", v)
	}

	s := searchLookUp()
	from, to = VBox(0).Add(Label("first"), s), HBox(0).Add(Button("other"))
	tt = NewTester(t, VBox(0).Add(from, to), 400, 400)
	lookField(tt).Click()
	from.Remove(s)
	to.Add(s)
	tt.Settle()
	if !lookOpen(tt) {
		t.Fatal("after a move the drop-down is closed")
	}
}

// A click on an option after SetItems, with no frame between, leaves the
// field showing the chosen record's text, or none.
func TestLookUpEditClickAfterSetItems(t *testing.T) {
	l := custLookUp()
	tt, _ := lookTester(t, l)
	f := lookField(tt).Click()
	c := custs()
	l.SetItems([]cust{c[2], c[1], c[0]})
	if err := tt.Tester.Click("Acme"); err != nil {
		t.Fatal(err)
	}
	tt.Settle()
	want := ""
	if k, ok := l.Selected(); ok {
		want = c[k-1].Name
	}
	if v := f.Value(); v != want {
		t.Fatalf("the field shows %q, the choice is %q", v, want)
	}
}

// Turned off and on, the search panel's drop-down is closed.
func TestLookUpSearchOffClosesTheDropDown(t *testing.T) {
	l := searchLookUp()
	tt, _ := lookTester(t, l)
	lookField(tt).Click()
	l.SetSearchPanel(false)
	tt.Settle()
	l.SetSearchPanel(true)
	tt.Settle()
	if lookOpen(tt) {
		t.Fatal("the drop-down opened again with the search panel")
	}
}
