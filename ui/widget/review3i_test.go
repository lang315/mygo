package widget

// The findings of review 3i, each as the fork has it.

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"
)

// yCount counts the calls of a handler.
type yCount struct{ n atomic.Int32 }

func (c *yCount) fn() func()  { return func() { c.n.Add(1) } }
func (c *yCount) take() int32 { return c.n.Swap(0) }

// A setter that leaves the open state as it is (ClosePopup while closed,
// ShowPopup while open) does not make the user's next open or close lost.
func TestNoopPopupSetterKeepsUserChanges(t *testing.T) {
	t.Run("PopupEdit ClosePopup while closed", func(t *testing.T) {
		var closed yCount
		p := PopupEdit(CheckBox("Inside")).SetText("P").OnClosed(closed.fn())
		tt := zTester(t, VBox(4).Add(p, Button("after")), 500, 400)
		tt.Find(ByLabel("P")).Focus()
		tt.Settle()
		p.ClosePopup()
		tt.Settle()
		zKey(tt, 0, ui.KeyEnter)
		if !p.IsOpen() {
			t.Errorf("Enter opened it, IsOpen %v", p.IsOpen())
		}
		zKey(tt, 0, ui.KeyEscape)
		if p.IsOpen() || closed.take() != 1 {
			t.Errorf("Escape: IsOpen %v, OnClosed not run once", p.IsOpen())
		}
	})
	t.Run("PopupEdit ShowPopup while open", func(t *testing.T) {
		var closed yCount
		p := PopupEdit(CheckBox("Inside")).SetText("P").OnClosed(closed.fn())
		tt := zTester(t, VBox(4).Add(p, Button("after")), 500, 400)
		tt.Find(ByLabel("P")).Focus()
		tt.Settle()
		zKey(tt, 0, ui.KeyEnter)
		p.ShowPopup()
		tt.Settle()
		zKey(tt, 0, ui.KeyEscape)
		if p.IsOpen() || closed.take() != 1 {
			t.Errorf("Escape: IsOpen %v, OnClosed not run once", p.IsOpen())
		}
	})
	t.Run("CalcEdit ClosePopup while closed", func(t *testing.T) {
		var n yCount
		e := CalcEdit().SetValue(5).OnChange(n.fn())
		tt := zTester(t, VBox(4).Add(e, Button("after")), 500, 400)
		tt.Find(ByRole(ui.RoleTextField)).Focus()
		tt.Settle()
		e.ClosePopup()
		tt.Settle()
		zKey(tt, ui.Alt, ui.KeyDown)
		tt.Tester.Type("+1=")
		tt.Settle()
		if e.Value() != 6 || n.take() != 1 || tt.Has(ByLabel("÷")) {
			t.Errorf("Alt+Down +1= gave %v, open %v; want 6, closed", e.Value(), tt.Has(ByLabel("÷")))
		}
	})
	// searchDrop (LookUpEdit's search panel, FontEdit) keeps its open state
	// in the same mirror: what the user opened stays open across a move.
	t.Run("LookUpEdit search", func(t *testing.T) {
		l := searchLookUp()
		from, to := VBox(0).Add(Label("first"), l), HBox(0).Add(Button("other"))
		tt := NewTester(t, VBox(0).Add(from, to), 400, 400)
		tt.Settle()
		l.SetSearchPanel(false) // closed already: the open state stays
		l.SetSearchPanel(true)
		tt.Settle()
		lookField(tt).Click()
		from.Remove(l)
		to.Add(l)
		tt.Settle()
		if !lookOpen(tt) {
			t.Error("the drop-down the user opened closed with a move")
		}
	})
	t.Run("FontEdit", func(t *testing.T) {
		f := newFontEdit(fontFamilies)
		from, to := VBox(0).Add(Label("first"), f), HBox(0).Add(Button("other"))
		tt := NewTester(t, VBox(0).Add(from, to), 400, 500)
		tt.Settle()
		f.SetVisible(false) // closed already: the open state stays
		f.SetVisible(true)
		tt.Settle()
		fontField(tt).Click()
		from.Remove(f)
		to.Add(f)
		tt.Settle()
		if !tt.Has(ByRole(ui.RoleList)) {
			t.Error("the drop-down the user opened closed with a move")
		}
	})
}
