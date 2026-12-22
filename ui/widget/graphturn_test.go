package widget

import (
	"testing"

	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// A Tester's handler runs a Dialog, with an app's window open beside the
// Tester: the dialog is measured and shows on the main thread while the
// handler, which has the Tester's turn at the signals' graph, waits in Run,
// lending the turn (mainwait), and Run returns once the dialog closes.
func TestADialogRunFromATestersHandler(t *testing.T) {
	f := NewForm("Beside", 300, 200)
	f.Show()
	defer f.Close()
	d := NewDialog(nil, "Asked", "", 300, 200, Label("x"))
	ran := make(chan struct{})
	tt := tester(t, Custom(func(*ui.Context) ui.Element {
		return ui.Button("Run").OnClick(func() {
			d.Run()
			close(ran)
		})
	}))
	clicked := make(chan error, 1)
	go func() { clicked <- tt.Click("Run") }()
	waitFake(t, "Asked")
	closed := make(chan struct{})
	go func() { d.Close(); close(closed) }() // a deadlock fails the wait below, not the test's timeout
	wait.For(t, "Run to return", ran)
	if err := wait.For(t, "the click", clicked); err != nil {
		t.Fatal(err)
	}
	wait.For(t, "Close to return", closed)
}
