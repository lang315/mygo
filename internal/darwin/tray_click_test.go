//go:build darwin && !ios

package darwin

import "testing"

// The events and modifier flags a status item's action sees: it is sent on
// the press (NSEventTypeLeftMouseDown, RightMouseDown), or from
// Accessibility (AXPress) with whatever event is current, or none.
const (
	evNone, evLeftDown, evLeftUp, evRightDown, evRightUp, evKeyDown = 0, 1, 2, 3, 4, 10
	shift, control, option, command                                 = 1 << 17, 1 << 18, 1 << 19, 1 << 20
)

// TestSecondaryClickRightPress takes the right button's press as a
// right-click.
func TestSecondaryClickRightPress(t *testing.T) {
	if !secondaryClick(evRightDown, 0) {
		t.Error("right press: false, want true")
	}
}

// TestSecondaryClickControlPress takes the primary button's press with
// Control held as a right-click, with other modifiers too.
func TestSecondaryClickControlPress(t *testing.T) {
	if !secondaryClick(evLeftDown, control) {
		t.Error("Control-press: false, want true")
	}
	if !secondaryClick(evLeftDown, control|shift) {
		t.Error("Control-Shift-press: false, want true")
	}
}

// TestSecondaryClickLeftPress takes the primary button's press as a click.
func TestSecondaryClickLeftPress(t *testing.T) {
	if secondaryClick(evLeftDown, 0) {
		t.Error("press: true, want false")
	}
}

// TestSecondaryClickCommandPress takes the primary button's press with
// modifiers other than Control as a click.
func TestSecondaryClickCommandPress(t *testing.T) {
	for _, flags := range []uint{command, shift, option} {
		if secondaryClick(evLeftDown, flags) {
			t.Errorf("press with flags %#x: true, want false", flags)
		}
	}
}

// TestSecondaryClickNotMouse takes an action that no press sent, as
// Accessibility's AXPress, as a click: with no event, or a key's.
func TestSecondaryClickNotMouse(t *testing.T) {
	for _, typ := range []uint{evNone, evKeyDown} {
		if secondaryClick(typ, 0) {
			t.Errorf("event type %d: true, want false", typ)
		}
	}
}

// TestSecondaryClickVoiceOver takes VoiceOver's VO-Space, a key held with
// Control and Option, as a click, not a Control-click.
func TestSecondaryClickVoiceOver(t *testing.T) {
	if secondaryClick(evKeyDown, control|option) {
		t.Error("VO-Space: true, want false")
	}
}

// TestSecondaryClickRelease takes a release, which never sends the action
// now, as a click: it is a past event that AXPress finds current.
func TestSecondaryClickRelease(t *testing.T) {
	if secondaryClick(evLeftUp, control) {
		t.Error("Control-release: true, want false")
	}
	if secondaryClick(evRightUp, 0) {
		t.Error("right release: true, want false")
	}
}

// TestMenuPointClickedCopy opens the menu under the copy of the icon the
// user clicked, on a second display, not under the item's window.
func TestMenuPointClickedCopy(t *testing.T) {
	window := NSRect{Origin: NSPoint{X: 500, Y: 1050}, Size: NSSize{Width: 30, Height: 24}}
	clicked := NSRect{Origin: NSPoint{X: 2000, Y: 1050}, Size: NSSize{Width: 30, Height: 24}}
	if got, want := menuPoint(window, clicked, window), (NSPoint{X: 2000, Y: 1050}); got != want {
		t.Errorf("menuPoint = %+v, want %+v", got, want)
	}
}

// TestMenuPointNoClick opens the menu under the item's window before any
// click, as PopUpMenu may.
func TestMenuPointNoClick(t *testing.T) {
	window := NSRect{Origin: NSPoint{X: 500, Y: 1050}, Size: NSSize{Width: 30, Height: 24}}
	if got, want := menuPoint(window, NSRect{}, NSRect{}), (NSPoint{X: 500, Y: 1050}); got != want {
		t.Errorf("menuPoint = %+v, want %+v", got, want)
	}
}

// TestTrayActionFor pops the menu up for any click of an icon with a menu,
// and else tells clicks from right-clicks by secondaryClick.
func TestTrayActionFor(t *testing.T) {
	for _, c := range []struct {
		menu       bool
		typ, flags uint
		want       trayAction
	}{
		{true, evLeftDown, 0, trayPopUp},
		{true, evRightDown, 0, trayPopUp},
		{true, evLeftDown, control, trayPopUp},
		{false, evLeftDown, 0, trayClicked},
		{false, evRightDown, 0, trayRightClicked},
		{false, evLeftDown, control, trayRightClicked},
		{false, evNone, 0, trayClicked},
		{true, evNone, 0, trayPopUp},
	} {
		if got := trayActionFor(c.menu, c.typ, c.flags); got != c.want {
			t.Errorf("menu %v, type %d, flags %#x: %v, want %v", c.menu, c.typ, c.flags, got, c.want)
		}
	}
}

// TestTrayRelease ends the button's tracking of the press that popped the
// menu up only when the menu took the press's release: closed by an item,
// or by a click on the icon whose release it took (no button down, none
// queued), or by a press, still held, outside the app's windows, whose
// release goes to another app; never while a release is to come, which
// would make two.
func TestTrayRelease(t *testing.T) {
	for _, c := range []struct {
		name     string
		typ      uint
		onButton bool
		down     uint
		queued   bool
		outside  bool
		up       uint
		post     bool
	}{
		{"left press, menu took its release", evLeftDown, true, 0, false, false, evLeftUp, true},
		{"right press, menu took its release", evRightDown, true, 0, false, false, evRightUp, true},
		{"closed on a press still held", evLeftDown, true, 1, false, false, 0, false},
		{"right press, a button held", evRightDown, true, 2, false, false, 0, false},
		{"a release queued", evLeftDown, true, 0, true, false, 0, false},
		{"press on another window", evLeftDown, false, 0, false, false, 0, false},
		{"no event (PopUpMenu, AXPress)", evNone, false, 0, false, false, 0, false},
		{"a key's event (VoiceOver)", evKeyDown, true, 0, false, false, 0, false},
		{"a release current", evLeftUp, true, 0, false, false, 0, false},
		// Over full screen, a slow press on the full screen window closed the
		// menu: its release went to that app (macOS 27.2.1, 10 of 10).
		{"closed on a press held outside the app", evLeftDown, true, 1, false, true, evLeftUp, true},
		{"right press, closed on a press held outside", evRightDown, true, 1, false, true, evRightUp, true},
		{"closed outside, a release queued", evLeftDown, true, 1, true, true, 0, false},
		{"closed outside, no press on the button", evNone, false, 1, false, true, 0, false},
	} {
		up, post := trayRelease(c.typ, c.onButton, c.down, c.queued, c.outside)
		if up != c.up || post != c.post {
			t.Errorf("%s: %d, %v, want %d, %v", c.name, up, post, c.up, c.post)
		}
	}
}

// TestPressOutside tells a press outside the app's windows, whose release
// goes to another app, from the events that close a menu otherwise.
func TestPressOutside(t *testing.T) {
	const otherDown = 25 // NSEventTypeOtherMouseDown
	for _, c := range []struct {
		name   string
		typ    uint
		ours   bool
		onIcon bool
		want   bool
	}{
		{"left press in another app's window", evLeftDown, false, false, true},
		{"right press in another app's window", evRightDown, false, false, true},
		{"other button's press in another app's window", otherDown, false, false, true},
		{"press in the app's window, or on the icon", evLeftDown, true, false, false},
		{"right press in the app's window", evRightDown, true, false, false},
		// macOS 27 on the desktop: a press on the icon comes in the menu bar's
		// window, the Window Server's, and the menu bar hands it to the
		// button after; posted, the release made the menu open again.
		{"press in the menu bar's window at the icon", evLeftDown, false, true, false},
		{"right press in the menu bar's window at the icon", evRightDown, false, true, false},
		{"press on the icon in the button's window", evLeftDown, true, true, false},
		{"release elsewhere", evLeftUp, false, false, false},
		{"a key (Esc)", evKeyDown, false, false, false},
		{"no event", evNone, false, false, false},
	} {
		if got := pressOutside(c.typ, c.ours, c.onIcon); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// TestReleaseEvent builds the release a tray icon's action posts, through
// AppKit: a wrong selector or signature aborts the test. The queue it is
// posted to, which only the main thread may read, is the e2e tests'.
func TestReleaseEvent(t *testing.T) {
	load()
	withPool(func() {
		send(class("NSApplication"), "sharedApplication")
		for _, up := range []uint{evLeftUp, evRightUp} {
			ev := releaseEvent(up, NSPoint{X: 3, Y: 4}, 0)
			if ev == 0 {
				t.Fatalf("type %d: no event", up)
			}
			if got := uint(sendInt(ev, "type")); got != up {
				t.Errorf("type %d: event of type %d", up, got)
			}
			if got := msgPoint(ev, sel("locationInWindow")); got != (NSPoint{X: 3, Y: 4}) {
				t.Errorf("type %d: at %+v, want {3 4}", up, got)
			}
			if ts := msgFloat(ev, sel("timestamp")); ts <= 0 {
				t.Errorf("type %d: timestamp %v, want the uptime", up, ts)
			}
		}
	})
}

// TestPressClosedPopover forgets the press that closed the icon's popover
// once its action asks, so only that press's action is skipped.
func TestPressClosedPopover(t *testing.T) {
	tr := &tray{closedBy: 5}
	if tr.pressClosedPopover(6) {
		t.Error("another press: true, want false")
	}
	tr.closedBy = 5
	if !tr.pressClosedPopover(5) {
		t.Error("the press that closed it: false, want true")
	}
	if tr.pressClosedPopover(5) {
		t.Error("asked again: true, want false")
	}
	if (&tray{}).pressClosedPopover(0) {
		t.Error("no press, none closed it: true, want false")
	}
}

// TestClickedCopy finds the copy of a menu bar item that a click hit from the
// pointer's place on screen and the click's place in the item's window: here a
// copy on an external display, far from the item's window.
func TestClickedCopy(t *testing.T) {
	got := clickedCopy(NSPoint{X: 2251, Y: 1422}, NSPoint{X: 30, Y: 12}, NSSize{Width: 54, Height: 24})
	want := NSRect{Origin: NSPoint{X: 2221, Y: 1410}, Size: NSSize{Width: 54, Height: 24}}
	if got != want {
		t.Errorf("clickedCopy = %+v, want %+v", got, want)
	}
}

// TestItemFrame keeps the copy clicked while the item's window keeps the frame
// it had at the click, and goes back to the window's frame without a click or
// once the window moved.
func TestItemFrame(t *testing.T) {
	window := NSRect{Origin: NSPoint{X: 159, Y: 1050}, Size: NSSize{Width: 54, Height: 24}}
	clicked := NSRect{Origin: NSPoint{X: 2221, Y: 1410}, Size: NSSize{Width: 54, Height: 24}}
	if got := itemFrame(window, NSRect{}, NSRect{}); got != window {
		t.Errorf("no click: %+v, want the window's %+v", got, window)
	}
	if got := itemFrame(window, clicked, window); got != clicked {
		t.Errorf("clicked: %+v, want the copy's %+v", got, clicked)
	}
	moved := window
	moved.Origin.X -= 40
	if got := itemFrame(moved, clicked, window); got != moved {
		t.Errorf("window moved: %+v, want its new frame %+v", got, moved)
	}
}

// TestClickedItem takes a click whose pointer is in the item's window as a
// click on the item itself, whatever the click's place in the window says,
// which macOS 26 and 27 make the item's middle wherever the click landed.
func TestClickedItem(t *testing.T) {
	window := NSRect{Origin: NSPoint{X: 159, Y: 1050}, Size: NSSize{Width: 54, Height: 24}}
	if got := clickedItem(window, NSPoint{X: 190, Y: 1060}, NSPoint{X: 12, Y: 3}); got != window {
		t.Errorf("click on the item: %+v, want the window's %+v", got, window)
	}
	want := NSRect{Origin: NSPoint{X: 2221, Y: 1410}, Size: window.Size}
	if got := clickedItem(window, NSPoint{X: 2251, Y: 1422}, NSPoint{X: 30, Y: 12}); got != want {
		t.Errorf("click on a copy: %+v, want %+v", got, want)
	}
}

// TestAboveScreen finds how far the menu bar item of a hidden menu bar is over
// the top of its screen, with a screen beside it and one above it.
func TestAboveScreen(t *testing.T) {
	below := NSRect{Origin: NSPoint{X: -1920, Y: -223}, Size: NSSize{Width: 1920, Height: 1080}}
	above := NSRect{Origin: NSPoint{X: -1920, Y: 857}, Size: NSSize{Width: 1920, Height: 1080}}
	beside := NSRect{Size: NSSize{Width: 1512, Height: 982}}
	for _, c := range []struct {
		name    string
		x, y    float64
		screens []NSRect
		want    float64
	}{
		{"in the menu bar", -680, 827, []NSRect{beside, below}, 0},
		{"hidden", -680, 857, []NSRect{beside, below}, 30},
		{"sliding", -680, 839, []NSRect{beside, below}, 12},
		{"hidden, into the screen above", -680, 857, []NSRect{above, below}, 30},
		{"in the menu bar of the screen above", -680, 1907, []NSRect{below, above}, 0},
		{"on no screen's menu bar", 4000, 857, []NSRect{beside, below}, 0},
	} {
		item := NSRect{Origin: NSPoint{X: c.x, Y: c.y}, Size: NSSize{Width: 29, Height: 30}}
		if got := aboveScreen(item, c.screens); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
