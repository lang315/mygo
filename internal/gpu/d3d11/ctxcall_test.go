//go:build windows

package d3d11

import (
	"testing"
	"unsafe"
)

// A COM object with one method, FileTimeToSystemTime: as a device context's
// Map, it reads the object and writes where its argument points, without
// calling Go code. They are globals, as ctxCall takes addresses that stay.
var (
	fileTimeVtbl [1]uintptr
	fileTimeObj  uintptr
)

// The stack must not move between taking the address of a local and the end of
// ctxCall, or the method writes into the stack left behind: under -race, copy
// is a call that grows the stack. descend calls at every depth of a stack that
// grows several times, with frames smaller than what ctxCall takes, so that
// some calls have the end of the stack within ctxCall.
func TestContextCallKeepsTheStack(t *testing.T) {
	fileTimeVtbl[0] = kernel32.NewProc("FileTimeToSystemTime").Addr()
	fileTimeObj = uintptr(unsafe.Pointer(&fileTimeVtbl))
	missed := make(chan int)
	go func() { missed <- descend(1000) }()
	if n := <-missed; n != 0 {
		t.Errorf("%d of 1000 calls wrote elsewhere than into the caller's local: the stack moved within ctxCall", n)
	}
}

//go:noinline
func descend(depth int) int {
	if depth == 0 {
		return 0
	}
	var st [8]uint16 // SYSTEMTIME
	ctxCall(uintptr(unsafe.Pointer(&fileTimeObj)), 0, uintptr(unsafe.Pointer(&st)))
	missed := 0
	if st[0] == 0 { // the year, 1601 or later
		missed = 1
	}
	return missed + descend(depth-1)
}
