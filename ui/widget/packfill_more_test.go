package widget

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Plain controls keep their height in a tall row.
func TestFillLeavesPlainControlsTheirHeightInATallRow(t *testing.T) {
	row := VBox(4).Pack(HBox(4).Pack(Button("Go"), true, true).Pack(TextBox(), true, true).Pack(Label("lbl"), true, true), true, true).Add(Label("status"))
	f := NewForm("t", 800, 600)
	f.SetContent(row)
	tt := TestForm(t, f)
	tt.Settle()
	for _, q := range []Query{ByLabel("Go"), ByRole(ui.RoleTextField), ByLabel("lbl")} {
		if r := tt.Find(q).Bounds(); r.H > 40 {
			t.Errorf("%v is %v high in a tall row", q, r.H)
		}
	}
}

func TestMultilineTextBoxInARowIsCappedToTheRow(t *testing.T) {
	text := ""
	for i := range 2000 {
		text += fmt.Sprintf("line %d\n", i)
	}
	mt := MultilineTextBox().SetText(text)
	r := boundsIn(t, VBox(4).Pack(HBox(4).Pack(mt, true, true), true, true), 600, 440, ByRole(ui.RoleTextField))
	if r.H > 460 {
		t.Errorf("a text of 2000 lines is %v high in a 440 row", r.H)
	}
}
