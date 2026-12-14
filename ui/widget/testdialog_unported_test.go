//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

type nameDialog struct {
	*Dialog
	name   *TextBoxWidget
	result string
}

func newNameDialog() *nameDialog {
	d := &nameDialog{name: TextBox()}
	var ok, cancel *ButtonWidget
	d.Dialog = NewDialog(nil, "Name", "", 300, 160, VBox(8).Add(
		d.name,
		HBox(8).Add(
			Button("Cancel").AssignTo(&cancel).OnClick(func() { d.Close() }),
			Button("OK").AssignTo(&ok).OnClick(func() { d.result = d.name.Text(); d.Close() }),
		),
	))
	return d
}

// run is a dialog's Run that returns a value, as gota's do.
func (d *nameDialog) run() string { d.Dialog.Run(); return d.result }

func TestTestDialogAcceptReturnsTheValue(t *testing.T) {
	d := newNameDialog()
	dt := TestDialog(t, d.Dialog)
	got := make(chan string, 1)
	go func() { got <- d.run() }()
	dt.Find(ByRole(ui.RoleTextField)).Type("Ada")
	dt.Find(ByLabel("OK")).Click()
	if v := <-got; v != "Ada" {
		t.Fatalf("Run returned %q", v)
	}
	if !dt.Closed() {
		t.Fatal("not closed")
	}
}

func TestTestDialogCancelAndEscapeClose(t *testing.T) {
	d := newNameDialog()
	dt := TestDialog(t, d.Dialog)
	got := make(chan string, 1)
	go func() { got <- d.run() }()
	if dt.Closed() {
		t.Fatal("closed before any action")
	}
	dt.Escape()
	flushEvents(t)
	if v := <-got; v != "" || !dt.Closed() {
		t.Fatalf("Escape: result %q, closed %v", v, dt.Closed())
	}

	d2 := newNameDialog()
	dt2 := TestDialog(t, d2.Dialog)
	done := make(chan struct{})
	go func() { d2.Dialog.Run(); close(done) }()
	if err := dt2.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	flushEvents(t)
	<-done
	if !dt2.Closed() {
		t.Fatal("Cancel did not close")
	}
}

func TestTestDialogEscapeClosesAPopupFirstAndRespectsSetDeletable(t *testing.T) {
	combo := ComboBox(Option{"a", "Apple"}, Option{"b", "Banana"}).SetValue("a")
	d := NewDialog(nil, "Pick", "", 300, 200, combo)
	dt := TestDialog(t, d)
	if err := dt.Click("Apple"); err != nil { // opens the popup
		t.Fatal(err)
	}
	dt.Frame()
	if !dt.HasText("Banana") {
		t.Fatalf("no popup in %q", dt.Texts())
	}
	dt.Escape() // closes the popup, not the dialog
	dt.Frame()
	if dt.Closed() || dt.HasText("Banana") {
		t.Fatalf("closed %v, texts %q: the first Escape must only close the popup", dt.Closed(), dt.Texts())
	}
	d.SetDeletable(false)
	dt.Escape()
	if dt.Closed() {
		t.Fatal("Escape closed a dialog that is not deletable")
	}
	d.Close() // Close still works
	if !dt.Closed() {
		t.Fatal("Close did not close")
	}
}

func TestTestDialogShowsTheFormsStatusStrip(t *testing.T) {
	d := NewDialog(nil, "S", "", 300, 200, Label("body"))
	d.StatusStrip(StatusStrip(Label("ready")))
	dt := TestDialog(t, d)
	if !dt.HasText("ready") || !dt.HasText("body") {
		t.Fatalf("texts %q: the form's status strip is not drawn", dt.Texts())
	}
}
