//go:build windows && (amd64 || arm64)

package windows

import (
	"strings"
	"testing"
)

// The diagnosis of a click that did not come back runs only then, in CI,
// so its text is checked here.
func TestDiagnoseClick(t *testing.T) {
	got := diagnoseClick(point{X: 30, Y: 260}, true, 2, []string{"0x201 to 0x10"})
	for _, want := range []string{
		"the button went down 2 times in the loop, which handled the mouse messages [0x201 to 0x10]",
		"the cursor was set to (30, 260): true, and is at (",
		"the input desktop ",
		"this thread's is ",
		"the thread in front is ",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%q lacks %q", got, want)
		}
	}
}

// A click is sent again only when another app's window took it: not while a
// window of the app is under the point, where a slow app would take two
// (unless a move sent after the button came first: see TestInputClick).
func TestClickWentElsewhere(t *testing.T) {
	for _, c := range []struct {
		downs int
		own   bool
		want  bool
	}{
		{0, false, true},  // the runner's terminal over the point, no button reached the app
		{0, true, false},  // the app's window there: its answer is slow
		{1, false, false}, // the button reached the app, a window rose after it
		{1, true, false},
	} {
		if got := clickWentElsewhere(c.downs, c.own); got != c.want {
			t.Errorf("clickWentElsewhere(%d, %v) = %v, want %v", c.downs, c.own, got, c.want)
		}
	}
}

// A click whose button went nowhere is sent again with the app's window
// that was in front at the start back in front, so an inactive window stays
// inactive and eats the press again (TestConsumeActivationClick).
func TestResendFront(t *testing.T) {
	const other, w, terminal = 0x10, 0x20, 0x30
	for _, c := range []struct {
		start    uintptr
		startOwn bool
		want     uintptr
	}{
		{other, true, other}, // another window of the app was in front: w stays inactive
		{w, true, w},         // w was in front
		{terminal, false, w}, // another app's window: w was raised before the first click too
		{0, false, w},        // none
	} {
		if got := resendFront(c.start, w, c.startOwn); got != c.want {
			t.Errorf("resendFront(%#x, %#x, %v) = %#x, want %#x", c.start, w, c.startOwn, got, c.want)
		}
	}
}

// Alt's toggle bit alone, which earlier Alt presses leave, is no Alt held:
// the characters typed go to the field (WM_CHAR), not to the menu.
func TestTypingMessagesAltDownOnly(t *testing.T) {
	var state [256]byte
	for _, c := range []struct {
		alt  byte
		want uint32
	}{{0, wmChar}, {0x01, wmChar}, {0x80, wmSysChar}, {0x81, wmSysChar}} {
		state[vkMenu] = c.alt
		if _, chr, _ := typingMessages(&state); chr != c.want {
			t.Errorf("Alt's state %#x: character message %#x, want %#x", c.alt, chr, c.want)
		}
	}
}
