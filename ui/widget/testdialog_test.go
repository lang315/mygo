package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTestDialogRunsOnBeforeRun(t *testing.T) {
	ran := make(chan struct{}, 1)
	d := NewDialog(nil, "X", "", 200, 100, Label("hi")).OnBeforeRun(func() { ran <- struct{}{} })
	dt := TestDialog(t, d)
	go d.Run()
	flushEvents(t)
	<-ran
	d.Close()
	if !dt.HasText("hi") {
		t.Fatalf("texts %q", dt.Texts())
	}
}

// flushEvents waits for what was posted to the event goroutine.
func flushEvents(t *testing.T) { t.Helper(); <-posted() }

func TestTestDialogOfNaturalHeightIsDrawn(t *testing.T) {
	d := NewDialog(nil, "Auto", "", 400, 0, Button("Hello"))
	dt := TestDialog(t, d)
	if err := dt.Click("Hello"); err != nil {
		t.Fatalf("a dialog of height 0 (its natural height) is drawn in no room: %v", err)
	}
}

func TestTestDialogEscapeAsksOnClose(t *testing.T) {
	asked := make(chan struct{}, 4)
	answer := false
	d := NewDialog(nil, "Ask", "", 300, 200, Label("hi"))
	d.OnClose(func() bool { asked <- struct{}{}; return answer })
	dt := TestDialog(t, d)
	dt.Escape()
	flushEvents(t)
	select {
	case <-asked:
	default:
		t.Fatal("Escape did not ask OnClose, as a window's close request does")
	}
	if dt.Closed() {
		t.Fatal("OnClose said no, and the dialog closed")
	}
	answer = true
	dt.Escape()
	flushEvents(t)
	if !dt.Closed() {
		t.Fatal("OnClose said yes, and the dialog stayed open")
	}
}

func TestTestDialogEscapeTakenByAShortcutKeepsTheDialog(t *testing.T) {
	took := 0
	c := Custom(func(*ui.Context) ui.Element {
		ui.Shortcut(0, ui.KeyEscape, func() { took++ })
		return ui.Text("static")
	})
	d := NewDialog(nil, "Esc", "", 300, 200, c)
	dt := TestDialog(t, d)
	dt.Escape()
	if dt.Closed() || took != 1 {
		t.Fatalf("closed %v after the content took %d Escapes: a key something routed closes nothing", dt.Closed(), took)
	}
}

func TestTestDialogEscapeClosesWhenTextsChangeForAnotherReason(t *testing.T) {
	c := Label("before")
	d := NewDialog(nil, "Esc", "", 300, 200, c)
	dt := TestDialog(t, d)
	c.SetText("after")
	dt.Escape()
	if !dt.Closed() {
		t.Fatal("texts changed on their own, and an Escape nothing took kept the dialog open")
	}
}

func TestTestDialogRunsAgain(t *testing.T) {
	started := make(chan struct{}, 2)
	d := NewDialog(nil, "Again", "", 300, 200, Label("hi")).OnBeforeRun(func() { started <- struct{}{} })
	dt := TestDialog(t, d)
	for run := 1; run <= 2; run++ {
		done := make(chan struct{})
		go func() { d.Run(); close(done) }()
		<-started
		if dt.Closed() {
			t.Fatalf("run %d starts with the dialog closed, from the run before", run)
		}
		d.Close()
		<-done
		if !dt.Closed() {
			t.Fatalf("run %d ended with the dialog open", run)
		}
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
