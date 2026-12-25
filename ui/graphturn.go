package ui

import (
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/internal/mainwait"
)

// graphTurn is the turn at the signals' graph, once a Tester was made: the
// graph is the process's, used on one goroutine at a time, and a Tester
// uses it on its test's goroutine while the main thread may use it too,
// for the windows of an app running beside the Testers (their events,
// handlers and frames) and to measure a window's content (MeasureHeight).
// It is reentrant on one goroutine: a Tester's handler that measures, or a
// Tester made in another's view, takes it again. While its holder waits
// for the main thread (mygo's onMain and await, through mainwait.Lend), it
// is lent: one other goroutine, the main thread, may borrow it until the
// holder goes on, so that neither waits for the other forever. A Tester's
// handler may wait on the main thread only through mygo's and widget's
// APIs, which lend it: a wait of its own, on a channel main sends to, is
// not lent and waits forever. What a test does to signals outside a
// Tester's methods is not in a turn.
var graphTurn struct {
	mu   sync.Mutex
	free *sync.Cond
	// g holds the turn, depth times; borrower borrows it, borrowed times,
	// while lent.
	g, borrower     uint64
	depth, borrowed int
	lent, waiting   int
	// stack holds the start of a stack trace, which tells the
	// goroutine (goroutineID).
	stack [32]byte
}

// graphTurns is takeGraphTurn once a Tester was made, nil before: a
// process without Testers takes no turn, and links none of this.
var graphTurns atomic.Pointer[func() func()]

// useGraphTurns has every engine take the turn from now on, as a Tester is
// made, and the waits for the main thread lend it.
func useGraphTurns() {
	if graphTurns.Load() != nil {
		return
	}
	take, lend := takeGraphTurn, lendGraphTurn
	mainwait.Lend.Store(&lend)
	graphTurns.Store(&take)
	// What the main thread began on the graph without a turn, for the
	// windows that showed before, ends first.
	if h := windowsMain.Load(); h != nil && !h.isMain() {
		done := make(chan struct{})
		if h.post(func() { close(done) }) {
			<-done
		}
	}
}

// graphTurnOf takes the turn for the work of e on the graph (an event, a
// handler, a frame, a mount) once a Tester was made, and returns the
// function giving it back. A Recorder's takes none: Recorders take turns
// through onGraph, and a Tester may wait for one (a video decoding ahead).
func graphTurnOf(e *engine) func() {
	if take := graphTurns.Load(); take != nil && !e.ofRecorder {
		return (*take)()
	}
	return noTurn
}

func noTurn() {}

// holdsGraphTurn reports whether the caller holds the turn, or borrows it:
// it uses the graph alone, as a Tester's frames and handlers do on their
// test's goroutine.
func holdsGraphTurn() bool {
	if graphTurns.Load() == nil {
		return false
	}
	t := &graphTurn
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.depth == 0 && t.borrowed == 0 {
		return false
	}
	g := goroutineID(t.stack[:])
	return t.depth > 0 && t.g == g || t.borrowed > 0 && t.borrower == g
}

// takeGraphTurn waits until no other goroutine has the turn, or borrows it
// while it is lent, and returns the function giving it back.
func takeGraphTurn() func() {
	t := &graphTurn
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.free == nil {
		t.free = sync.NewCond(&t.mu)
	}
	g := goroutineID(t.stack[:])
	for {
		switch {
		case t.depth == 0 || t.g == g:
			t.g = g
			t.depth++
			return giveGraphTurn
		case t.borrowed > 0 && t.borrower == g, t.lent > 0 && t.borrowed == 0:
			t.borrower = g
			t.borrowed++
			return giveBorrowedTurn
		}
		t.waiting++
		t.free.Wait()
		t.waiting--
	}
}

func giveGraphTurn() {
	t := &graphTurn
	t.mu.Lock()
	if t.depth--; t.depth == 0 {
		t.free.Broadcast()
	}
	t.mu.Unlock()
}

func giveBorrowedTurn() {
	t := &graphTurn
	t.mu.Lock()
	if t.borrowed--; t.borrowed == 0 {
		t.free.Broadcast()
	}
	t.mu.Unlock()
}

// lendGraphTurn lends the turn if the caller holds it, as it starts to
// wait for the main thread (mainwait.Begin), and returns the function
// ending the loan: the caller has the turn back once what borrowed it gave
// it back.
func lendGraphTurn() func() {
	t := &graphTurn
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.free == nil || t.depth == 0 || t.g != goroutineID(t.stack[:]) {
		return noTurn
	}
	t.lent++
	t.free.Broadcast()
	return endLoan
}

func endLoan() {
	t := &graphTurn
	t.mu.Lock()
	t.lent--
	for t.borrowed > 0 && t.lent == 0 {
		t.waiting++
		t.free.Wait()
		t.waiting--
	}
	t.mu.Unlock()
}
