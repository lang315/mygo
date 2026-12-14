package widget

import (
	"testing"
)

// Case 5: Parent is NewDialog's parent, nil for none.
func TestDialogParent(t *testing.T) {
	f := NewForm("P", 600, 400)
	if p := NewDialog(f, "T", "", 300, 200, Label("x")).Parent(); p != f {
		t.Errorf("Parent() is %p, want the form %p", p, f)
	}
	if p := NewDialog(nil, "T", "", 300, 200, Label("x")).Parent(); p != nil {
		t.Errorf("Parent() of a dialog over none is %p, want nil", p)
	}
}

// Case 7: Parent from another goroutine while the dialog runs does not
// race (run with -race).
func TestDialogParentWhileRunning(t *testing.T) {
	f := NewForm("P", 600, 400)
	started := make(chan bool, 1)
	d := NewDialog(f, "Ask", "", 300, 200, Label("x")).OnBeforeRun(func() { started <- true })
	dt := TestDialog(t, d)
	ran := runAsync(func() bool { d.Run(); return true })
	received(t, started)
	got := runAsync(func() *Form { return d.Parent() })
	if p := received(t, got); p != f {
		t.Errorf("Parent() while running is %p, want %p", p, f)
	}
	if dt.Closed() {
		t.Error("the dialog closed before Close")
	}
	d.Close()
	received(t, ran)
}
