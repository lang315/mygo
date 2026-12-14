package ui

import (
	"sync"
	"sync/atomic"
)

// graphTurn is the turn at the signals' graph that Testers and
// MeasureHeight take: the graph is the process's, used on one goroutine
// at a time, and a Tester uses it on its test's goroutine while an app's
// main thread may measure a window's content (MeasureHeight), as a
// dialog opened from a Tester's handler is measured. Windows, which use
// the graph on the main thread alone, take no turn. It is reentrant on
// one goroutine: a Tester's handler that measures, or a Tester made in
// another's view, takes it again. What a test does to signals outside a
// Tester's methods is not in a turn.
var graphTurn struct {
	mu      sync.Mutex
	free    *sync.Cond
	g       uint64
	depth   int
	waiting int
	// stack holds the start of a stack trace, which tells the
	// goroutine (goroutineID).
	stack [32]byte
}

// takeGraphTurn waits until no other goroutine has the turn, takes it,
// and returns the function giving it back.
func takeGraphTurn() func() {
	t := &graphTurn
	t.mu.Lock()
	if t.free == nil {
		t.free = sync.NewCond(&t.mu)
	}
	g := goroutineID(t.stack[:])
	for t.depth > 0 && t.g != g {
		t.waiting++
		t.free.Wait()
		t.waiting--
	}
	t.g = g
	t.depth++
	t.mu.Unlock()
	return giveGraphTurn
}

func giveGraphTurn() {
	t := &graphTurn
	t.mu.Lock()
	if t.depth--; t.depth == 0 {
		t.free.Broadcast()
	}
	t.mu.Unlock()
}

// graphTurns is takeGraphTurn once a Tester was made, nil before: a
// process without Testers takes no turn, and links none of this.
var graphTurns atomic.Pointer[func() func()]

// useGraphTurns has e, a Tester's engine, take the turn for its work on
// the graph.
func useGraphTurns(e *engine) {
	e.turn = takeGraphTurn
	if graphTurns.Load() == nil {
		take := takeGraphTurn
		graphTurns.Store(&take)
	}
}

// testerTurn takes the turn for the work of e on the graph (an event, a
// handler, a frame) when e is a Tester's, and returns the function giving
// it back; a window's takes none.
func testerTurn(e *engine) func() {
	if e.turn == nil {
		return noTurn
	}
	return e.turn()
}

func noTurn() {}
