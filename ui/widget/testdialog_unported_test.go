//go:build widget_unported

package widget

import "testing"

func TestTestDialogShowsTheFormsStatusStrip(t *testing.T) {
	d := NewDialog(nil, "S", "", 300, 200, Label("body"))
	d.StatusStrip(StatusStrip(Label("ready")))
	dt := TestDialog(t, d)
	if !dt.HasText("ready") || !dt.HasText("body") {
		t.Fatalf("texts %q: the form's status strip is not drawn", dt.Texts())
	}
}
