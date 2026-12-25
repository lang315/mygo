//go:build darwin && !ios

package e2e

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// TestTrayPopoverToggle opens a focusable popover from a tray icon's click,
// as examples/menubar-flyout does, and closes it with a click on the icon,
// which does not open it again, or elsewhere, each time it opens, with
// clicks the window server delivers as the user's (#1050). The icon's
// action comes on the press, but while the popover shows AppKit may eat
// the press on its icon and close it on the release, as CI's macOS does;
// where AppKit closes it on the press, before the button has it, the
// action skips that press.
func TestTrayPopoverToggle(t *testing.T) {
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: squarePNG(), ToolTip: "popover"})
	if err != nil {
		t.Skip("no tray: ", err)
	}
	defer tray.Destroy()
	waitTrayLaidOut(t, tray)
	skipIconHidden(t, tray)
	elsewhere := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	waitOnScreen(elsewhere)

	var panel *mygo.Window // main thread only
	var shown atomic.Pointer[mygo.Window]
	// asked counts the popover's asks to close (OnClose), as AppKit's
	// popoverShouldClose: asks for a click elsewhere or on the icon.
	var clicks, opened, asked, closed atomic.Int32
	toggle := func() {
		if panel != nil {
			panel.Close()
			return
		}
		win := mygo.NewFlyout(mygo.FlyoutOptions{Tray: tray, Placement: mygo.PlacementBottom, Gap: 4, Width: 200, Height: 120,
			Focusable: true, Shadow: true, Popover: true, Content: ui.View(func() {})})
		panel = win
		shown.Store(win)
		opened.Add(1)
		win.OnClose(func(*mygo.CloseEvent) { asked.Add(1) })
		win.OnClosed(func() {
			if panel == win {
				panel = nil
			}
			closed.Add(1)
		})
	}
	tray.OnClick(func() {
		clicks.Add(1)
		toggle()
	})
	// A failure leaves no popover open for the tests after it.
	defer mygo.RunOnMain(func() {
		if panel != nil {
			panel.Close()
		}
	})

	buttons := func() (downs, ups int) {
		mygo.RunOnMain(func() { downs, ups = darwin.TestMouseButtons() })
		return downs, ups
	}
	buttons() // counting from here
	// post presses or releases the button at (x, y) on screen, and waits for
	// the app to handle it: the event monitor counts it. A release of a
	// press on the icon, which its button takes tracking the press, counts
	// once the window server holds the button up (TestMouseButtons), as it
	// is posted: what the app did with it shows only by the next events.
	post := func(x, y float64, down bool) {
		t.Helper()
		d, u := buttons()
		k := clicks.Load()
		var ok bool
		mygo.RunOnMain(func() { ok = darwin.TestPostMouse(x, y, down) })
		if !ok {
			t.Skip("this process may not post events (Accessibility)")
		}
		eventually(t, "the app took the button's event", func() bool {
			downs, ups := buttons()
			return down && downs > d || !down && (ups > u || clicks.Load() > k)
		})
		mygo.RunOnMain(func() {}) // after the event, and what it posted
	}
	click := func(x, y float64) {
		t.Helper()
		post(x, y, true)
		post(x, y, false)
	}
	icon := func() (x, y float64) {
		b := tray.Bounds()
		return float64(b.X) + float64(b.Width)/2, float64(b.Y) + float64(b.Height)/2
	}
	clickIcon := func() { click(icon()) }
	clickElsewhere := func() {
		b := elsewhere.ContentBounds()
		click(float64(b.X)+float64(b.Width)/2, float64(b.Y)+float64(b.Height)/2)
	}
	open := func() {
		t.Helper()
		n := opened.Load()
		clickIcon()
		eventually(t, "the icon's click opened the popover", func() bool { return opened.Load() > n && shown.Load().IsVisible() })
	}
	// state says what the app took of the button's events and the
	// popover's since the counts given, for a close that never came: once
	// in a week of CI a click on the icon neither clicked it nor had AppKit
	// close the popover (#2459).
	state := func(d, u int, k, a int32) string {
		downs, ups := buttons()
		var visible bool
		if w := shown.Load(); w != nil {
			visible = w.IsVisible()
		}
		return fmt.Sprintf("presses %d, releases %d, icon clicks %d, asks to close %d; the popover shows: %v",
			downs-d, ups-u, clicks.Load()-k, asked.Load()-a, visible)
	}
	// closes closes the open popover with close, and checks that it stays
	// closed once the app handled what close did.
	closes := func(what string, close func()) {
		t.Helper()
		n, c := opened.Load(), closed.Load()
		d, u := buttons()
		k, a := clicks.Load(), asked.Load()
		close()
		if !wait.Poll(func() bool { return closed.Load() > c }) {
			t.Fatalf("the popover closed by %s never happened (waited %v): %s", what, wait.Guard, state(d, u, k, a))
		}
		mygo.RunOnMain(func() {}) // after what the close posted
		if opened.Load() != n || shown.Load().IsVisible() {
			t.Fatalf("%s opened the popover again", what)
		}
	}
	for range 2 {
		open()
		closes("a click elsewhere", clickElsewhere)
		open()
		closes("a click on the icon", clickIcon)
		open()
		closes("a click elsewhere after the icon's", clickElsewhere)
	}

}

// skipIconHidden skips a test that clicks the tray icon when the menu bar
// does not show it: laid out (waitTrayLaidOut) at a place on screen, the
// icon may still be under the bar's overflow on macOS 27, which hides the
// newest items of a full bar, or under another app's full screen, and
// clicks there go to the menu bar. On CI, whose bar has room, the test
// runs anyway: a skip there would hide the clicks' failures.
func skipIconHidden(t *testing.T, tray *mygo.Tray) {
	t.Helper()
	b := tray.Bounds()
	visible := func() (v bool) {
		mygo.RunOnMain(func() { v = darwin.TestTrayIconVisible(b.X, b.Y, b.Width, b.Height) })
		return v
	}
	if wait.Poll(visible) {
		return
	}
	if os.Getenv("GITHUB_ACTIONS") != "" {
		t.Logf("the tray icon at %+v does not show (the menu bar's overflow, or a full screen); clicking it anyway on CI", b)
		return
	}
	t.Skipf("the tray icon at %+v does not show: the menu bar has no room for it (its overflow) or another app's full screen hides the bar", b)
}

// TestTrayPopoverHiddenMenuBar shows a popover from a tray icon in a menu bar
// that hid itself, which slides the icon off the top of the screen, and
// resizes it there: it stays centered on the icon rather than go to a side of
// a screen.
func TestTrayPopoverHiddenMenuBar(t *testing.T) {
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: squarePNG(), ToolTip: "popover"})
	if err != nil {
		t.Skip("no tray: ", err)
	}
	defer tray.Destroy()
	waitTrayLaidOut(t, tray)
	fl := mygo.NewFlyout(mygo.FlyoutOptions{Tray: tray, Placement: mygo.PlacementBottom, Width: 40, Height: 120, Hidden: true, Popover: true,
		Content: ui.View(func() {})})
	defer fl.Destroy()
	var restore func()
	mygo.RunOnMain(func() { restore = darwin.TestHideTrayItems() })
	if restore == nil {
		t.Skip("the icon is in no menu bar")
	}
	defer mygo.RunOnMain(restore)
	icon := tray.Bounds()
	centered := func(height int) func() bool {
		return func() bool {
			b := fl.Bounds()
			off := b.X + b.Width/2 - (icon.X + icon.Width/2)
			return b.Height >= height && b.Height < height+40 && off >= -2 && off <= 2
		}
	}
	fl.Show()
	eventually(t, "the popover shown centered on the icon", centered(120))
	fl.SetSize(40, 200)
	eventually(t, "the popover resized centered on the icon", centered(200))
}

// TestTrayMonospacedTitle keeps a tray item's width as the letters of its
// title change, the title keeping its length (#225): with only its digits
// at one width, "M" is wider than "B", and a rate that changes units
// resizes the item, which shifts its icon and the items beside it.
func TestTrayMonospacedTitle(t *testing.T) {
	width := func(mono bool, title string) int {
		t.Helper()
		tray, err := mygo.NewTray(mygo.TrayOptions{Title: title, MonospacedTitle: mono})
		if err != nil {
			t.Skip("no tray: ", err)
		}
		defer tray.Destroy()
		waitTrayLaidOut(t, tray)
		return tray.Bounds().Width
	}
	const busy, idle = "↓999M ↑999M", "↓\u2007\u20070B ↑\u2007\u20070B"
	if a, b := width(true, busy), width(true, idle); a == 0 || a != b {
		t.Errorf("monospaced, the item is %d wide with %q and %d with %q, want one width", a, busy, b, idle)
	}
	// What the test rests on: the system's font draws these at two widths.
	if a, b := width(false, busy), width(false, idle); a == b {
		t.Errorf("in the system's font the item is %d wide with both titles: they tell nothing", a)
	}
}

// TestTrayKeepsPosition destroys a tray icon with an ID and checks that the
// place the user dragged it to with ⌘ stays in the app's defaults: AppKit
// deletes it as it removes the status item and again as it frees it, so an
// app that destroys its icon as it quits found it back at the left (#2348).
func TestTrayKeepsPosition(t *testing.T) {
	const name = "e2e.position"
	mygo.RunOnMain(func() { darwin.TestSetStatusItemPosition(name, 321) })
	defer mygo.RunOnMain(func() { darwin.TestSetStatusItemPosition(name, -1) })
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: name, Icon: squarePNG()})
	if err != nil {
		t.Skip("no tray: ", err)
	}
	waitTrayLaidOut(t, tray)
	tray.Destroy()
	var pos int
	var ok bool
	mygo.RunOnMain(func() { pos, ok = darwin.TestStatusItemPosition(name) })
	if !ok {
		t.Fatal("destroying the tray deleted its saved position")
	}
	if pos != 321 {
		t.Errorf("saved position = %d after Destroy, want 321", pos)
	}
}

// TestTrayMenuOverFullScreen opens a tray icon's menu while another app is
// full screen. macOS 27 shows the menu of a regular app on the app's own
// Space, out of sight there: it must show on the full screen Space, and
// leave the user on it as it closes.
func TestTrayMenuOverFullScreen(t *testing.T) {
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: squarePNG(), ToolTip: "full screen",
		Menu: mygo.NewMenu([]*mygo.MenuItem{{Label: "Item"}})})
	if err != nil {
		t.Skip("no tray: ", err)
	}
	defer tray.Destroy()
	waitTrayLaidOut(t, tray)
	// The tests after this one want the app regular, as it started.
	defer mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
	policy := func() (p int) {
		mygo.RunOnMain(func() { p = darwin.TestActivationPolicy() })
		return p
	}
	if p := policy(); p != 0 {
		t.Fatalf("the app's activation policy is %d, want regular (0)", p)
	}
	regularBy := func() (by string) {
		mygo.RunOnMain(func() { by = darwin.TestRegularAgainBy() })
		return by
	}

	// A window on the desktop's Space, which leaves the active Space as the
	// peer's full screen Space shows.
	desk := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	waitOnScreen(desk)
	onDesk := func() (on bool) {
		mygo.RunOnMain(func() { on = darwin.TestOnActiveSpace(desk.NativeHandle()) })
		return on
	}

	peer := exec.CommandContext(wait.Context(t), os.Args[0], "-test.run=^$")
	peer.Env = append(os.Environ(), "MYGO_E2E_FULLSCREEN_PEER=1")
	stdin, err := peer.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := peer.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := peer.Start(); err != nil {
		t.Fatal(err)
	}
	// The peer quits by its stdin, leaving full screen, as the test returns,
	// and the test waits for the desktop's Space, leaving none behind.
	defer func() {
		_, _ = stdin.Write([]byte("\n"))
		_ = stdin.Close()
		_ = peer.Wait()
		eventually(t, "the desktop Space back", onDesk)
		// Off the full screen Space, the app the menu turned accessory is
		// regular again.
		if !wait.Poll(func() bool { return policy() == 0 }) {
			t.Errorf("the app regular again never happened: policy %d, last turned regular again by %q", policy(), regularBy())
		}
	}()
	if line, err := bufio.NewReader(stdout).ReadString('\n'); err != nil || line != "full screen\n" {
		t.Fatalf("full screen peer %q: %v", line, err)
	}
	front := func() (pid int) {
		mygo.RunOnMain(func() { pid = darwin.TestFrontmostPID() })
		return pid
	}
	eventually(t, "the full screen peer in front", func() bool { return front() == peer.Process.Pid })
	eventually(t, "the full screen Space showing", func() bool { return !onDesk() })

	popped := make(chan struct{})
	go func() {
		tray.PopUpMenu() // returns as the menu closes
		close(popped)
	}()
	shown := func() (shown, onActiveSpace bool) {
		mygo.RunOnMain(func() { shown, onActiveSpace = darwin.TestTrayMenuShown() })
		return shown, onActiveSpace
	}
	// A failure leaves no menu open for the tests after it.
	defer mygo.RunOnMain(darwin.TestDismissTrayMenu)
	eventually(t, "the menu shown on the full screen Space", func() bool {
		s, on := shown()
		return s && on
	})
	mygo.RunOnMain(darwin.TestDismissTrayMenu)
	eventually(t, "the menu closed", func() bool { s, _ := shown(); return !s })
	eventually(t, "PopUpMenu returned", func() bool {
		select {
		case <-popped:
			return true
		default:
			return false
		}
	})
	var reopened bool
	mygo.RunOnMain(func() { reopened = darwin.TestTrayMenuReopened() })
	if reopened {
		// The menu of the regular app showed on no Space the user sees, and
		// opened again with the app accessory. Turned regular as the menu
		// closed, the app would take the user to its own Space: it stays
		// accessory until it is next active, or the user leaves.
		if p := policy(); p != 1 {
			t.Errorf("the app's activation policy is %d as the reopened menu closed, want accessory (1); last turned regular again by %q", p, regularBy())
		}
	} else if p := policy(); p != 0 {
		// The menu showed where the user sees it: no reopen, and the app
		// stays regular.
		t.Errorf("the app's activation policy is %d as the menu closed, not reopened, want regular (0); last turned regular again by %q", p, regularBy())
	}
	if pid := front(); pid != peer.Process.Pid {
		t.Errorf("process %d in front as the menu closed, want the full screen peer %d", pid, peer.Process.Pid)
	}
}

// TestTrayMenuOnDesktop opens a tray icon's menu with no app full screen:
// it shows where it opened, and the app stays regular, its Dock icon kept.
func TestTrayMenuOnDesktop(t *testing.T) {
	tray, err := mygo.NewTray(mygo.TrayOptions{Icon: squarePNG(), ToolTip: "desktop",
		Menu: mygo.NewMenu([]*mygo.MenuItem{{Label: "Item"}})})
	if err != nil {
		t.Skip("no tray: ", err)
	}
	defer tray.Destroy()
	waitTrayLaidOut(t, tray)
	skipIconHidden(t, tray)
	policy := func() (p int) {
		mygo.RunOnMain(func() { p = darwin.TestActivationPolicy() })
		return p
	}
	if p := policy(); p != 0 {
		t.Fatalf("the app's activation policy is %d, want regular (0)", p)
	}
	go tray.PopUpMenu() // returns as the menu closes
	shown := func() (shown, onActiveSpace bool) {
		mygo.RunOnMain(func() { shown, onActiveSpace = darwin.TestTrayMenuShown() })
		return shown, onActiveSpace
	}
	defer mygo.RunOnMain(darwin.TestDismissTrayMenu)
	eventually(t, "the menu shown", func() bool { s, _ := shown(); return s })
	if _, on := shown(); !on {
		t.Error("the menu shows on no Space the user sees")
	}
	mygo.RunOnMain(darwin.TestDismissTrayMenu)
	eventually(t, "the menu closed", func() bool { s, _ := shown(); return !s })
	if p := policy(); p != 0 {
		t.Errorf("the app's activation policy is %d as the menu closed, want regular (0)", p)
	}

	// Clicks the window server delivers as the user's: the menu opened by a
	// click on the icon and closed by another opens again on the next one.
	// The button tracked the press that opened it until a release, and the
	// menu took the closing click's: it took the next click as that release.
	b := tray.Bounds()
	x, y := float64(b.X)+float64(b.Width)/2, float64(b.Y)+float64(b.Height)/2
	clickIcon := func() {
		t.Helper()
		for _, down := range []bool{true, false} {
			var ok bool
			mygo.RunOnMain(func() { ok = darwin.TestPostMouse(x, y, down) })
			if !ok {
				t.Skip("this process may not post events (Accessibility)")
			}
		}
	}
	posted := func() (n int) {
		mygo.RunOnMain(func() { n = darwin.TestTrayReleasesPosted() })
		return n
	}
	// The menu takes the closing click's release where it closes on the
	// release, and the action then posts the release of the press that
	// opened it; where it closes on the press, still held, the click's own
	// release ends the button's tracking. Tried until a release went up.
	for try := 0; ; try++ {
		if try == 5 {
			t.Fatal("no release posted in 5 closes by a click on the icon: the menu never took the closing click's release")
		}
		n := posted()
		clickIcon()
		eventually(t, "the icon's click opened the menu", func() bool { s, _ := shown(); return s })
		clickIcon()
		eventually(t, "the icon's click closed the menu", func() bool { s, _ := shown(); return !s })
		mygo.RunOnMain(func() {}) // after the action returned
		if posted() > n {
			break
		}
	}
	clickIcon()
	eventually(t, "the next click on the icon opened the menu", func() bool { s, _ := shown(); return s })
	mygo.RunOnMain(darwin.TestDismissTrayMenu)
	eventually(t, "the menu closed", func() bool { s, _ := shown(); return !s })
}

// TestTrayRemovable checks that TrayOptions.Removable sets
// NSStatusItemBehaviorRemovalAllowed (without TerminationOnRemoval), that
// SetVisible updates Visible and fires OnVisibleChange via KVO, and that
// Destroy detaches the observer cleanly while keeping saved visibility.
func TestTrayRemovable(t *testing.T) {
	const name = "e2e.removable"
	mygo.RunOnMain(func() { darwin.TestClearStatusItemVisible(name) })
	defer mygo.RunOnMain(func() { darwin.TestClearStatusItemVisible(name) })

	tray, err := mygo.NewTray(mygo.TrayOptions{ID: name, Icon: squarePNG(), Removable: true})
	if err != nil {
		t.Skip("no tray: ", err)
	}
	waitTrayLaidOut(t, tray)

	var behavior uintptr
	var ok bool
	mygo.RunOnMain(func() { behavior, ok = darwin.TestStatusItemBehavior(name) })
	if !ok {
		tray.Destroy()
		t.Fatal("tray item not found in backend")
	}
	const removalAllowed uintptr = 1 << 1
	const terminationOnRemoval uintptr = 1 << 2
	if behavior&removalAllowed == 0 {
		tray.Destroy()
		t.Fatalf("status item behavior = %#x, missing NSStatusItemBehaviorRemovalAllowed (%#x)", behavior, removalAllowed)
	}
	if behavior&terminationOnRemoval != 0 {
		tray.Destroy()
		t.Fatalf("status item behavior = %#x, must not set NSStatusItemBehaviorTerminationOnRemoval", behavior)
	}
	if !tray.Visible() {
		tray.Destroy()
		t.Fatal("Visible() = false on a fresh removable tray")
	}

	changes := make(chan bool, 4)
	off := tray.OnVisibleChange(func(visible bool) { changes <- visible })
	defer off()

	tray.SetVisible(false)
	if got := wait.For(t, "OnVisibleChange for hiding", changes); got {
		tray.Destroy()
		t.Fatalf("OnVisibleChange = %v after SetVisible(false), want false", got)
	}
	if tray.Visible() {
		tray.Destroy()
		t.Fatal("Visible() = true after SetVisible(false)")
	}

	tray.SetVisible(true)
	if got := wait.For(t, "OnVisibleChange for showing", changes); !got {
		tray.Destroy()
		t.Fatalf("OnVisibleChange = %v after SetVisible(true), want true", got)
	}
	if !tray.Visible() {
		tray.Destroy()
		t.Fatal("Visible() = false after SetVisible(true)")
	}

	// Hide, destroy, and verify recreating with the same ID remembers it.
	tray.SetVisible(false)
	wait.For(t, "OnVisibleChange for hiding again", changes)
	tray.Destroy()

	again, err := mygo.NewTray(mygo.TrayOptions{ID: name, Icon: squarePNG(), Removable: true})
	if err != nil {
		t.Fatalf("recreate tray: %v", err)
	}
	defer again.Destroy()
	if again.Visible() {
		t.Fatal("recreated tray with same ID should preserve hidden visibility across Destroy")
	}
	again.SetVisible(true)
	if !again.Visible() {
		t.Fatal("SetVisible(true) did not restore hidden tray")
	}
}
