//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Waits on LookUpEdit, ported later in this stage.
// Under a skin's Field look of a wider border, as High Contrast's, the
// frame is as high as a TextBox under it. (A look with padding pads the
// frame around the text's own padding, as it does a LookUpEdit's: see the
// report.)
func TestButtonEditBorderLookAsHighAsATextBox(t *testing.T) {
	useLooks(t, map[string]string{"Field": "border-2"})
	box := TextBox().SetText("hello").SetSize(300, 0)
	b := ButtonEdit(EditButton{Kind: EditEllipsis, Tooltip: "Browse"}).SetText("hello").SetSize(300, 0)
	look := LookUpEdit(custKey, custName, custCols()...).SetItems(custs()).SetSize(300, 0)
	tt := NewTester(t, VBox(0).Add(box, b, Label("after edit"), look, Label("after look")), 400, 300)
	tt.Settle()
	r := tt.FindAll(ByRole(ui.RoleTextField))[0].Bounds()
	boxH, boxEnd := r.H, r.Y+r.H
	editEnd := textAt(t, tt, "after edit").Y
	lookH := textAt(t, tt, "after look").Y - (editEnd + textAt(t, tt, "after edit").H)
	editH := editEnd - boxEnd
	t.Logf("TextBox %v, ButtonEdit %v, LookUpEdit %v", boxH, editH, lookH)
	if editH > boxH+0.5 || editH < boxH-0.5 {
		t.Fatalf("under a padded look the ButtonEdit is %v high, a TextBox %v", editH, boxH)
	}
}
