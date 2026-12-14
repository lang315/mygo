package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/mainwait"
	"github.com/egoist/mygo/internal/wait"
)

// The main thread borrows the lent turn for a window's event, whose
// handler ends the holder's wait (closes what it waits on), and the event
// then runs another handler (engine.event nests e.handle): the second take
// finds lent == 0 and waits for the holder, which waits in endLoan for the
// borrow to end. Deadlock.
func TestABorrowerTakesTheTurnAgainAfterTheLoanEnds(t *testing.T) {
	o := newHeldHost(t, false, nil)
	NewTester(func() { Text("x") }, 100, 100) // turns on
	released := make(chan struct{})
	holderDone := make(chan struct{})
	go func() { // a Tester's handler waiting on main (onMain's shape)
		give := takeGraphTurn()
		end := mainwait.Begin()
		<-released
		end()
		give()
		close(holderDone)
	}()
	wait.Until(t, "the loan", func() bool {
		graphTurn.mu.Lock()
		defer graphTurn.mu.Unlock()
		return graphTurn.lent == 1
	})
	mainDone := make(chan struct{})
	go func() { // the main thread: an event borrows, its handlers nest
		o.e.handle(func() {
			close(released) // e.g. the dialog's window closed in this event
			wait.Until(t, "the holder in endLoan", func() bool {
				graphTurn.mu.Lock()
				defer graphTurn.mu.Unlock()
				return graphTurn.lent == 0 && graphTurn.waiting == 1
			})
			o.e.handle(func() {}) // the event's next handler
		})
		close(mainDone)
	}()
	wait.Until(t, "both to finish or both to wait", func() bool {
		select {
		case <-mainDone:
			return true
		default:
		}
		graphTurn.mu.Lock()
		defer graphTurn.mu.Unlock()
		return graphTurn.waiting == 2
	})
	select {
	case <-mainDone:
	default:
		t.Error("deadlock: the borrower waits for the holder, the holder in endLoan for the borrower")
		graphTurn.mu.Lock() // unstick, so the process goes on
		graphTurn.lent++
		graphTurn.free.Broadcast()
		graphTurn.mu.Unlock()
		<-mainDone
		graphTurn.mu.Lock()
		graphTurn.lent--
		graphTurn.free.Broadcast()
		graphTurn.mu.Unlock()
	}
	wait.For(t, "the holder", holderDone)
}

// A window closing on the main thread (conn.Detach = windowHost.detach,
// window.go:151 -> engine.close, window.go:1033) disposes its components
// on the graph with no turn, beside a Tester's handler.
func TestAWindowsCloseWaitsForATestersTurn(t *testing.T) {
	o := newHeldHost(t, false, nil)
	o.mount()
	parked, release := make(chan struct{}), make(chan struct{})
	tt := NewTester(func() {
		Button("Open").OnClick(func() {
			close(parked)
			for i := 0; i < 2000; i++ {
				o.count.Set(i) // the closing window's Text reads count
			}
			<-release
		})
	}, 300, 100)
	clicked := make(chan error, 1)
	go func() { clicked <- tt.Click("Open") }()
	wait.For(t, "the handler to run", parked)
	closed := make(chan struct{})
	go func() { o.detach(); close(closed) }() // the main thread
	wait.Until(t, "the close to wait or end", func() bool {
		select {
		case <-closed:
			return true
		default:
			return turnWaiters() > 0
		}
	})
	select {
	case <-closed:
		t.Error("a window's close disposed its components while a Tester's handler used the graph")
	default:
	}
	close(release)
	if err := wait.For(t, "the click", clicked); err != nil {
		t.Fatal(err)
	}
	wait.For(t, "the close", closed)
}
