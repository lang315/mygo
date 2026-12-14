package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/mainwait"
	"github.com/egoist/mygo/internal/wait"
)

// A dialog opened from a Tester's handler is measured on the app's main
// thread while the Tester's handler runs on the test's goroutine: the
// measure waits for the Tester's turn at the signals' graph, which is the
// process's, instead of using it at the same time.
func TestMeasureHeightWaitsForATestersTurn(t *testing.T) {
	parked, release := make(chan struct{}), make(chan struct{})
	tt := NewTester(func() {
		Button("Open").OnClick(func() {
			close(parked)
			<-release
		})
	}, 300, 100)
	clicked := make(chan error, 1)
	go func() { clicked <- tt.Click("Open") }()
	wait.For(t, "the handler to run", parked)
	measured := make(chan float32, 1)
	go func() { measured <- View(func() { Text("Really delete?") }).MeasureHeight(300, 1) }()
	wait.Until(t, "the measure to wait or end", func() bool { return turnWaiters() > 0 || len(measured) > 0 })
	if len(measured) > 0 {
		t.Fatal("measured while a Tester's handler used the graph")
	}
	close(release)
	if err := wait.For(t, "the click", clicked); err != nil {
		t.Fatal(err)
	}
	if h := wait.For(t, "the measure", measured); h <= 0 {
		t.Errorf("height %v", h)
	}
}

// turnWaiters reports how many goroutines wait for the turn.
func turnWaiters() int {
	graphTurn.mu.Lock()
	defer graphTurn.mu.Unlock()
	return graphTurn.waiting
}

// A window's handler on the main thread, beside a Tester (an app running
// in the test's process), waits for the Tester's turn instead of using
// the signals' graph at the same time.
func TestAWindowsHandlerWaitsForATestersTurn(t *testing.T) {
	o := newHeldHost(t, false, nil)
	parked, release := make(chan struct{}), make(chan struct{})
	tt := NewTester(func() {
		Button("Open").OnClick(func() {
			close(parked)
			<-release
		})
	}, 300, 100)
	clicked := make(chan error, 1)
	go func() { clicked <- tt.Click("Open") }()
	wait.For(t, "the handler to run", parked)
	handled := make(chan struct{})
	go func() { // the main thread
		o.e.handle(func() {})
		close(handled) // it gave the graph back, for the next test
	}()
	wait.Until(t, "the window's handler to wait or run", func() bool {
		select {
		case <-handled:
			return true
		default:
			return turnWaiters() > 0
		}
	})
	select {
	case <-handled:
		t.Fatal("a window's handler ran while a Tester's did")
	default:
	}
	close(release)
	if err := wait.For(t, "the click", clicked); err != nil {
		t.Fatal(err)
	}
	wait.For(t, "the window's handler", handled)
}

// A Tester's handler that waits for the main thread (mygo's onMain, or a
// widget's Dialog.Run) while the main thread waits for the turn to
// measure a dialog: the waiting handler lends the turn, and both go on.
func TestATestersHandlerWaitingOnMainLendsItsTurn(t *testing.T) {
	jobs := make(chan func(), 8) // posting does not wait, as with mygo's queue
	stop := make(chan struct{})
	defer close(stop)
	go func() { // the main thread
		for {
			select {
			case fn := <-jobs:
				fn()
			case <-stop:
				return
			}
		}
	}()
	onMain := func(fn func()) { // as mygo's
		done := make(chan struct{})
		jobs <- func() { fn(); close(done) }
		end := mainwait.Begin()
		<-done
		end()
	}
	parked, release := make(chan struct{}), make(chan struct{})
	tt := NewTester(func() {
		Button("Open").OnClick(func() {
			close(parked)
			<-release
			onMain(func() {})
		})
	}, 300, 100)
	clicked := make(chan error, 1)
	go func() { clicked <- tt.Click("Open") }()
	wait.For(t, "the handler to run", parked)
	measured := make(chan float32, 1)
	ended := make(chan struct{})
	go func() {
		onMain(func() { measured <- View(func() { Text("Really delete?") }).MeasureHeight(300, 1) })
		close(ended)
	}()
	wait.Until(t, "the main thread to wait for the turn", func() bool { return turnWaiters() > 0 })
	close(release)
	if err := wait.For(t, "the click", clicked); err != nil {
		t.Fatal(err)
	}
	wait.For(t, "the main thread to give the turn back", ended)
	if h := wait.For(t, "the measure", measured); h <= 0 {
		t.Errorf("height %v", h)
	}
}
