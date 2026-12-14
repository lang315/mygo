package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func boundsIn(t *testing.T, c Control, w, h int, q Query) ui.Rect {
	t.Helper()
	f := NewForm("t", w, h)
	f.SetContent(c)
	tt := TestForm(t, f)
	tt.Settle()
	return tt.Find(q).Bounds()
}

// The widget's own alignment wins over the stretch of a control that scrolls.
func TestFillKeepsTheAlignmentAChildAsksFor(t *testing.T) {
	// a box is one of the controls that stretch
	b := VBox(0).Add(Button("AE")).Align(End)
	r := boundsIn(t, VBox(4).Pack(b, true, true), 800, 600, ByLabel("AE"))
	if r.W > 200 || r.X+r.W < 790 {
		t.Errorf("Align(End) in a VBox: %v, want the button's width at the right", r)
	}
	v := VBox(0).Add(Button("VE")).VAlign(End)
	r = boundsIn(t, VBox(4).Pack(HBox(4).Pack(v, true, true), true, true), 800, 600, ByLabel("VE"))
	if r.H > 100 || r.Y+r.H < 590 {
		t.Errorf("VAlign(End) in a tall HBox: %v, want the button's height at the bottom", r)
	}
}
