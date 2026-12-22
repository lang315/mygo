//go:build windows && (amd64 || arm64)

package e2e

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/wait"
	win "github.com/egoist/mygo/internal/windows"
)

func activateMenu(w *mygo.Window, path ...string) (err error) {
	mygo.RunOnMain(func() { err = win.TestActivateMenuItem(w.NativeHandle(), path...) })
	return err
}

func menuItemEnabled(w *mygo.Window, path ...string) (enabled bool, err error) {
	mygo.RunOnMain(func() { enabled, err = win.TestMenuItemEnabled(w.NativeHandle(), path...) })
	return enabled, err
}

// Keyboard, dialog and popup automation are not wired on Windows.
func pressShortcut(string, bool) (bool, bool) { return false, false }

func endSheet(*mygo.Window) (bool, bool) { return false, false }

// holdClipboardData keeps the data the app put on the clipboard, as an app
// that reads the clipboard may, until the returned function is called.
func holdClipboardData() func() {
	var release func()
	mygo.RunOnMain(func() { release = win.TestHoldClipboardData() })
	return func() { mygo.RunOnMain(release) }
}

// recentDocumentRecorded reports whether path is in the Recent category of
// the app's jump list.
func recentDocumentRecorded(path string) (recorded, supported bool) {
	var paths []string
	mygo.RunOnMain(func() { paths = win.TestRecentDocuments() })
	return slices.ContainsFunc(paths, func(p string) bool { return strings.EqualFold(p, path) }), true
}

// Clicks reach windows showing native UI only: WebView2 takes the mouse in
// windows of its own process.
func click(w *mygo.Window, x, y float64) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestClickSurface(w.NativeHandle(), x, y) })
	return ok
}

// clickPage left-clicks (x, y) in a window's page, with the DevTools
// protocol's mouse events.
func clickPage(w *mygo.Window, x, y float64) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestClickPage(w.NativeHandle(), x, y) })
	return ok
}

// appClick clicks with the system's input, which activates windows, and
// returns once the app handled the click. A click that does not reach the app
// fails the test there, with the window that took it; for a window of the app
// that takes no click, a parent its modal child disables, it returns once the
// click is sent.
func appClick(t testing.TB, w *mygo.Window, x, y float64) (ok bool) {
	t.Helper()
	// A window shown shows nothing until its first frame does (it is cloaked,
	// and the click lands on what is behind it): a build of its view is not
	// that.
	if !wait.Poll(func() bool {
		c, _ := cloaked(w)
		return !c
	}) {
		t.Fatalf("the window never came out of the cloak (waited %v)%s", wait.Guard, inputDiag())
	}
	var missed, resent, trace string
	var moves int
	mygo.RunOnMain(func() {
		ok, missed, moves, resent = win.TestInputClick(w.NativeHandle(), x, y, wait.Guard)
		trace = win.TestLastClick()
	})
	if trace != "" {
		// Where the click's button went, for a test that fails after it: a
		// page that never saw a click it waits for (TestConsumeActivationClick).
		hwnd := w.NativeHandle()
		t.Cleanup(func() {
			if t.Failed() {
				var now string
				mygo.RunOnMain(func() { now = win.TestClickState(hwnd, x, y) })
				t.Logf("the click at (%v, %v): %s; at the failure: %s", x, y, trace, now)
			}
		})
	}
	if moves > 1 {
		// The system's idea of the window under the cursor was behind: what
		// this wait is for.
		t.Logf("the click at (%v, %v) reached the app after the cursor moved %d times", x, y, moves)
	}
	if resent != "" {
		t.Logf("the click at (%v, %v) was sent again%s", x, y, resent)
	}
	if missed != "" {
		t.Fatalf("the click at (%v, %v) did not reach the app; the window there: %s", x, y, missed)
	}
	return ok
}

// ownWindowAt reports whether the window at a point of w is the app's, not
// another app's over it.
func ownWindowAt(w *mygo.Window, x, y float64) (own bool) {
	mygo.RunOnMain(func() { own = win.TestOwnWindowAt(w.NativeHandle(), x, y) })
	return own
}

// heldAppClick is appClick: the owner of a focusable flyout eats the
// click that closes it, however long it is held.
func heldAppClick(t testing.TB, w *mygo.Window, x, y float64) bool { return appClick(t, w, x, y) }

func sideButton(w *mygo.Window, back bool) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestSideButton(w.NativeHandle(), back) })
	return ok
}

// pinch pinches the touchpad at (x, y) as Windows sends it, scrolling
// with Ctrl held, which rounds scale.
func pinch(w *mygo.Window, x, y, scale float64) (got float64, ok bool) {
	mygo.RunOnMain(func() { got, ok = win.TestPinchSurface(w.NativeHandle(), x, y, scale) })
	return got, ok
}

func drag(w *mygo.Window, points [][2]float64) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestDragSurface(w.NativeHandle(), points) })
	return ok
}

// wheel turns the mouse's wheel a notch down at (x, y), with the message
// Windows sends.
func wheel(w *mygo.Window, x, y float64) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestWheelSurface(w.NativeHandle(), x, y) })
	return ok
}

func webViewAttached(*mygo.Window) (bool, bool) { return false, false }

// Collection behaviors and deactivating the app are macOS's.
func collectionBehavior(*mygo.Window) (uint, bool)               { return 0, false }
func becomesKeyOnlyIfNeeded(*mygo.Window) (bool, bool)           { return false, false }
func deactivateApp() bool                                        { return false }
func material(*mygo.Window) (string, int, float64, bool, bool)   { return "", 0, 0, false, false }
func materialState(*mygo.Window) (int, bool)                     { return 0, false }
func roundedBacking(*mygo.Window) (bool, float64, float64, bool) { return false, 0, 0, false }
func windowBacking(*mygo.Window) (bool, float64, bool)           { return false, 0, false }
func appActive() (bool, bool)                                    { return false, false }
func appDeactivated() bool                                       { return false }

// WebView2 opens DevTools in a window of its own.
func dockDevTools(*mygo.Window) bool { return false }

func dockedDevToolsPlace(*mygo.Window) string { return "" }

func dismissPopups() (int, bool) { return 0, false }

func setDroppedFiles(w *mygo.Window, paths []string) bool {
	mygo.RunOnMain(func() { win.TestSetDroppedFiles(w.NativeHandle(), paths) })
	return true
}

// The progress bar is shown by the shell, out of the app's reach.
func dockTileImage() ([]byte, bool) { return nil, false }

func defaultURLHandler(string) (string, bool) { return "", false }

func dockMenu(int) ([]string, bool) { return nil, false }

func pressCtrlShiftK() bool {
	mygo.RunOnMain(func() { win.TestPressKeys(0x11, 0x10, 'K') }) // VK_CONTROL, VK_SHIFT
	return true
}

// Only Linux binds global shortcuts through a desktop portal.
func usePortalShortcuts() (func(), bool) { return nil, false }

func pressKeys(...string) bool               { return false }
func markedText(*mygo.Window) (string, bool) { return "", false }

// Only macOS windows have a toolbar.
func fullScreenHidesToolbar(*mygo.Window) (bool, bool) { return false, false }

// Only macOS windows have traffic lights.
func trafficLights(*mygo.Window) (float64, float64, bool) { return 0, 0, false }
func setWindowAppearance(*mygo.Window, bool)              {}

// Frameless windows keep native resize borders here.
func movePointer(int, int) bool                { return false }
func pressButton(bool) bool                    { return false }
func resizeCursor(*mygo.Window) (string, bool) { return "", false }

// grantForeground makes the process the one that received the last input, as
// a user's using the app does: Windows lets that process take the front from
// another app. See TestMain.
func grantForeground() { win.TestGrantForeground() }

// regrantForeground is grantForeground for a wait that finds another app in
// front: a window the process destroyed, or one it shows, can leave the front
// with another app, which only a process that received the last input takes
// back. See keepFront.
func regrantForeground() {
	if frontIsAnotherApp() {
		win.TestGrantForeground()
	}
}

// frontIsAnotherApp reports whether the window in front belongs to another
// process: the environment took the front, not the app's own windows.
func frontIsAnotherApp() bool { return !win.TestForegroundIsThisProcess() }

// foregroundState says who is in front, leaving the front as it is.
func foregroundState(w *mygo.Window) (state string) {
	mygo.RunOnMain(func() { state = win.TestForegroundState(w.NativeHandle()) })
	return state
}

// clipboardState says how many times the clipboard changed in the session
// (GetClipboardSequenceNumber) and who has it open now, if anyone: a
// program reading it holds it, and a write then fails or waits.
func clipboardState() string {
	user32 := syscall.NewLazyDLL("user32.dll")
	seq, _, _ := user32.NewProc("GetClipboardSequenceNumber").Call()
	open, _, _ := user32.NewProc("GetOpenClipboardWindow").Call()
	if open == 0 {
		return fmt.Sprintf("clipboard sequence %d, open by none", uint32(seq))
	}
	var pid uint32
	user32.NewProc("GetWindowThreadProcessId").Call(open, uintptr(unsafe.Pointer(&pid)))
	return fmt.Sprintf("clipboard sequence %d, open by %#x of process %d (this one %d)", uint32(seq), open, pid, os.Getpid())
}

// clipboardSequence returns the clipboard's sequence number, which every
// change raises, without opening the clipboard: a wait for a write of
// another process reads it, as opening the clipboard while that process
// tries to can make its write fail.
func clipboardSequence() (seq uint32, ok bool) {
	r, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("GetClipboardSequenceNumber").Call()
	return uint32(r), true
}

// foregroundDiag says what keeps w from coming to the front, for a wait for it
// that ran out.
func foregroundDiag(w *mygo.Window) (diag string) {
	mygo.RunOnMain(func() { diag = win.TestForegroundDiag(w.NativeHandle()) })
	return diag
}

func menuBarShown(w *mygo.Window) (shown, supported bool) {
	mygo.RunOnMain(func() { shown = win.TestMenuBarShown(w.NativeHandle()) })
	return shown, true
}

func activateAccelerator(w *mygo.Window, accel string) (handled, supported bool) {
	mygo.RunOnMain(func() { handled = win.TestActivateAccelerator(w.NativeHandle(), accel) })
	return handled, true
}

// enterMenuBar sends the window the SC_KEYMENU that Alt and F10 become, and
// leaves the menus from inside the menu loop, which runs the app's work.
func enterMenuBar(w *mygo.Window, _ string) (during, after, supported bool) {
	hwnd := w.NativeHandle()
	inLoop := make(chan bool, 1)
	go func() {
		time.Sleep(300 * time.Millisecond)
		mygo.RunOnMain(func() {
			inLoop <- win.TestMenuBarShown(hwnd)
			win.TestEndMenu()
		})
	}()
	mygo.RunOnMain(func() { supported = win.TestEnterMenuBar(hwnd) })
	if !supported {
		return false, false, false
	}
	during = <-inLoop
	mygo.RunOnMain(func() { after = win.TestMenuBarShown(hwnd) })
	return during, after, true
}

// openMenus opens the window's menus from the keyboard: Alt alone, or Alt
// and letter (a virtual key, such as 'A'). Their loop runs the app's work
// until closeMenus.
func openMenus(w *mygo.Window, letter byte) (supported bool) {
	hwnd := w.NativeHandle()
	mygo.RunOnMain(func() { supported = win.TestForeground(hwnd) })
	if !supported {
		return false
	}
	if letter == 0 {
		go mygo.RunOnMain(func() { win.TestEnterMenuBar(hwnd) }) // returns once the menus close
	} else {
		mygo.RunOnMain(func() { win.TestPressKeys(0x12, letter) }) // VK_MENU
	}
	return true
}

// inMenuLoop reports whether the window runs a menu loop, which reads the
// keys typed from then on.
func inMenuLoop(w *mygo.Window) (in bool) {
	mygo.RunOnMain(func() { in = win.TestInMenuLoop(w.NativeHandle()) })
	return in
}

// closeMenus leaves the menus, as Escape does.
func closeMenus() { mygo.RunOnMain(win.TestEndMenu) }

// titleButtons returns the window controls of a hidden title bar, named
// after the hit-test codes over them.
func titleButtons(w *mygo.Window) (names []string, supported bool) {
	mygo.RunOnMain(func() { names = win.TestCaptionButtons(w.NativeHandle()) })
	return names, true
}

func pressTitleButton(w *mygo.Window, name string) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestPressCaptionButton(w.NativeHandle(), name) })
	return ok
}

// menuBarColors returns the colors of a window's menu bar and of the line
// below it, as 0xBBGGRR.
func menuBarColors(w *mygo.Window) (bar, line uint32, supported bool) {
	mygo.RunOnMain(func() { bar, line, supported = win.TestMenuBarColors(w.NativeHandle()) })
	return bar, line, supported
}

// topNonClient returns how many pixels at the top of a window are not its
// page's, and how many a hidden title bar keeps there.
func topNonClient(w *mygo.Window) (px, want int32, supported bool) {
	mygo.RunOnMain(func() { px, want = win.TestTopNonClient(w.NativeHandle()) })
	return px, want, true
}

// frameExtension returns how far a window's frame extends over the top and
// the bottom of its client area, -1 for all over.
func frameExtension(w *mygo.Window) (top, bottom int32) {
	mygo.RunOnMain(func() { top, bottom = win.TestFrameExtension(w.NativeHandle()) })
	return top, bottom
}

// titleButtonColor puts the pointer over a window control of a hidden
// title bar and returns the color on the screen beside its glyph.
func titleButtonColor(w *mygo.Window, name string) (r, g, b uint8, ok bool) {
	mygo.RunOnMain(func() { r, g, b, ok = win.TestCaptionColor(w.NativeHandle(), name) })
	return r, g, b, ok
}

// composition reports whether a window has no redirection bitmap, for the
// material behind its page, and whether the controls of its hidden title
// bar show through DirectComposition.
func composition(w *mygo.Window) (noRedirect, composed, supported bool) {
	mygo.RunOnMain(func() { noRedirect, composed = win.TestComposed(w.NativeHandle()) })
	return noRedirect, composed, true
}

// canCompose reports whether DirectComposition is available.
func canCompose() (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestCanCompose() })
	return ok
}

// loseComposition takes the device of DirectComposition away, as a draw
// that finds it invalid does, or, with removed, as a removed GPU does.
func loseComposition(removed bool) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestLoseComposition(removed) })
	return ok
}

// failWebViews makes WebView2 fail to create the next n webviews.
func failWebViews(n int) bool {
	mygo.RunOnMain(func() { win.TestFailWebViews(n) })
	return true
}

// A Control-click is a secondary click on macOS only.
func controlClick(*mygo.Window, float64, float64) bool { return false }

func secondaryClickAsPrimary(*mygo.Window, float64, float64) bool { return false }

// composeOver does what an input method that converts typed text again
// does through IMM32: it settles the range it reconverts, then composes or
// commits.
func composeOver(w *mygo.Window, text string, caret int, commit bool, from, length int) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestComposeOver(w.NativeHandle(), text, caret, commit, from, length) })
	return ok
}

// inputClient returns the selection and the text around it that input
// methods get with IMR_DOCUMENTFEED, which holds no composition.
func inputClient(w *mygo.Window) (selected [2]int, document string, ok bool) {
	mygo.RunOnMain(func() {
		var start, length int
		document, start, length, ok = win.TestDocumentFeed(w.NativeHandle())
		selected = [2]int{start, length}
	})
	return selected, document, ok
}

func dropFiles(w *mygo.Window, x, y float64, paths []string) (over, dropped, ok bool) {
	mygo.RunOnMain(func() { over, dropped = win.TestDropFiles(w.NativeHandle(), x, y, paths) })
	return over, dropped, true
}

// The control types of elements in UI Automation.
const roleText, roleButton, roleCheckBox, roleTextField, roleSlider = "Text", "Button", "CheckBox", "Edit", "Slider"

// roleListItem is the role of the rows of a List.
const roleListItem = "ListItem"

func accessibility(w *mygo.Window) (nodes []accessNode, ok bool) {
	mygo.RunOnMain(func() {
		var list []win.TestAccessNode
		list, ok = win.TestAccessibility(w.NativeHandle())
		for _, n := range list {
			nodes = append(nodes, accessNode{n.Role, n.Label, n.Value})
		}
	})
	return nodes, ok
}

func accessPerform(w *mygo.Window, label, action, value string) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestAccessibilityPerform(w.NativeHandle(), label, action, value) })
	return ok
}

// Typing into native UI is only automated on macOS.
func clickAndType(*mygo.Window, float64, float64, string) bool { return false }
func compose(*mygo.Window, string, int, bool) bool             { return false }

// Only Linux draws native UI in a GtkGLArea, nor waits to load the GPU's
// driver.
func glSurface(*mygo.Window) (string, []byte, int, int, bool) { return "", nil, 0, 0, false }
func memoryUI(*testing.T) bool                                { return false }
func surfaceOnScreen(*mygo.Window) ([]byte, bool)             { return nil, false }

// screenColor returns the color the screen shows at (x, y), in DIPs, in a
// window showing native UI, or false when the screen cannot be read.
func screenColor(w *mygo.Window, x, y float64) (r, g, b uint8, ok bool) {
	mygo.RunOnMain(func() { r, g, b, ok = win.TestSurfacePixel(w.NativeHandle(), x, y) })
	return r, g, b, ok
}

// Only macOS has key-value observing.
func observe(*mygo.Window) (func(), bool) { return nil, false }

// rightClick clicks (x, y) in a window showing native UI with the
// secondary button, with the messages a mouse sends.
func rightClick(w *mygo.Window, x, y float64) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestRightClickSurface(w.NativeHandle(), x, y) })
	return ok
}

// popupMenus returns the labels of the items of the context menus shown.
// The modal loop of a menu runs the main thread's work.
func popupMenus() (menus [][]string, supported bool) {
	mygo.RunOnMain(func() { menus = win.TestPopups() })
	return menus, true
}

func choosePopupItem(label string) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestChoosePopupItem(label) })
	return ok
}

func popupItemEnabled(label string) (enabled, ok bool) {
	mygo.RunOnMain(func() { enabled, ok = win.TestPopupItemEnabled(label) })
	return enabled, ok
}

// Input methods keep the keys typed while they compose from the content
// themselves here (GTK's filtering, IMM32's VK_PROCESSKEY), which a
// composition the test makes up does not show.
func pressKey(*mygo.Window, uint16, string) bool { return false }

func pressKeyComposing(*mygo.Window, uint16, string, string, string) bool { return false }
func pressKeyComposingOver(*mygo.Window, uint16, string, string, string, int, int) bool {
	return false
}

// dragFiles drags files from another application to (x, y) of a window of
// native UI and drops them, as OLE does, waiting for the target to answer.
func dragFiles(w *mygo.Window, x, y float64, paths []string) (dropped, ok bool) {
	mygo.RunOnMain(func() { dropped = win.TestDragFiles(w.NativeHandle(), x, y, paths) })
	return dropped, true
}

// OLE routes a drag to a window's drop target as a whole, whose answer does
// not follow the pointer within it.
func dropFilesFrom(*mygo.Window, float64, float64, float64, float64, []string) (bool, bool, bool) {
	return false, false, false
}

// pressTab presses Tab, with Shift when back, on the keyboard, in the
// window brought to the front.
func pressTab(w *mygo.Window, back bool) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestForeground(w.NativeHandle()) })
	if !ok {
		return false
	}
	if !back {
		mygo.RunOnMain(func() { win.TestPressKeys(0x09) }) // VK_TAB
		return true
	}
	// The keyboard hook of an input method, as EVKey's, lets Shift through
	// but sends Tab again after it, by when Shift would be up: Shift stays
	// down until the app has read Tab. The callers wait for what the Tab
	// before did, so no Tab is left to read that would flip the bit.
	var toggled bool
	mygo.RunOnMain(func() {
		toggled = win.TestKeyToggled(0x09)
		win.TestKeysDown(0x10) // VK_SHIFT
		win.TestPressKeys(0x09)
	})
	// A Tab never read fails the caller's wait for what it does.
	wait.Poll(func() (read bool) {
		mygo.RunOnMain(func() { read = win.TestKeyToggled(0x09) != toggled })
		return read
	})
	mygo.RunOnMain(func() { win.TestKeysUp(0x10) })
	return true
}

// AppKit's older accessibility API is macOS's.
func axAttribute(*mygo.Window, string, string) (string, bool, bool, bool) {
	return "", false, false, false
}

// pressEscape presses Escape, as the keyboard does.
func pressEscape(*mygo.Window) bool {
	mygo.RunOnMain(func() { win.TestPressKeys(0x1B) }) // VK_ESCAPE
	return true
}

// keyboardTarget says where keys typed now go, for a test whose key
// went astray.
func keyboardTarget(w *mygo.Window) (s string) {
	mygo.RunOnMain(func() { s = win.TestKeyboard(w.NativeHandle()) })
	return s
}

// Windows shows no document but the title.
func documentChrome(w *mygo.Window) (title, file string, icon, edited, supported bool) {
	mygo.RunOnMain(func() { title = win.TestWindowTitle(w.NativeHandle()) })
	return title, "", false, false, true
}

func sheet(*mygo.Window) ([]string, []string, bool, bool) { return nil, nil, false, false }
func endSheetButton(*mygo.Window, int) bool               { return false }

func panelStyles(w *mygo.Window) (tool, topmost, owned, supported bool) {
	mygo.RunOnMain(func() { tool, topmost, owned = win.TestPanelStyles(w.NativeHandle()) })
	return tool, topmost, owned, true
}

// trayMenuIcons returns the items of the tray's menu, built as when it
// opens, by text, true for those with a bitmap.
func trayMenuIcons() (icons map[string]bool, supported bool, err error) {
	mygo.RunOnMain(func() { icons = win.TestTrayMenuImages() })
	return icons, true, nil
}

// throttlingOff reports whether the page of w, or of its first web view,
// is set up to keep running while it can't be seen, and how many of the
// settings that take the platform has.
func throttlingOff(w *mygo.Window, webView bool) (off bool, settings int) {
	mygo.RunOnMain(func() { off, settings = win.TestBackgroundThrottlingOff(w.NativeHandle(), webView) })
	return off, settings
}

// WebView2 already follows the display's refresh rate without a feature flag.
func highRefreshRate(*mygo.Window, int) (bool, bool) { return false, false }

// WebView2 tells no capture.
func mockCapture(*mygo.Window) bool { return false }

// pageGestures reports whether a swipe navigates and a pinch zooms the page
// of a window, or with webView 0 or more, of its web view of that index.
func pageGestures(w *mygo.Window, webView int) (swipe, pinch, ok bool) {
	mygo.RunOnMain(func() { swipe, pinch, ok = win.TestPageGestures(w.NativeHandle(), webView) })
	return swipe, pinch, ok
}

// WebView2 takes touch input from Windows' pointer messages, which a test
// can't send it.
func pinchPage(*mygo.Window, int, float64, float64, ...float64) bool { return false }

// pageMenusHooked tells that the tests can right-click a page and read
// the menu it opens, through rightClickPage, pageMenu, choosePageMenuItem
// and dismissPageMenu. A menu WebView2 draws itself can't be read: the
// tests change theirs, which MyGo draws.
const pageMenusHooked = true

// rightClickPage right-clicks (x, y) in a window's page, with the
// DevTools protocol's mouse events.
func rightClickPage(w *mygo.Window, x, y float64) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestRightClickPage(w.NativeHandle(), x, y) })
	return ok
}

// pageMenu returns the labels of the items of the context menu MyGo
// draws over a page, "-" for separators, and whether one is shown. The
// modal loop of a menu runs the main thread's work.
func pageMenu() (labels []string, shown bool) {
	mygo.RunOnMain(func() { labels, shown = win.TestPageMenu() })
	return labels, shown
}

// choosePageMenuItem chooses an item of that menu by its label.
func choosePageMenuItem(label string) (ok bool) {
	mygo.RunOnMain(func() { ok = win.TestChoosePageMenuItem(label) })
	return ok
}

func dismissPageMenu() { mygo.RunOnMain(win.TestEndMenu) }

// takeForeground brings a window to the foreground, after Alt pressed and
// released when Windows refuses it: a process that sent the last input may
// take the foreground.
func takeForeground(w *mygo.Window) {
	mygo.RunOnMain(func() {
		if !win.TestForeground(w.NativeHandle()) {
			win.TestPressKeys(0x12) // VK_MENU
			win.TestForeground(w.NativeHandle())
		}
	})
}

// pressLetter presses the key of an uppercase letter, with Ctrl held when
// cmd is set, like a keyboard, in the window brought to the foreground.
func pressLetter(w *mygo.Window, letter byte, cmd bool) (ok bool) {
	mygo.RunOnMain(func() {
		if ok = win.TestForeground(w.NativeHandle()); !ok {
			return
		}
		if cmd {
			win.TestPressKeys(0x11, letter) // VK_CONTROL
		} else {
			win.TestPressKeys(letter)
		}
	})
	return ok
}

// pressPageLetter presses the key of an uppercase letter in a foreground window showing a web page.
func pressPageLetter(w *mygo.Window, letter byte) bool {
	return pressLetter(w, letter, false)
}

func glassTint(*mygo.Window) (red, green, blue, alpha float64, ok bool) { return 0, 0, 0, 0, false }

func nativeGlassSupported() bool { return false }

func nativeGlass(*mygo.Window) (class string, frame [4]float64, style int, ok bool) {
	return "", frame, 0, false
}

func nativeGlassTint(*mygo.Window) (red, green, blue, alpha float64) { return 0, 0, 0, 0 }

func activateApp() {}

func hitView(*mygo.Window, float64, float64) string { return "" }

func checkActivationHit(t *testing.T, w *mygo.Window, kind string, enabled bool) {
	t.Helper()
	var res uintptr
	var cls string
	eventually(t, "the content window placed", func() bool {
		mygo.RunOnMain(func() { res, cls = win.TestMouseActivate(w.NativeHandle(), 100, 100) })
		if kind == "page" {
			if enabled {
				return cls == "MyGoWindow"
			}
			return cls != "" && cls != "MyGoWindow"
		}
		return cls == "MyGoSurface"
	})
	want := uintptr(1) // MA_ACTIVATE
	if enabled {
		want = 2 // MA_ACTIVATEANDEAT
	}
	if res != want {
		t.Fatalf("WM_MOUSEACTIVATE on %s (%s) = %d, want %d", kind, cls, res, want)
	}
}

func requireForeground(t *testing.T, w *mygo.Window) {
	t.Helper()
	takeForeground(w)
	var front bool
	mygo.RunOnMain(func() { front = win.TestForeground(w.NativeHandle()) })
	if !front {
		t.Skip("windows cannot take foreground in this session (non-input desktop)")
	}
}

// Only X servers keep a keyboard's state for the tests after a test: see
// left_behind_linux_test.go.
func keyboardState() (state string, restore func()) { return "", func() {} }

// pointerOnContent moves the system's pointer to (x, y) DIPs of w's
// content, as a mouse would: what was under the pointer before, as a panel
// that opened under it, is hovered no more.
func pointerOnContent(w *mygo.Window, x, y float64) {
	mygo.RunOnMain(func() { win.TestInputMove(w.NativeHandle(), x, y) })
}

// accessCan reports whether assistive technology can do an action: on
// Windows, all the tests do.
func accessCan(string) bool { return true }

// gtkMinor is GTK's minor version on Linux, 0 elsewhere.
func gtkMinor() int { return 0 }
