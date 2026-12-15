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
