package darwin

// DEBUG ONLY, never merged: MYGO_TRAYDEBUG=1 logs the tray icon's clicks,
// menus, releases, policy and Space changes to stderr, for the macOS 27
// tray issues after #654. MYGO_TRAYDEBUG=2 also posts the tests' clicks as
// t1gj's harness does (move first, HID system state source, click state 1).

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

var (
	trayDebug      = os.Getenv("MYGO_TRAYDEBUG")
	trayDebugStart = time.Now()
)

func tdlog(format string, args ...any) {
	if trayDebug == "" {
		return
	}
	fmt.Fprintf(os.Stderr, "traydebug %9.4f "+format+"\n", append([]any{time.Since(trayDebugStart).Seconds()}, args...)...)
}

// tdState is the app's state as the log line is written.
func tdState(b *Backend) string {
	front := 0
	if a := send(send(class("NSWorkspace"), "sharedWorkspace"), "frontmostApplication"); a != 0 {
		front = sendInt(a, "processIdentifier")
	}
	mode := send(send(class("NSRunLoop"), "currentRunLoop"), "currentMode")
	modeName := "nil"
	if mode != 0 {
		modeName = goString(mode)
	}
	return fmt.Sprintf("policy=%d active=%v front=%d self=%d menuOpen=%v buttons=%d mouse=%v mode=%s regularOnActive=%v uptime=%.4f",
		sendInt(b.app, "activationPolicy"), sendBool(b.app, "isActive"), front, os.Getpid(), openTrayMenu != 0,
		uint(send(class("NSEvent"), "pressedMouseButtons")), msgPoint(class("NSEvent"), sel("mouseLocation")), modeName,
		b.regularOnActive, msgFloat(send(class("NSProcessInfo"), "processInfo"), sel("systemUptime")))
}

// tdEvent describes ev, 0 for none.
func tdEvent(ev id) string {
	if ev == 0 {
		return "none"
	}
	typ := sendInt(ev, "type")
	s := fmt.Sprintf("type=%d window=%d inWindow=%v ts=%.4f", typ, sendInt(ev, "windowNumber"), msgPoint(ev, sel("locationInWindow")), msgFloat(ev, sel("timestamp")))
	if typ >= 1 && typ <= 7 || typ == 25 || typ == 26 || typ == 27 {
		s += fmt.Sprintf(" clicks=%d", sendInt(ev, "clickCount"))
	}
	return s
}

// tdGeometry describes where the tray's window and the screens are.
func tdGeometry(t *tray) string {
	win := send(t.button, "window")
	if win == 0 {
		return "no window"
	}
	s := fmt.Sprintf("buttonWindow=%d frame=%v visible=%v occlusionVisible=%v onActiveSpace=%v level=%d clicked=%v of=%v",
		sendInt(win, "windowNumber"), msgRect(win, sel("frame")), sendBool(win, "isVisible"), occlusionVisible(win),
		sendBool(win, "isOnActiveSpace"), sendInt(win, "level"), t.clicked, t.of)
	if sc := send(win, "screen"); sc != 0 {
		s += fmt.Sprintf(" windowScreen=%v", msgRect(sc, sel("frame")))
	}
	screens := send(class("NSScreen"), "screens")
	for i := range sendInt(screens, "count") {
		sc := send(screens, "objectAtIndex:", uintptr(i))
		s += fmt.Sprintf(" screen%d=%v", i, msgRect(sc, sel("frame")))
		if sendBool(sc, "respondsToSelector:", uintptr(sel("auxiliaryTopLeftArea"))) {
			s += fmt.Sprintf(" notchLeft=%v notchRight=%v", msgRect(sc, sel("auxiliaryTopLeftArea")), msgRect(sc, sel("auxiliaryTopRightArea")))
		}
	}
	return s
}

var (
	tdOnce        sync.Once
	msgWindowAt   func(cls id, sel objc.SEL, p NSPoint, below int) int
	cgSourceNew   func(state int32) uintptr
	cgSetField    func(ev uintptr, field uint32, value int64)
	cgMouseSource func(source uintptr, typ uint32, at NSPoint, button uint32) uintptr
)

func tdLoad() {
	tdOnce.Do(func() {
		purego.RegisterFunc(&msgWindowAt, msgSendAddr)
		purego.RegisterLibFunc(&cgSourceNew, libCG, "CGEventSourceCreate")
		purego.RegisterLibFunc(&cgSetField, libCG, "CGEventSetIntegerValueField")
		purego.RegisterLibFunc(&cgMouseSource, libCG, "CGEventCreateMouseEvent")
	})
}

// tdWindowAt describes the window on top at (x, y), in the window server's
// coordinates (top left of the main display).
func tdWindowAt(x, y float64) string {
	tdLoad()
	p := NSPoint{X: x, Y: primaryScreenHeight() - y}
	n := msgWindowAt(class("NSWindow"), sel("windowNumberAtPoint:belowWindowWithWindowNumber:"), p, 0)
	s := fmt.Sprintf("cocoa=%v windowAt=%d", p, n)
	if w := send(theBackend.app, "windowWithWindowNumber:", uintptr(n)); w != 0 {
		s += fmt.Sprintf(" ours class=%s level=%d", goString(send(send(w, "className"), "description")), sendInt(w, "level"))
	} else {
		s += " notOurs"
	}
	for _, t := range theBackend.trays {
		s += " tray{" + tdGeometry(t) + "}"
	}
	return s
}

// tdPostMouse posts as t1gj's harness does, for MYGO_TRAYDEBUG=2: a move
// to the point first, from a HID system state source, with click state 1.
func tdPostMouse(x, y float64, typ uint32) bool {
	tdLoad()
	src := cgSourceNew(1) // kCGEventSourceStateHIDSystemState
	if typ == 1 {
		if mv := cgMouseSource(src, 5, NSPoint{x, y}, 0); mv != 0 { // kCGEventMouseMoved
			cgEventPost(0, mv)
			cfRelease(mv)
		}
	}
	ev := cgMouseSource(src, typ, NSPoint{x, y}, 0)
	if ev == 0 {
		return false
	}
	cgSetField(ev, 1, 1) // kCGMouseEventClickState
	cgEventPost(0, ev)
	cfRelease(ev)
	if src != 0 {
		cfRelease(src)
	}
	return true
}

// tdSample logs the menu's tracking as checkSpace runs, and reports
// whether checkSpace only samples (t.tdOnly).
func tdSample(t *tray) bool {
	if trayDebug == "" {
		return false
	}
	hi := "nil"
	if openTrayMenu != 0 {
		if it := send(openTrayMenu, "highlightedItem"); it != 0 {
			hi = goString(send(it, "title"))
		}
	}
	tdlog("sample highlighted=%q %s", hi, tdState(t.b))
	if t.tdOnly {
		t.watchSpace(0.05)
		return true
	}
	return false
}

// tdAfter samples the run loop's mode and the buttons after the icon's
// action returned, the menu closed: tracking mode with no menu open and no
// button down is the button still tracking its press.
func tdAfter(t *tray) {
	if trayDebug == "" || t.tdTicks <= 0 {
		return
	}
	t.tdTicks--
	tdlog("after %s", tdState(t.b))
	tdArmAfter(t, 0.05)
}

func tdArmAfter(t *tray, delay float64) {
	modes := nsArray(nsString("NSEventTrackingRunLoopMode"), nsString("NSDefaultRunLoopMode"), nsString("NSModalPanelRunLoopMode"))
	msgPerformAfter(trayTarget, sel("performSelector:withObject:afterDelay:inModes:"), sel("mygoTraySpace:"), t.button, delay, modes)
}
