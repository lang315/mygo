// Package mainwait is where a goroutine waits for the main thread (mygo's
// onMain and await, the widget package's Dialog.Run and Invoke): package
// ui's Testers set Lend, so that a goroutine holding the turn at the
// signals' graph lends it to the main thread while it waits, which a
// window's handler or a measure there may need. Nil in an app without
// Testers, where waiting lends nothing.
package mainwait

import "sync/atomic"

// Lend starts lending what the caller holds, and returns the function
// ending it, which the caller calls once it waits no longer.
var Lend atomic.Pointer[func() func()]

// Begin is called as the caller starts to wait for the main thread, and
// the function it returns once the wait is over.
func Begin() func() {
	if l := Lend.Load(); l != nil {
		return (*l)()
	}
	return none
}

func none() {}
