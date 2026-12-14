//go:build widget_unported

package tw

import (
	"testing"

	"github.com/egoist/mygo/ui/widget"
)

// A truncated label shrinks below its text beside another control, in a
// row and in a form, so the control stays in view.
func TestTruncateShrinksBesideAControl(t *testing.T) {
	single := oneLine(t)
	truncated := func() *widget.LabelWidget { return widget.Label(longText).Apply(S("truncate")) }

	row := widget.NewTester(t, widget.HBox(4).Add(truncated(), widget.Button("OK")), 240, 400)
	lbl, ok := row.Find(widget.ByLabel(longText)), row.Find(widget.ByLabel("OK"))
	if lbl.Bounds().H != single {
		t.Errorf("in a row: %v high, want one line, %v", lbl.Bounds().H, single)
	}
	if r := ok.Bounds().X + ok.Bounds().W; r > 240 {
		t.Errorf("in a row the button ends at %v, past the window of 240", r)
	}

	form := widget.NewTester(t, widget.Fields().Row("Note", truncated()), 240, 400)
	if b := form.Find(widget.ByLabel(longText)).Bounds(); b.H != single || b.X+b.W > 240 {
		t.Errorf("in a form: %+v, want one line of %v inside the window of 240", b, single)
	}
}
