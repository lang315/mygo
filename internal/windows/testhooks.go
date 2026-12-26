//go:build windows && (amd64 || arm64)

package windows

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/egoist/mygo/internal/accelerator"
)

// The functions in this file drive native UI the way a user would, for the
// GUI tests in internal/e2e. They must run on the main thread.

// TestActivateMenuItem activates an item of a window's menu bar, found by
// the labels along its path, e.g. TestActivateMenuItem(hwnd, "File", "New").
// plugins/automation's menu request chooses items with it too.
func TestActivateMenuItem(hwnd uintptr, path ...string) error {
	w, cmd, err := menuCommandAt(hwnd, path)
	if err == nil {
		theBackend.menuCommand(cmd, w)
	}
	return err
}

// TestMenuItemEnabled reports whether an item of a window's menu bar,
// found as TestActivateMenuItem finds it, is enabled once its menu opens.
func TestMenuItemEnabled(hwnd uintptr, path ...string) (bool, error) {
	_, cmd, err := menuCommandAt(hwnd, path)
	if err != nil {
		return false, err
	}
	e := theBackend.menus.entries[cmd]
	procSendMessageW.Call(hwnd, wmInitMenuPopup, e.menu, 0)
	state, _, _ := procGetMenuState.Call(e.menu, uintptr(cmd), mfByCommand)
	if uint32(state) == 0xFFFFFFFF {
		return false, fmt.Errorf("mygo: no state for menu item %q", path[len(path)-1])
	}
	return state&mfGrayed == 0, nil
}

// menuCommandAt finds an item of a window's menu bar by the labels along
// its path, and returns the window and the item's command.
func menuCommandAt(hwnd uintptr, path []string) (*window, uint16, error) {
	w := theBackend.windows[hwnd]
	if w == nil || w.menu == nil {
		return nil, 0, fmt.Errorf("mygo: the window has no menu bar")
	}
	items := w.menu.Items
	for i, label := range path {
		found := false
		for _, it := range items {
			if it.Label != label {
				continue
			}
			found = true
			if i == len(path)-1 {
				for cmd, e := range theBackend.menus.entries {
					if e.uid == it.ID && e.owner == w.owner {
						return w, cmd, nil
					}
				}
				return nil, 0, fmt.Errorf("mygo: menu item %q is not a command", label)
			}
			if it.Submenu == nil {
				return nil, 0, fmt.Errorf("mygo: menu %q has no submenu", label)
			}
			items = it.Submenu.Items
			break
		}
		if !found {
			return nil, 0, fmt.Errorf("mygo: no menu item %q", label)
		}
	}
	return nil, 0, fmt.Errorf("mygo: no menu item")
}

// menuItemHasIcon reports whether the item at pos of menu shows an icon: a
// bitmap, or the icon of an item MyGo draws (menudraw.go).
func menuItemHasIcon(menu uintptr, pos int) (bool, error) {
	mi := menuItemInfo{Mask: miimBitmap | miimData}
	mi.Size = uint32(unsafe.Sizeof(mi))
	if ok, _, err := procGetMenuItemInfoW.Call(menu, uintptr(pos), 1, uintptr(unsafe.Pointer(&mi))); ok == 0 {
		return false, err
	}
	l := theBackend.menus.looks[mi.ItemData]
	return mi.BmpItem != 0 || l != nil && l.icon != nil, nil
}

// TestEditRole runs an edit role, including those the core leaves out of
// Windows menus, such as pasteAndMatchStyle.
func TestEditRole(hwnd uintptr, role string) bool {
	w := theBackend.windows[hwnd]
	return w != nil && editRole(w, role)
}

// TestMenuBarShown reports whether a window shows its menu bar.
func TestMenuBarShown(hwnd uintptr) bool {
	bar, _, _ := user32.NewProc("GetMenu").Call(hwnd)
	return bar != 0
}

// TestEnterMenuBar takes the keyboard to a window's menu bar, as Alt and
// F10 do, and returns once it leaves the menus. It reports false when the
// window cannot come to the front, which the keyboard needs.
func TestEnterMenuBar(hwnd uintptr) bool {
	if !TestForeground(hwnd) {
		return false
	}
	procSendMessageW.Call(hwnd, wmSysCommand, scKeyMenu, 0)
	return true
}

// TestKeyboardInThread reports whether the keyboard is in a window of the
// main thread, rather than in a page's, of WebView2's process.
func TestKeyboardInThread() bool {
	focus, _, _ := procGetFocus.Call()
	t, _, _ := procGetWindowThreadProcessId.Call(focus, 0)
	return focus != 0 && uint32(t) == currentThreadID()
}

// TestInMenuLoop reports whether a window runs a menu loop, of its bar or
// a popup, which reads the keys typed from then on.
func TestInMenuLoop(hwnd uintptr) bool {
	w := theBackend.windows[hwnd]
	return w != nil && w.inMenu
}

// TestForeground brings a window to the front, where the keyboard types,
// and reports whether it came.
func TestForeground(hwnd uintptr) bool {
	procSetForegroundWindow.Call(hwnd)
	fg, _, _ := procGetForegroundWindow.Call()
	return fg == hwnd
}

// TestForegroundState describes who is in front, for a test that finds a
// window not where it should be: the window in front (its class, title and
// process), how long ago the last input came (the right to take the front
// depends on it), and whether the window is visible or minimized. It asks for
// nothing, so it leaves the front as it is.
func TestForegroundState(hwnd uintptr) string {
	fg, _, _ := procGetForegroundWindow.Call()
	visible, _, _ := procIsWindowVisible.Call(hwnd)
	iconic, _, _ := procIsIconic.Call(hwnd)
	state := fmt.Sprintf("in front: %s; last input %v ago; the window %#x is visible %v, minimized %v",
		describeWindow(fg), power{}.IdleTime(), hwnd, visible != 0, iconic != 0)
	// The edit menu's commands go to a web view's page only while it has
	// the keyboard (editRole); the window's own focus takes it back from
	// the page (wmSetFocus).
	if w := theBackend.windows[hwnd]; w != nil && len(w.webViews) > 0 {
		focus, _, _ := user32.NewProc("GetFocus").Call()
		state += fmt.Sprintf("; a web view in it has the keyboard: %v, this thread's keyboard is at %#x", w.focusedWebView() != nil, focus)
		if w.sf != nil {
			state += fmt.Sprintf(" (the surface %#x)", w.surf().hwnd)
		}
	}
	return state
}

// TestForegroundDiag describes what a window that does not come to the front
// is up against: TestForegroundState, and what SetForegroundWindow returns for
// the window asked again now, and who is in front after. The first ask is
// Focus's, which discards the result.
func TestForegroundDiag(hwnd uintptr) string {
	state := TestForegroundState(hwnd)
	ok, _, errno := procSetForegroundWindow.Call(hwnd)
	fg, _, _ := procGetForegroundWindow.Call()
	return fmt.Sprintf("%s; SetForegroundWindow asked again returned %v (%v), then in front: %s",
		state, ok != 0, errno, describeWindow(fg))
}

// TestGrantForeground makes this process the one that received the last
// input, by sending F24 down and up, a key nothing uses. Windows lets that
// process take the front from the app in front (SetForegroundWindow), as it
// does the app a user is working in. A process nobody has used does not have
// it: a window of one started a while ago, as the tests' is once the webview
// warmed up, stays behind the app in front, and the right stays until
// another process gets input.
func TestGrantForeground() {
	const vkF24, keyUp = 0x87, 0x0002
	key := user32.NewProc("keybd_event")
	key.Call(vkF24, 0, 0, 0)
	key.Call(vkF24, 0, keyUp, 0)
}

// TestForegroundIsThisProcess reports whether the window in front is one of
// this process.
func TestForegroundIsThisProcess() bool {
	fg, _, _ := procGetForegroundWindow.Call()
	return fg != 0 && windowProcess(fg) == uint32(os.Getpid())
}

// TestMouseActivate sends WM_MOUSEACTIVATE to the deepest child window at
// (x, y) DIPs in hwnd's client area, with HTCLIENT and WM_LBUTTONDOWN, and
// returns its reply and window class name.
func TestMouseActivate(hwnd uintptr, x, y float64) (res uintptr, class string) {
	w := theBackend.windows[hwnd]
	if w == nil {
		return 0, ""
	}
	scale := float64(dpiOf(w.hwnd)) / 96
	pt := point{int32(x * scale), int32(y * scale)}
	childAt := user32.NewProc("ChildWindowFromPointEx")
	const cwpSkipInvisible, cwpSkipDisabled = 0x1, 0x2
	cur := w.hwnd
	for {
		next, _, _ := childAt.Call(cur, uintptr(uint32(pt.X))|uintptr(uint32(pt.Y))<<32, cwpSkipInvisible|cwpSkipDisabled)
		if next == 0 || next == cur {
			break
		}
		var scr point
		procClientToScreen.Call(cur, uintptr(unsafe.Pointer(&scr)))
		pt.X += scr.X
		pt.Y += scr.Y
		procScreenToClient.Call(next, uintptr(unsafe.Pointer(&pt)))
		cur = next
	}
	var buf [64]uint16
	n, _, _ := procGetClassNameW.Call(cur, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	prevPageUp := w.atePageUp
	defer func() { w.atePageUp = prevPageUp }()
	if s := w.surf(); s != nil {
		prev := s.ateUp
		defer func() { s.ateUp = prev }()
	}
	res, _, _ = procSendMessageW.Call(cur, wmMouseActivate, w.hwnd, htClient|uintptr(wmLButtonDown)<<16)
	return res, syscall.UTF16ToString(buf[:n])
}

// TestEndMenu leaves the menus, as Escape does.
func TestEndMenu() { procEndMenu.Call() }

// TestPanelStyles reports whether a window is a topmost tool window
// without a window menu, owned by the hidden application window, as
// panels are.
func TestPanelStyles(hwnd uintptr) (tool, topmost, owned bool) {
	ex := windowLong(hwnd, gwlExStyle)
	owner, _, _ := procGetNextWindow.Call(hwnd, gwOwner)
	menu := windowLong(hwnd, gwlStyle)&wsSysMenu != 0
	return ex&wsExToolWindow != 0 && !menu, ex&wsExTopmost != 0, owner != 0 && owner == theBackend.appHwnd
}

// TestActivateAccelerator runs the menu item of a window's shortcut, as its
// keys do in the page, and reports whether there is one.
func TestActivateAccelerator(hwnd uintptr, acc string) bool {
	w := theBackend.windows[hwnd]
	a, err := accelerator.Parse(acc, "windows")
	if w == nil || err != nil {
		return false
	}
	vk, ok := virtualKey(a.Key)
	if !ok {
		return false
	}
	cmd, ok := w.pageAccelerator(accelKey{vk: vk, mods: a.Modifiers})
	if ok {
		theBackend.menuCommand(cmd, w)
	}
	return ok
}

// TestSetDroppedFiles makes paths the files of the next drop on a window's
// page, as if they had been dragged there.
func TestSetDroppedFiles(hwnd uintptr, paths []string) {
	if w := theBackend.windows[hwnd]; w != nil {
		w.dropped = paths
	}
}

// TestPressKeys presses virtual keys together and releases them, like a
// keyboard would.
func TestPressKeys(keys ...byte) {
	TestKeysDown(keys...)
	TestKeysUp(keys...)
}

// TestKeysDown presses virtual keys, in order, and holds them.
func TestKeysDown(keys ...byte) {
	proc := user32.NewProc("keybd_event")
	for _, k := range keys {
		proc.Call(uintptr(k), 0, 0, 0)
	}
}

// TestKeysUp releases virtual keys, the last first.
func TestKeysUp(keys ...byte) {
	proc := user32.NewProc("keybd_event")
	const keyUp = 0x2
	for i := len(keys) - 1; i >= 0; i-- {
		proc.Call(uintptr(keys[i]), 0, keyUp, 0)
	}
}

// TestKeyToggled reports the toggle bit of a virtual key's state on the
// calling thread, the main one, which flips each time the thread reads
// the key pressed.
func TestKeyToggled(vk byte) bool {
	r, _, _ := procGetKeyState.Call(uintptr(vk))
	return r&1 != 0
}

// TestCaptionButtons returns the window controls of a window with a hidden
// title bar, left to right, named after what WM_NCHITTEST answers over
// their middles, which Windows' snap layouts rely on.
func TestCaptionButtons(hwnd uintptr) []string {
	w := theBackend.windows[hwnd]
	if w == nil || w.caption == nil {
		return nil
	}
	var names []string
	for i := range w.caption.shown {
		hit, _, _ := procSendMessageW.Call(w.caption.buttons, wmNCHitTest, 0, captionButtonPoint(w.caption, i))
		switch hit {
		case htMinButton:
			names = append(names, "minimize")
		case htMaxButton:
			names = append(names, "maximize")
		case htClose:
			names = append(names, "close")
		default:
			names = append(names, fmt.Sprint(hit))
		}
	}
	return names
}

// TestPressCaptionButton clicks a window control of a window with a hidden
// title bar: "minimize", "maximize" or "close".
func TestPressCaptionButton(hwnd uintptr, name string) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.caption == nil {
		return false
	}
	for i, b := range w.caption.shown {
		if [...]string{"minimize", "maximize", "close"}[b] != name {
			continue
		}
		lp := captionButtonPoint(w.caption, i)
		procSendMessageW.Call(w.caption.buttons, wmNCLButtonDown, b.hitTest(), lp)
		procSendMessageW.Call(w.caption.buttons, wmNCLButtonUp, b.hitTest(), lp)
		return true
	}
	return false
}

// captionButtonPoint is the screen position of the middle of the i-th
// button, as the lParam of mouse messages.
func captionButtonPoint(c *captionBar, i int) uintptr {
	var r rect
	procGetWindowRect.Call(c.buttons, uintptr(unsafe.Pointer(&r)))
	bw := (r.Right - r.Left) / int32(len(c.shown))
	x, y := r.Left+int32(i)*bw+bw/2, r.Top+(r.Bottom-r.Top)/2
	return uintptr(uint16(x)) | uintptr(uint16(y))<<16
}

// TestCaptionColor puts the pointer over a window control of a hidden
// title bar, "minimize", "maximize" or "close", as far as the control
// knows, and returns the color on the screen beside its glyph once Windows
// has composed it: what the user sees, through UpdateLayeredWindow or
// DirectComposition. The pointer leaves after.
func TestCaptionColor(hwnd uintptr, name string) (r, g, b uint8, ok bool) {
	w := theBackend.windows[hwnd]
	if w == nil || w.caption == nil {
		return 0, 0, 0, false
	}
	c := w.caption
	for i, btn := range c.shown {
		if [...]string{"minimize", "maximize", "close"}[btn] != name {
			continue
		}
		c.setHot(i)
		defer c.setHot(-1)
		dwmapi.NewProc("DwmFlush").Call() // until the next frame shows what was drawn
		var rc rect
		procGetWindowRect.Call(c.buttons, uintptr(unsafe.Pointer(&rc)))
		bw := (rc.Right - rc.Left) / int32(len(c.shown))
		x, y := rc.Left+int32(i)*bw+3, rc.Top+(rc.Bottom-rc.Top)/2
		screen, _, _ := procGetDC.Call(0)
		defer procReleaseDC.Call(0, screen)
		px, _, _ := gdi32.NewProc("GetPixel").Call(screen, uintptr(x), uintptr(y))
		if px == 0xFFFFFFFF { // CLR_INVALID
			return 0, 0, 0, false
		}
		return uint8(px), uint8(px >> 8), uint8(px >> 16), true
	}
	return 0, 0, 0, false
}

// TestComposed reports whether a window has no redirection bitmap, for the
// material behind its page, and whether the controls of its hidden title
// bar show through the DirectComposition device in use.
func TestComposed(hwnd uintptr) (noRedirect, composed bool) {
	w := theBackend.windows[hwnd]
	if w == nil {
		return false, false
	}
	c := w.caption
	return w.noRedirect, c != nil && c.comp != nil && c.comp.dev != nil && c.comp.dev == theBackend.comp
}

// TestCanCompose reports whether DirectComposition is available, which
// windows without a redirection bitmap need.
func TestCanCompose() bool { return theBackend.composition() != nil }

// TestLoseComposition takes the DirectComposition device away, as a draw
// that finds it invalid does, or, with removed, signals that its GPU device
// was removed. It reports false without a device, or, with removed,
// without the event (Windows 10 before 1607).
func TestLoseComposition(removed bool) bool {
	c := theBackend.comp
	switch {
	case c == nil, removed && c.removed == 0:
		return false
	case removed:
		procSetEvent.Call(c.removed)
	default:
		theBackend.loseComposition(errors.New("taken away by a test"))
	}
	return true
}

// testFail is what TestFailWebViews armed: n creations of webviews still fail,
// of the first window that asks for its webview after the arming (owner), and
// of no other: a window that asked before, retrying on its timer, or one made
// meanwhile, creates its webview as WebView2 does. webViewSeq numbers the
// windows by their first creation. Main thread only.
var (
	testFail struct {
		n       int
		armedAt uint64
		owner   *window
	}
	webViewSeq uint64
)

// TestFailWebViews makes the next n creations of webviews of the next window
// that asks for one fail, as WebView2 reports a failure, when it would have
// created them; 0 lets them be.
func TestFailWebViews(n int) {
	testFail.n, testFail.armedAt, testFail.owner = n, webViewSeq, nil
}

// failsWebView reports whether this creation of w's webview is to fail, and
// counts it.
func (w *window) failsWebView() bool {
	if w.webViewSeq == 0 {
		webViewSeq++
		w.webViewSeq = webViewSeq
	}
	if testFail.n <= 0 || w.webViewSeq <= testFail.armedAt {
		return false
	}
	if testFail.owner == nil {
		testFail.owner = w
	}
	if testFail.owner != w {
		return false
	}
	testFail.n--
	return true
}

// TestPageController reports whether the controller of a window's page is
// visible, and the page's MemoryUsageTargetLevel (ICoreWebView2_19), -1 on
// runtimes older than it; ok is false until the web view is made.
func TestPageController(hwnd uintptr) (visible bool, memoryTarget int, ok bool) {
	w := theBackend.windows[hwnd]
	if w == nil || w.controller == 0 || w.webview == 0 {
		return false, 0, false
	}
	var v int32
	comCall(w.controller, ctlGetIsVisible, uintptr(unsafe.Pointer(&v)))
	memoryTarget = -1
	if wv19 := queryInterface(w.webview, &iidICoreWebView2_19); wv19 != 0 {
		var level int32
		if !failed(comCall(wv19, wv19GetMemoryUsageTargetLevel, uintptr(unsafe.Pointer(&level)))) {
			memoryTarget = int(level)
		}
		release(wv19)
	}
	return v != 0, memoryTarget, true
}

// TestTopNonClient returns how many pixels at the top of a window are not
// its client area, and how many a hidden title bar keeps there on this
// version of Windows: one on Windows 11, none on Windows 10.
func TestTopNonClient(hwnd uintptr) (px, want int32) {
	var r rect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	var origin point
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	if windows11() {
		want = 1
	}
	return origin.Y - r.Top, want
}

// TestFrameExtension returns how far a window's frame extends over the top
// and the bottom of its client area, -1 for all over.
func TestFrameExtension(hwnd uintptr) (top, bottom int32) {
	w := theBackend.windows[hwnd]
	if w == nil {
		return 0, 0
	}
	return w.glass.Top, w.glass.Bottom
}

// TestClickSurface clicks (x, y), in DIPs, in a window showing native UI,
// with the messages a mouse sends. It reports false for a window showing a
// web page.
func TestClickSurface(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil {
		return false
	}
	scale := float64(w.surf().dpi()) / 96
	lp := uintptr(uint16(int16(y*scale)))<<16 | uintptr(uint16(int16(x*scale)))
	const mkLButton = 1
	procSendMessageW.Call(w.surf().hwnd, wmMouseMove, 0, lp)
	procSendMessageW.Call(w.surf().hwnd, wmLButtonDown, mkLButton, lp)
	procSendMessageW.Call(w.surf().hwnd, wmLButtonUp, 0, lp)
	return true
}

// screenPoint is a point of a window showing native UI, in DIPs from its
// top-left corner, on the screen in physical pixels.
func screenPoint(w *window, x, y float64) point {
	scale := float64(w.surf().dpi()) / 96
	pt := point{int32(x * scale), int32(y * scale)}
	procClientToScreen.Call(w.surf().hwnd, uintptr(unsafe.Pointer(&pt)))
	return pt
}

// TestOwnWindowAt reports whether the top-level window at a point of a window
// showing native UI belongs to this process: the window itself, or another
// of the app's, rather than another app's over it.
func TestOwnWindowAt(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil {
		return false
	}
	return ownWindow(rootAt(screenPoint(w, x, y)))
}

// ownWindow reports whether a top-level window belongs to this process.
func ownWindow(h uintptr) bool { return h != 0 && windowProcess(h) == uint32(syscall.Getpid()) }

// screenPointForInput is a point of a window, in DIPs from the top-left
// corner of its surface, or of its client area without one, on the screen
// in physical pixels.
func screenPointForInput(w *window, x, y float64) point {
	if w.surf() != nil {
		return screenPoint(w, x, y)
	}
	scale := float64(dpiOf(w.hwnd)) / 96
	pt := point{int32(x * scale), int32(y * scale)}
	procClientToScreen.Call(w.hwnd, uintptr(unsafe.Pointer(&pt)))
	return pt
}

func pumpInputMessages(stopMsg uint32) (stopped, gotQuit bool) {
	var m msg
	for {
		if r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove); r == 0 {
			return false, false
		}
		if m.Message == wmQuit {
			procPostQuitMessage.Call(m.WParam) // for the loop running outside
			return false, true
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		if stopMsg != 0 && m.Message == stopMsg {
			return true, false
		}
	}
}

// awaitShown waits for a window to show before the system's input goes to
// it, as a user clicks what shows. A window of native UI is cloaked until a
// frame shows in it (reveal): one shown before its first frame is active,
// focused and ready to show (OnReadyToShow) before it uncloaks, once DWM
// composed the frame. And Windows routes a press that comes a millisecond
// or two after a window uncloaked as though the window were not there yet:
// to the window under it, on GitHub's runners the desktop, whose
// activation takes the foreground from the app, while the window gets
// neither the press nor the release. So awaitShown handles the messages
// that come until the window uncloaked, then waits for DWM to compose what
// windows uncloaked since it last waited.
func awaitShown(w *window) {
	for deadline := time.Now().Add(10 * time.Second); w.surf() != nil && w.surf().cloaked && !w.closed && w.IsVisible() && time.Now().Before(deadline); {
		procMsgWaitForMultipleObjectsEx.Call(0, 0, 100, qsAllInput, mwmoInputAvailable)
		if _, gotQuit := pumpInputMessages(0); gotQuit {
			return
		}
	}
	if w.b.uncloaked {
		w.b.uncloaked = false
		awaitComposition()
	}
}

// TestInputClick clicks a point of a window with the system's input, as a
// mouse does: the window it lands on activates as for the user. It waits
// for the window to show first (awaitShown). For native UI, the system delivers the click later, through the thread's queue:
// TestInputClick handles the messages that come until the release reaches a
// window of the app, so that the app handled the click when it returns. For
// a window showing a web page, WebView2 handles the click in its own
// process, so callers wait on the page after TestInputClick returns.
//
// missed says why the click did not reach the app, and is empty when it
// did. Another app's window over the point (after bringing the window to the
// front) would take the click, so none is sent: missed describes that window
// and the one in front. A window of the app that takes no click, a parent its
// modal child disables, is clicked all the same and returns at once, as no
// release will come. If no release came within the given time, missed
// describes the window under the point and the one in front, and what may
// keep the click from coming back (diagnoseClick).
//
// The system sends a button to the window it last found under the cursor, which
// it updates as the mouse moves, and which lags behind a window that appeared
// under a cursor that stayed: the button went to the window that was there
// (the runner's terminal), or to none, and never came back. So the cursor
// moves off the point and onto it, and the click waits for that move to reach a
// window of the app. moves says how many times it moved: more than one means
// the first move did not reach it.
//
// Another app's window can rise over the point after that check: Windows
// raises the next window in front, the runner's terminal, when the window of
// the test before closes. A click that no window of the app received, with
// such a window over its point, went to it: the window is brought to the
// front and clicked again (clickWentElsewhere). A click that may have reached
// the app is never sent twice.
//
// The system can also drop the button with the window in front and under the
// point, which leaves no window in front: a move sent after the button then
// reaches the app with no button before it, and the window of the app that
// was in front at the start is brought back to the front (resendFront) and the
// window clicked again. resent says when that happened.
func TestInputClick(hwnd uintptr, x, y float64, within time.Duration) (ok bool, missed string, moves int, resent string) {
	w := theBackend.windows[hwnd]
	lastClick = ""
	if w == nil {
		return false, "", 0, ""
	}
	awaitShown(w)
	if w.closed {
		return false, "", 0, ""
	}
	if w.sf == nil {
		pt := screenPointForInput(w, x, y)
		user32.NewProc("SetCursorPos").Call(uintptr(pt.X), uintptr(pt.Y))
		mouse := user32.NewProc("mouse_event")
		const leftDown, leftUp = 0x0002, 0x0004
		mouse.Call(leftDown, 0, 0, 0, 0)
		mouse.Call(leftUp, 0, 0, 0, 0)
		pumpInputMessages(0)
		return true, "", 0, ""
	}
	pt := screenPoint(w, x, y)
	// A window shown while another app is in front can stay behind it,
	// whose window over the point then takes the click: bring w to the
	// front first, as a user does. A window of the app there, such as a
	// parent its modal child disables, is left as it is.
	var raised string
	front, _, _ := procGetForegroundWindow.Call()
	// Who was in front along the way, for a click that did not come back:
	// when the front went, and to whom.
	var fronts strings.Builder
	fronts.WriteString("; in front at the start: " + describeWindow(front))
	// No window of the app is in front, as after the test before closed
	// the one that was: a click on w then reached the app's move and
	// lost its button (TestParentStaysBlockedWhileAModalChildIsOpen).
	// Bring w to the front first, as for another app's window over it,
	// with the right to take the front (TestGrantForeground). A disabled
	// parent and a window that never activates (WS_EX_NOACTIVATE: a
	// flyout, a window not Focusable) are left as they are.
	raise := func(when string) {
		fg, _, _ := procGetForegroundWindow.Call()
		enabled, _, _ := procIsWindowEnabled.Call(w.hwnd)
		if ownWindow(fg) || rootAt(pt) != w.hwnd || enabled == 0 || windowLong(w.hwnd, gwlExStyle)&wsExNoActivate != 0 {
			return
		}
		TestGrantForeground()
		ok, _, _ := procSetForegroundWindow.Call(w.hwnd)
		now, _, _ := procGetForegroundWindow.Call()
		raised += fmt.Sprintf("; %s %s was in front, and bringing the window to the front returned %v, with %s in front",
			when, describeWindow(fg), ok != 0, describeWindow(now))
	}
	if under := rootAt(pt); !ownWindow(under) {
		procSetForegroundWindow.Call(w.hwnd)
		fg, _, _ := procGetForegroundWindow.Call()
		raised = fmt.Sprintf("; before the click %s was there, and after bringing the window to the front %s, with %s in front",
			describeWindow(under), describeWindow(rootAt(pt)), describeWindow(fg))
	} else {
		raise("before the click")
	}
	// The window under the point is read where it is reported: one that
	// appeared after the click shows.
	describe := func() string {
		fg, _, _ := procGetForegroundWindow.Call()
		return fmt.Sprintf("%s, with %s in front%s", describeWindow(rootAt(pt)), describeWindow(fg), raised)
	}
	deadline := time.Now().Add(within)
	var placed uintptr
	downs := 0        // for the diagnosis of a click that did not come back
	var seen []string // the mouse messages the loop handled, for the same
	again := w.hwnd   // the window brought to the front before the click is sent again
	for attempt := 0; time.Now().Before(deadline); attempt++ {
		if attempt > 0 {
			// The click went to another app's window that rose over the
			// point after the check: the runner's terminal, which Windows
			// raises when a window of the app closes; or to no window. Bring
			// the window back to the front, as a user does, and click again;
			// or, for a button that went nowhere, the window that was in
			// front at the start (resendFront).
			if again != w.hwnd {
				TestGrantForeground()
			}
			procSetForegroundWindow.Call(again)
		}
		under := rootAt(pt)
		if !ownWindow(under) {
			if attempt == 0 {
				return true, describe(), 0, ""
			}
			procMsgWaitForMultipleObjectsEx.Call(0, 0, 50, qsAllInput, mwmoInputAvailable)
			continue
		}
		enabled, _, _ := procIsWindowEnabled.Call(under)
		// A window its modal child disables takes no mouse messages: there is
		// no move to wait for.
		if enabled != 0 {
			m, reached, quit := moveCursorTo(pt, deadline)
			moves += m
			if quit {
				return true, "", moves, resent
			}
			if !reached {
				return true, describe() + fmt.Sprintf("; the cursor moved %d times to (%d, %d) and no move reached a window of the app", moves, pt.X, pt.Y) + resent, moves, resent
			}
		}
		// The window can have gone under another's since the check, or the
		// move: a click now would go to that window.
		if !ownWindow(rootAt(pt)) {
			procMsgWaitForMultipleObjectsEx.Call(0, 0, 50, qsAllInput, mwmoInputAvailable)
			continue
		}
		// The front can go while the cursor moves (unproven: the failure
		// that lost its button said nothing of a raise before the click).
		fg, _, _ := procGetForegroundWindow.Call()
		fronts.WriteString("; after the move: " + describeWindow(fg))
		raise("after the move")
		if again != w.hwnd && w.active {
			// The click sent again is not the one sent first: an inactive
			// window's press, which ConsumeActivationClick eats, became an
			// active one's.
			resent += fmt.Sprintf("; the window was active before click %d, with %s in front after the move%s", attempt+1, describeWindow(fg), raised)
		}
		placed, _, _ = user32.NewProc("SetCursorPos").Call(uintptr(pt.X), uintptr(pt.Y))
		if attempt > 0 {
			lastClick += "; "
		}
		lastClick += fmt.Sprintf("click %d, before the button: %s", attempt+1, clickState(w, x, y))
		mouse := user32.NewProc("mouse_event")
		const leftDown, leftUp = 0x0002, 0x0004
		mouse.Call(leftDown, 0, 0, 0, 0)
		mouse.Call(leftUp, 0, 0, 0, 0)
		if enabled == 0 {
			return true, "", moves, resent
		}
		pumped := false
		var mark point // where the move after a button that may have gone nowhere goes
		marked, lost := false, false
		for time.Now().Before(deadline) {
			procMsgWaitForMultipleObjectsEx.Call(0, 0, 100, qsAllInput, mwmoInputAvailable)
			var m msg
			for !lost {
				if r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove); r == 0 {
					break
				}
				if m.Message == wmQuit {
					procPostQuitMessage.Call(m.WParam) // for the loop running outside
					return true, "", moves, resent
				}
				if m.Message == wmLButtonDown {
					downs++
				}
				if mouseMessage(m.Message) && len(seen) < 16 {
					seen = append(seen, fmt.Sprintf("%#x to %#x", m.Message, m.HWnd))
				}
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
				procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
				if m.Message == wmLButtonDown || m.Message == wmLButtonUp {
					lastClick += fmt.Sprintf("; %#x to %#x, then %s", m.Message, m.HWnd, clickState(w, x, y))
				}
				if m.Message == wmLButtonUp {
					return true, "", moves, resent
				}
				// The system routes the mouse's input in order: the move sent
				// after the button reached the app with no button before it, so
				// the button went to no window of the app.
				lost = marked && downs == 0 && m.Message == wmMouseMove && abs32(m.Pt.X-mark.X) <= 1 && abs32(m.Pt.Y-mark.Y) <= 1 && ownWindow(rootOf(m.HWnd))
			}
			if lost {
				fg, _, _ := procGetForegroundWindow.Call()
				resent += fmt.Sprintf("; the button of click %d went to no window of the app, with %s in front (%s), and it was clicked again", attempt+1, describeWindow(fg), clickState(w, x, y))
				again = resendFront(front, w.hwnd, ownWindow(front))
				break
			}
			// Messages of the click wait in the queue a moment: once they have
			// been handled and none of the app's windows is under the point,
			// the click went elsewhere. A slow app that has not answered while
			// its window is under the point gets no second click.
			if pumped && clickWentElsewhere(downs, ownWindow(rootAt(pt))) {
				again = w.hwnd
				break
			}
			if !pumped {
				fg, _, _ := procGetForegroundWindow.Call()
				fronts.WriteString("; after the button: " + describeWindow(fg))
				// The front went at the button, to no window of the app, and
				// the button has not come (TestParentStaysBlockedWhileAModalChildIsOpen:
				// it never did, with the window still under the point). A move
				// sent now comes after the button, if it came: when it reaches
				// the app first, the button is clicked again, as it went nowhere.
				if downs == 0 && !ownWindow(fg) {
					for _, dx := range []int32{4, -4} {
						if p := (point{pt.X + dx, pt.Y}); rootAt(p) == w.hwnd {
							mark, marked = p, true
							absoluteMove(mark)
							break
						}
					}
				}
			}
			pumped = true
		}
	}
	return true, describe() + diagnoseClick(pt, placed != 0, downs, seen) + fmt.Sprintf("; the cursor moved %d times to reach the window", moves) + fronts.String() + resent + windowsAbove(w.hwnd), moves, resent
}

// lastClick describes what the last click TestInputClick sent to a window
// showing native UI did (TestLastClick). Main thread only.
var lastClick string

// TestLastClick describes the last click TestInputClick sent to a window
// showing native UI, for a test that fails after it: the window's state
// (clickState) as the button was sent, and after each button message the
// loop handled, with the message and the window it went to. A press that
// WM_MOUSEACTIVATE ate (ConsumeActivationClick) never reaches the queue:
// only its release shows, which ateUp eats.
func TestLastClick() string { return lastClick }

// TestClickState is clickState for a point of a window, in DIPs from the
// top-left corner of its surface, as a test that failed finds it.
func TestClickState(hwnd uintptr, x, y float64) string {
	w := theBackend.windows[hwnd]
	if w == nil {
		return "the window is gone"
	}
	return clickState(w, x, y)
}

// clickState says what decides where a button over a window showing native
// UI goes: whether the window is active (an inactive one with
// ConsumeActivationClick eats the press, and ateUp its release), a press the
// content holds (buttons), whether a web view took a press (webCapture) and
// whether one is under the point, which a press is sent on to, and whether a
// web view has the keyboard (its GotFocus came).
func clickState(w *window, x, y float64) string {
	fg, _, _ := procGetForegroundWindow.Call()
	st := fmt.Sprintf("active %v, in front %v", w.active, fg == w.hwnd)
	s := w.surf()
	if s == nil {
		return st
	}
	st += fmt.Sprintf(", ateUp %#x, buttons %d, a web view took a press %v, a web view under the point %v, a web view has the keyboard %v",
		s.ateUp, s.buttons, s.webCapture != nil, s.webViewAt(x, y) != nil, w.focusedWebView() != nil)
	// What webViewAt read: none placed means no frame with the view reached
	// the surface; a placement that excludes the point is what the content
	// sent; one with no composition controller is a view not made yet.
	st += fmt.Sprintf(", %d placed", len(s.placed))
	for _, p := range s.placed {
		st += fmt.Sprintf(" [frame %v, clip %v, covers %v, at the point %v", p.Frame, p.Clip, p.Covers, p.At(x, y))
		if v, ok := p.WebView.(*window); ok {
			st += fmt.Sprintf(", closed %v, comp %v, controller %v, shown %v", v.closed, v.comp != 0, v.controller != 0, v.shown)
		} else {
			st += fmt.Sprintf(", a %T", p.WebView)
		}
		st += "]"
	}
	return st
}

// windowsAbove lists the visible top-level windows of other processes above
// h, in z-order, for a click that did not come back: one may have taken it.
// It walks the windows with GetWindow, as EnumWindows would make a callback.
func windowsAbove(h uintptr) string {
	var above []string
	for c, _, _ := procGetTopWindow.Call(0); c != 0 && c != h && len(above) < 8; c, _, _ = procGetNextWindow.Call(c, gwHwndNext) {
		if v, _, _ := procIsWindowVisible.Call(c); v != 0 && !ownWindow(c) {
			above = append(above, describeWindow(c))
		}
	}
	return fmt.Sprintf("; visible windows of other processes above it: %d %v", len(above), above)
}

// mouseMessage reports whether a message is one of the mouse's, in the
// client area (WM_MOUSEMOVE to WM_MOUSEHWHEEL) or outside it
// (WM_NCMOUSEMOVE to WM_NCXBUTTONDBLCLK).
func mouseMessage(m uint32) bool { return m >= 0x0200 && m <= 0x020E || m >= 0x00A0 && m <= 0x00AD }

// clickWentElsewhere reports whether a click that no window of the app has
// received, with another app's window now over its point, went to that
// window: sending it again to the app's window is then not a double click.
func clickWentElsewhere(downs int, ownUnderPoint bool) bool { return downs == 0 && !ownUnderPoint }

// resendFront returns the window to bring to the front before a click whose
// button went to no window is sent again: the app's window that was in front
// when the click started, so the click sent again finds w as the first did.
// Raising w would make it active, and the press ConsumeActivationClick eats
// on an inactive window a click of an active one (TestConsumeActivationClick
// counted two clicks).
func resendFront(start, w uintptr, startOwn bool) uintptr {
	if startOwn {
		return start
	}
	return w
}

// moveCursorTo moves the cursor off pt and onto it with the system's input,
// as a mouse does, and handles messages until the move onto pt reaches a
// window of the app, which says the system found the app's window under the
// cursor. It moves again when the move did not come within a second, and
// returns how many moves it made, and whether one reached the app before the
// deadline. quit is set when the app is quitting.
func moveCursorTo(pt point, deadline time.Time) (moves int, reached, quit bool) {
	for time.Now().Before(deadline) {
		moves++
		absoluteMove(point{pt.X + 1, pt.Y})
		absoluteMove(pt)
		attempt := time.Now().Add(time.Second)
		for time.Now().Before(attempt) && time.Now().Before(deadline) {
			procMsgWaitForMultipleObjectsEx.Call(0, 0, 100, qsAllInput, mwmoInputAvailable)
			var m msg
			for {
				if r, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, pmRemove); r == 0 {
					break
				}
				if m.Message == wmQuit {
					procPostQuitMessage.Call(m.WParam) // for the loop running outside
					return moves, false, true
				}
				procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
				procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
				// The point of a message is where the cursor was as it was posted.
				if m.Message == wmMouseMove && abs32(m.Pt.X-pt.X) <= 1 && abs32(m.Pt.Y-pt.Y) <= 1 && ownWindow(rootOf(m.HWnd)) {
					return moves, true, false
				}
			}
		}
	}
	return moves, false, false
}

func abs32(n int32) int32 {
	if n < 0 {
		return -n
	}
	return n
}

// absoluteMove moves the cursor to a point of the screen, in physical
// pixels, with an input event, which the system routes to the window under
// it (SetCursorPos sends none).
func absoluteMove(pt point) {
	const (
		move, absolute, virtualDesk        = 0x0001, 0x8000, 0x4000
		smXVirtual, smYVirtual, smCX, smCY = 76, 77, 78, 79
	)
	metric := func(i uintptr) int32 { r, _, _ := user32.NewProc("GetSystemMetrics").Call(i); return int32(r) }
	x0, y0, cx, cy := metric(smXVirtual), metric(smYVirtual), metric(smCX), metric(smCY)
	// 0..65535 over the virtual screen, rounded up so that the pixel is the point's.
	norm := func(v, from, size int32) uintptr {
		return uintptr((int64(v-from)*65536 + int64(size) - 1) / int64(size))
	}
	user32.NewProc("mouse_event").Call(move|absolute|virtualDesk, norm(pt.X, x0, cx), norm(pt.Y, y0, cy), 0, 0)
}

// rootOf returns the top-level window of h.
func rootOf(h uintptr) uintptr {
	const gaRoot = 2
	if root, _, _ := user32.NewProc("GetAncestor").Call(h, gaRoot); root != 0 {
		return root
	}
	return h
}

// diagnoseClick describes what may keep a click from coming back, for the
// message of one that did not: whether the button went down in the loop
// (and since no release came, it never came up), whether the system took
// the cursor to the point, whether the desktop that takes input is the
// one of this thread, and who is in front; the mouse messages the loop
// handled, and what this thread's windows hold (GUITHREADINFO): a capture,
// a move or a menu takes the button elsewhere. It runs only then.
func diagnoseClick(pt point, placed bool, downs int, mouse []string) string {
	var at point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&at)))
	desktop := func(h uintptr) string {
		if h == 0 {
			return "none"
		}
		name := make([]uint16, 64)
		var n uint32
		const uoiName = 2
		if r, _, _ := user32.NewProc("GetUserObjectInformationW").Call(h, uoiName, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)*2), uintptr(unsafe.Pointer(&n))); r == 0 {
			return fmt.Sprintf("%#x", h)
		}
		return fmt.Sprintf("%q", syscall.UTF16ToString(name))
	}
	// The desktop of the user's input is opened for switching to it, which
	// fails where another desktop (the lock screen's) has it.
	const desktopSwitch = 0x0100
	input, _, errno := user32.NewProc("OpenInputDesktop").Call(0, 0, desktopSwitch)
	inputDesktop := fmt.Sprintf("the input desktop %s", desktop(input))
	if input == 0 {
		inputDesktop = fmt.Sprintf("the input desktop cannot be opened (%v)", errno)
	} else {
		defer user32.NewProc("CloseDesktop").Call(input)
	}
	tid, _, _ := procGetCurrentThreadId.Call()
	own, _, _ := user32.NewProc("GetThreadDesktop").Call(tid)
	fg, _, _ := procGetForegroundWindow.Call()
	var pid uint32
	fgThread, _, _ := user32.NewProc("GetWindowThreadProcessId").Call(fg, uintptr(unsafe.Pointer(&pid)))
	held := "no thread info"
	info := guiThreadInfo{size: uint32(unsafe.Sizeof(guiThreadInfo{}))}
	if r, _, _ := user32.NewProc("GetGUIThreadInfo").Call(tid, uintptr(unsafe.Pointer(&info))); r != 0 {
		held = fmt.Sprintf("this thread's flags %#x, active %#x, focus %#x, capture %#x, move or size %#x, menu owner %#x",
			info.flags, info.active, info.focus, info.capture, info.moveSize, info.menuOwner)
	}
	return fmt.Sprintf("; the button went down %d times in the loop, which handled the mouse messages %v; the cursor was set to (%d, %d): %v, and is at (%d, %d); %s, this thread's is %s; the thread in front is %d (this one %d); %s",
		downs, mouse, pt.X, pt.Y, placed, at.X, at.Y, inputDesktop, desktop(own), fgThread, tid, held)
}

// guiThreadInfo is GUITHREADINFO.
type guiThreadInfo struct {
	size, flags                                        uint32
	active, focus, capture, menuOwner, moveSize, caret uintptr
	caretLeft, caretTop, caretRight, caretBottom       int32
}

// TestInputMove moves the system pointer to (x, y) DIPs in hwnd's content,
// once the window shows (awaitShown).
func TestInputMove(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil {
		return false
	}
	awaitShown(w)
	pt := screenPointForInput(w, x, y)
	setCursor := user32.NewProc("SetCursorPos")
	setCursor.Call(uintptr(pt.X-10), uintptr(pt.Y))
	const mouseMove = 0x0001
	user32.NewProc("mouse_event").Call(mouseMove, 10, 0, 0, 0)
	setCursor.Call(uintptr(pt.X), uintptr(pt.Y))
	pumpInputMessages(0)
	return true
}

// TestInputWheel turns the mouse wheel a notch down at (x, y) DIPs in
// hwnd's content using system input, once the window shows (awaitShown).
func TestInputWheel(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil {
		return false
	}
	awaitShown(w)
	pt := screenPointForInput(w, x, y)
	user32.NewProc("SetCursorPos").Call(uintptr(pt.X), uintptr(pt.Y))
	const mouseWheel = 0x0800
	delta := int32(-120)
	user32.NewProc("mouse_event").Call(mouseWheel, 0, 0, uintptr(uint32(delta)), 0)
	pumpInputMessages(0)
	return true
}

// TestWebViewChildEnabled reports whether WebView2's Chrome_WidgetWin_0 child
// window under hwnd is enabled.
func TestWebViewChildEnabled(hwnd uintptr) (enabled, ok bool) {
	w := theBackend.windows[hwnd]
	if w == nil {
		return false, false
	}
	child := w.webViewChild()
	if child == 0 {
		return false, false
	}
	r, _, _ := user32.NewProc("IsWindowEnabled").Call(child)
	return r != 0, true
}

// rootAt returns the top-level window at a point of the screen, in
// physical pixels, or 0.
func rootAt(pt point) uintptr {
	h, _, _ := user32.NewProc("WindowFromPoint").Call(uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32)
	if h == 0 {
		return 0
	}
	const gaRoot = 2
	if root, _, _ := user32.NewProc("GetAncestor").Call(h, gaRoot); root != 0 {
		h = root
	}
	return h
}

func windowProcess(h uintptr) (pid uint32) {
	user32.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}

// describeWindow describes a top-level window: its class, title and
// process.
func describeWindow(h uintptr) string {
	if h == 0 {
		return "no window"
	}
	class := make([]uint16, 256)
	user32.NewProc("GetClassNameW").Call(h, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	title := make([]uint16, 256)
	procGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	return fmt.Sprintf("%#x, class %q, title %q, process %d (this one %d)%s", h, syscall.UTF16ToString(class), syscall.UTF16ToString(title), windowProcess(h), syscall.Getpid(), windowState(h))
}

// windowState says what may keep a window from showing where it is: whether
// it is visible, cloaked (DWMWA_CLOAKED: 1 by its app, 2 by the shell, 4 by
// the system), topmost, and its rectangle on the screen.
func windowState(h uintptr) string {
	var r rect
	procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	visible, _, _ := procIsWindowVisible.Call(h)
	var cloaked uint32
	if has(procDwmGetWindowAttribute) {
		procDwmGetWindowAttribute.Call(h, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), 4)
	}
	const gwlExStyle, wsExTopmost = -20, 0x8
	ex, _, _ := procGetWindowLongPtrW.Call(h, ^uintptr(-gwlExStyle-1))
	return fmt.Sprintf(" [visible %v, cloaked %d, topmost %v, rect (%d, %d)-(%d, %d)]", visible != 0, cloaked, ex&wsExTopmost != 0, r.Left, r.Top, r.Right, r.Bottom)
}

// TestSideButton clicks a mouse's back or forward button (XBUTTON1 and
// XBUTTON2) in a window showing native UI, with the messages a mouse
// sends.
func TestSideButton(hwnd uintptr, back bool) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil {
		return false
	}
	button, held := uintptr(2), uintptr(0x40) // XBUTTON2, MK_XBUTTON2
	if back {
		button, held = 1, 0x20 // XBUTTON1, MK_XBUTTON1
	}
	scale := float64(w.surf().dpi()) / 96
	lp := uintptr(uint16(int16(20*scale)))<<16 | uintptr(uint16(int16(20*scale)))
	procSendMessageW.Call(w.surf().hwnd, wmXButtonDown, button<<16|held, lp)
	procSendMessageW.Call(w.surf().hwnd, wmXButtonUp, button<<16, lp)
	return true
}

// TestDragSurface presses the primary button at the first of points, in
// DIPs, in a window showing native UI, moves the pointer through the
// others, and releases it at the last, with the messages a mouse sends.
func TestDragSurface(hwnd uintptr, points [][2]float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil || len(points) < 2 {
		return false
	}
	scale := float64(w.surf().dpi()) / 96
	lp := func(p [2]float64) uintptr {
		return uintptr(uint16(int16(p[1]*scale)))<<16 | uintptr(uint16(int16(p[0]*scale)))
	}
	const mkLButton = 1
	procSendMessageW.Call(w.surf().hwnd, wmMouseMove, 0, lp(points[0]))
	procSendMessageW.Call(w.surf().hwnd, wmLButtonDown, mkLButton, lp(points[0]))
	for _, p := range points[1:] {
		procSendMessageW.Call(w.surf().hwnd, wmMouseMove, mkLButton, lp(p))
	}
	procSendMessageW.Call(w.surf().hwnd, wmLButtonUp, 0, lp(points[len(points)-1]))
	return true
}

// TestRightClickSurface clicks (x, y), in DIPs, in a window showing native
// UI with the secondary button, as TestClickSurface does with the primary.
func TestRightClickSurface(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil {
		return false
	}
	scale := float64(w.surf().dpi()) / 96
	lp := uintptr(uint16(int16(y*scale)))<<16 | uintptr(uint16(int16(x*scale)))
	const mkRButton = 2
	procSendMessageW.Call(w.surf().hwnd, wmMouseMove, 0, lp)
	procSendMessageW.Call(w.surf().hwnd, wmRButtonDown, mkRButton, lp)
	procSendMessageW.Call(w.surf().hwnd, wmRButtonUp, 0, lp)
	return true
}

// TestPopups returns the labels of the items of the popup menus the main
// thread shows, "-" for separators.
func TestPopups() [][]string {
	var menus [][]string
	for _, h := range threadPopups() {
		menus = append(menus, popupLabels(h))
	}
	return menus
}

// TestChoosePopupItem chooses the item labeled label of a popup menu the
// main thread shows, with the keys a keyboard presses in it, and reports
// whether there is one.
func TestChoosePopupItem(label string) bool {
	const vkReturn, vkUp, vkDown = 0x0D, 0x26, 0x28
	for _, h := range threadPopups() {
		labels := popupLabels(h)
		target := -1
		for i, l := range labels {
			if l == label {
				target = i
			}
		}
		if target < 0 {
			continue
		}
		// The arrows move to the next item past separators, from the one
		// highlighted; Down to the first when none is.
		hmenu, _, _ := procSendMessageW.Call(h, mnGetHMenu, 0, 0)
		from := -1
		for i := range labels {
			if state, _, _ := procGetMenuState.Call(hmenu, uintptr(i), mfByPosition); state&mfHilite != 0 {
				from = i
			}
		}
		for i := from + 1; i <= target; i++ {
			if labels[i] != "-" {
				postMessage(h, wmKeyDown, vkDown, 0)
			}
		}
		for i := target; i < from; i++ {
			if labels[i] != "-" {
				postMessage(h, wmKeyDown, vkUp, 0)
			}
		}
		postMessage(h, wmKeyDown, vkReturn, 0)
		return true
	}
	return false
}

// TestPopupItemEnabled reports whether the item labeled label of a popup
// menu the main thread shows is enabled, and whether there is one.
func TestPopupItemEnabled(label string) (enabled, ok bool) {
	for _, h := range threadPopups() {
		hmenu, _, _ := procSendMessageW.Call(h, mnGetHMenu, 0, 0)
		if i := slices.Index(popupLabels(h), label); i >= 0 {
			state, _, _ := procGetMenuState.Call(hmenu, uintptr(i), mfByPosition)
			return state&mfGrayed == 0, uint32(state) != 0xFFFFFFFF
		}
	}
	return false, false
}

const (
	mnGetHMenu = 0x01E1
	mfHilite   = 0x0080
)

// threadPopups returns the windows of the popup menus the main thread
// shows: menus of other threads and processes are not the app's.
func threadPopups() []uintptr {
	findWindowEx := user32.NewProc("FindWindowExW")
	threadOf := user32.NewProc("GetWindowThreadProcessId")
	class := u16("#32768")
	thread := uintptr(currentThreadID())
	var popups []uintptr
	for after := uintptr(0); ; {
		h, _, _ := findWindowEx.Call(0, after, uintptr(unsafe.Pointer(class)), 0)
		if h == 0 {
			return popups
		}
		after = h
		if t, _, _ := threadOf.Call(h, 0); t != thread {
			continue
		}
		if visible, _, _ := procIsWindowVisible.Call(h); visible != 0 {
			popups = append(popups, h)
		}
	}
}

// popupLabels returns the labels of the items of the popup menu of a
// menu window, without the accelerators they show.
func popupLabels(h uintptr) []string {
	hmenu, _, _ := procSendMessageW.Call(h, mnGetHMenu, 0, 0)
	if hmenu == 0 {
		return nil
	}
	n, _, _ := procGetMenuItemCount.Call(hmenu)
	labels := []string{}
	for i := range int(int32(n)) {
		if state, _, _ := procGetMenuState.Call(hmenu, uintptr(i), mfByPosition); state&mfSeparator != 0 {
			labels = append(labels, "-")
			continue
		}
		buf := make([]uint16, 256)
		procGetMenuStringW.Call(hmenu, uintptr(i), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), mfByPosition)
		label, _, _ := strings.Cut(syscall.UTF16ToString(buf), "\t")
		labels = append(labels, label)
	}
	return labels
}

// PopupItemWidth is how wide an item MyGo draws of a popup menu shows,
// and how wide it needs to be for all it draws, in pixels.
type PopupItemWidth struct {
	Label        string
	Shown, Needs int32
}

// TestPopupItemWidths returns the widths of the items MyGo draws of the
// popup menus the main thread shows for a window, but separators: none
// where Windows draws them (Windows 10). known is whether MyGo knows,
// from items drawn, how much Windows widens them at the window's DPI.
func TestPopupItemWidths(hwnd uintptr) (items []PopupItemWidth, known bool) {
	getItemInfo := user32.NewProc("GetMenuItemInfoW")
	getItemRect := user32.NewProc("GetMenuItemRect")
	dpi := dpiOf(hwnd)
	for _, h := range threadPopups() {
		hmenu, _, _ := procSendMessageW.Call(h, mnGetHMenu, 0, 0)
		n, _, _ := procGetMenuItemCount.Call(hmenu)
		for i := range int(int32(n)) {
			mi := menuItemInfo{Mask: miimData}
			mi.Size = uint32(unsafe.Sizeof(mi))
			getItemInfo.Call(hmenu, uintptr(i), 1, uintptr(unsafe.Pointer(&mi)))
			l := theBackend.menus.looks[mi.ItemData]
			if l == nil || l.separator {
				continue
			}
			var r rect
			if ok, _, _ := getItemRect.Call(0, hmenu, uintptr(i), uintptr(unsafe.Pointer(&r))); ok == 0 {
				continue
			}
			items = append(items, PopupItemWidth{l.label, r.Right - r.Left, theBackend.itemWidth(l, dpi)})
		}
	}
	_, known = theBackend.menuExtra[dpi]
	return items, known
}

var (
	procPrintWindow            = user32.NewProc("PrintWindow")
	procGetPixel               = gdi32.NewProc("GetPixel")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
)

// TestMenuBarColors draws a window as it shows and returns the colors, as
// COLORREFs, of its menu bar past the last item and of the line below it.
func TestMenuBarColors(hwnd uintptr) (bar, line uint32, ok bool) {
	w := theBackend.windows[hwnd]
	if w == nil {
		return 0, 0, false
	}
	r, ok := w.menuBarRect()
	if !ok {
		return 0, 0, false
	}
	var wr rect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr)))
	screen, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screen)
	dc, _, _ := procCreateCompatibleDC.Call(screen)
	defer procDeleteDC.Call(dc)
	bmp, _, _ := procCreateCompatibleBitmap.Call(screen, uintptr(wr.Right-wr.Left), uintptr(wr.Bottom-wr.Top))
	defer procDeleteObject.Call(bmp)
	old, _, _ := procSelectObject.Call(dc, bmp)
	defer procSelectObject.Call(dc, old)
	const pwRenderFullContent = 2
	procPrintWindow.Call(hwnd, dc, pwRenderFullContent)
	x := uintptr(r.Right - 4)
	b, _, _ := procGetPixel.Call(dc, x, uintptr((r.Top+r.Bottom)/2))
	l, _, _ := procGetPixel.Call(dc, x, uintptr(r.Bottom))
	return uint32(b), uint32(l), true
}

// TestRecentDocuments returns the paths in the Recent category of the app's
// jump list, newest first.
func TestRecentDocuments() []string {
	var (
		clsid = guid("86bec222-30f2-47e0-9f25-60d11cd75c28") // ApplicationDocumentLists
		iid   = guid("3c594f9f-9f30-47a1-979a-c9e83d3d0a06") // IApplicationDocumentLists
	)
	const adlGetList, adltRecent = 4, 0
	lists, err := coCreate(clsid, iid)
	if err != nil {
		return nil
	}
	defer release(lists)
	var arr uintptr
	if failed(comCall(lists, adlGetList, adltRecent, 0, uintptr(unsafe.Pointer(&iidIObjectArray)), uintptr(unsafe.Pointer(&arr)))) {
		return nil
	}
	defer release(arr)
	var n uint32
	comCall(arr, oaGetCount, uintptr(unsafe.Pointer(&n)))
	var paths []string
	for i := range n {
		var item uintptr
		if failed(comCall(arr, oaGetAt, uintptr(i), uintptr(unsafe.Pointer(&iidIShellItem)), uintptr(unsafe.Pointer(&item)))) {
			continue
		}
		paths = append(paths, itemPath(item))
		release(item)
	}
	return paths
}

// TestWindowTitle returns the text of a window's title bar.
func TestWindowTitle(hwnd uintptr) string { return (&window{hwnd: hwnd}).Title() }

// TestTrayMenuImages builds the menu of a tray as PopUpMenu does and
// returns its items by text, true for those showing an icon: a bitmap, or
// the icon an item MyGo draws has.
func TestTrayMenuImages() map[string]bool {
	items := map[string]bool{}
	for _, t := range theBackend.trays {
		if t.menu == nil {
			continue
		}
		id := t.b.menus.newOwner()
		menu := t.b.buildMenu(t.menu, false, id, nil, dpiOf(0))
		n, _, _ := procGetMenuItemCount.Call(menu)
		for j := range int(int32(n)) {
			buf := make([]uint16, 256)
			procGetMenuStringW.Call(menu, uintptr(j), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), mfByPosition)
			text, _, _ := strings.Cut(syscall.UTF16ToString(buf), "\t")
			items[text], _ = menuItemHasIcon(menu, j)
		}
		procDestroyMenu.Call(menu)
		t.b.menus.drop(id)
	}
	return items
}

// TestMaximizeButton reports what Windows' hit test answers in the middle
// of the maximize button the content draws (SetMaximizeButton), and, when
// press, presses and releases it there as the mouse does: with the
// non-client messages that a window answering HTMAXBUTTON gets. It reports
// 0 when no window is over the button.
func TestMaximizeButton(hwnd uintptr, press bool) uintptr {
	w := theBackend.windows[hwnd]
	if w == nil || w.caption == nil || w.caption.snap == 0 || w.sf == nil {
		return 0
	}
	if v, _, _ := procIsWindowVisible.Call(w.caption.snap); v == 0 {
		return 0
	}
	var r rect
	procGetWindowRect.Call(w.caption.snap, uintptr(unsafe.Pointer(&r)))
	lp := uintptr(uint16(int16((r.Top+r.Bottom)/2)))<<16 | uintptr(uint16(int16((r.Left+r.Right)/2)))
	hit, _, _ := procSendMessageW.Call(w.caption.snap, wmNCHitTest, 0, lp)
	if press {
		procSendMessageW.Call(w.caption.snap, wmNCMouseMove, hit, lp)
		procSendMessageW.Call(w.caption.snap, wmNCLButtonDown, hit, lp)
		procSendMessageW.Call(w.caption.snap, wmNCLButtonUp, hit, lp)
	}
	return hit
}

// TestSurfaceKey presses and releases a key in a window showing native UI,
// with the modifiers held, as the thread's keyboard state tells them while
// it handles the messages: the window needs not be in front.
func TestSurfaceKey(hwnd uintptr, vk byte, mods ...byte) bool {
	return TestSurfaceTyping(hwnd, vk, 0, mods...)
}

// TestSurfaceTyping is TestSurfaceKey with the WM_CHAR of the character
// char between the key's press and release, as TranslateMessage posts it
// for a key that types: Ctrl+Space types a space. A char of 0 sends none.
func TestSurfaceTyping(hwnd uintptr, vk byte, char rune, mods ...byte) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil {
		return false
	}
	getState, setState := user32.NewProc("GetKeyboardState"), user32.NewProc("SetKeyboardState")
	var saved, state [256]byte
	getState.Call(uintptr(unsafe.Pointer(&saved)))
	state = saved
	for _, m := range mods {
		state[m] = 0x80
	}
	setState.Call(uintptr(unsafe.Pointer(&state)))
	defer setState.Call(uintptr(unsafe.Pointer(&saved)))
	down, chr, up := typingMessages(&state)
	lp := uintptr(1)
	if down == wmSysKeyDown {
		lp |= 1 << 29 // Alt is held, without which Alt+F4 closes nothing
	}
	procSendMessageW.Call(w.surf().hwnd, uintptr(down), uintptr(vk), lp)
	if char != 0 {
		for _, u := range utf16.Encode([]rune{char}) {
			procSendMessageW.Call(w.surf().hwnd, uintptr(chr), uintptr(u), lp)
		}
	}
	procSendMessageW.Call(w.surf().hwnd, uintptr(up), uintptr(vk), lp|3<<30)
	return true
}

// typingMessages returns the messages of a key pressed with the keyboard
// state state: Windows' system keys while Alt is held down. Only the high
// bit says it is: the low one is Alt's toggle, which the Alt presses before
// may leave set with Alt up, and with it the characters went to the menu
// (WM_SYSCHAR) instead of the field.
func typingMessages(state *[256]byte) (down, chr, up uint32) {
	if state[vkMenu]&0x80 != 0 {
		return wmSysKeyDown, wmSysChar, wmSysKeyUp
	}
	return wmKeyDown, wmChar, wmKeyUp
}

// TestGeneralAutofill reports whether WebView2 saves and suggests what is
// typed into a window's page. ok is false without a web view or a runtime
// with ICoreWebView2Settings4.
func TestGeneralAutofill(hwnd uintptr) (on, ok bool) {
	w := theBackend.windows[hwnd]
	if w == nil || w.settings == 0 {
		return false, false
	}
	s4 := queryInterface(w.settings, &iidICoreWebView2Settings4)
	if s4 == 0 {
		return false, false
	}
	defer release(s4)
	var v int32
	comCall(s4, set4GetIsGeneralAutofillEnabled, uintptr(unsafe.Pointer(&v)))
	return v != 0, true
}

// TestBrowserAcceleratorKeys reports whether WebView2's own keys (F5 and
// Ctrl+R reloading, Ctrl+P printing, ...) work in a window's page; ok is
// false without a web view or a runtime with ICoreWebView2Settings3.
func TestBrowserAcceleratorKeys(hwnd uintptr) (on, ok bool) {
	w := theBackend.windows[hwnd]
	if w == nil || w.settings == 0 {
		return false, false
	}
	s3 := queryInterface(w.settings, &iidICoreWebView2Settings3)
	if s3 == 0 {
		return false, false
	}
	defer release(s3)
	var v int32
	comCall(s3, set3GetAreBrowserAcceleratorKeysEnabled, uintptr(unsafe.Pointer(&v)))
	return v != 0, true
}

// TestHoldClipboardData takes a reference to the data object the app put on
// the clipboard, as an app that reads the clipboard may keep one, and returns
// the function that releases it.
func TestHoldClipboardData() func() {
	s := winClipboard
	if s == nil {
		return func() {}
	}
	object := s.object
	addRef(object)
	return func() { release(object) }
}

// TestPageGestures reports whether a swipe navigates and a pinch zooms
// the page of a window, or with webView 0 or more, of its web view of that
// index, as its WebView2 settings say. ok is false without that page's web
// view or a runtime with ICoreWebView2Settings6.
func TestPageGestures(hwnd uintptr, webView int) (swipe, pinch, ok bool) {
	w := theBackend.windows[hwnd]
	if w != nil && webView >= 0 {
		if webView >= len(w.webViews) {
			return false, false, false
		}
		w = w.webViews[webView]
	}
	if w == nil || w.settings == 0 {
		return false, false, false
	}
	s6 := queryInterface(w.settings, &iidICoreWebView2Settings6)
	if s6 == 0 {
		return false, false, false
	}
	defer release(s6)
	var sw, pz int32
	comCall(s6, set6GetIsSwipeNavigationEnabled, uintptr(unsafe.Pointer(&sw)))
	comCall(s6, set5GetIsPinchZoomEnabled, uintptr(unsafe.Pointer(&pz)))
	return sw != 0, pz != 0, true
}

// TestZoomControl reports whether the user may zoom the page of a window,
// or with webView 0 or more, of its web view of that index, with
// Ctrl+wheel, as its WebView2 settings say. ok is false without that
// page's web view.
func TestZoomControl(hwnd uintptr, webView int) (on, ok bool) {
	w := theBackend.windows[hwnd]
	if w != nil && webView >= 0 {
		if webView >= len(w.webViews) {
			return false, false
		}
		w = w.webViews[webView]
	}
	if w == nil || w.settings == 0 {
		return false, false
	}
	var v int32
	comCall(w.settings, setGetIsZoomControlEnabled, uintptr(unsafe.Pointer(&v)))
	return v != 0, true
}

// TestUserZoom zooms the page of a window as the user's Ctrl+wheel does:
// it puts the controller's zoom behind SetZoom's back, reads it back, and
// then runs what the controller's ZoomFactorChanged runs, which WebView2
// raises for the user's zoom but not for put_ZoomFactor. hr is
// put_ZoomFactor's result. ok is false without a web view.
func TestUserZoom(hwnd uintptr, f float64) (got float64, hr uintptr, ok bool) {
	w := theBackend.windows[hwnd]
	if w == nil || w.controller == 0 {
		return 0, 0, false
	}
	hr = comCallFloat(w.controller, ctlPutZoomFactor, f)
	comCall(w.controller, ctlGetZoomFactor, uintptr(unsafe.Pointer(&got)))
	w.zoomFactorChanged()
	return got, hr, true
}

// TestWheelSurface turns a mouse's wheel a notch down at (x, y), in DIPs,
// in a window showing native UI, with the message Windows sends for it,
// over whatever shows there: the content, or a web view's page.
func TestWheelSurface(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil {
		return false
	}
	dpi := float64(w.surf().dpi()) / 96
	pt := point{int32(x * dpi), int32(y * dpi)}
	procClientToScreen.Call(w.surf().hwnd, uintptr(unsafe.Pointer(&pt)))
	down := int16(-120) // WHEEL_DELTA, toward the user
	wp := uintptr(uint16(down)) << 16
	lp := uintptr(uint16(int16(pt.Y)))<<16 | uintptr(uint16(int16(pt.X)))
	procSendMessageW.Call(w.surf().hwnd, wmMouseWheel, wp, lp)
	return true
}

// TestPinchSurface pinches a touchpad at (x, y), in DIPs, in a window
// showing native UI, by scale, with the message Windows sends for it: the
// wheel with Ctrl held, by less than a notch at a time. It reports the
// scale the message makes, which rounds scale to a 360th of a doubling.
func TestPinchSurface(hwnd uintptr, x, y, scale float64) (float64, bool) {
	w := theBackend.windows[hwnd]
	if w == nil || w.sf == nil {
		return 0, false
	}
	delta := int(math.Round(360 * math.Log2(scale)))
	if delta%120 == 0 {
		delta++ // a notch is a mouse wheel's
	}
	dpi := float64(w.surf().dpi()) / 96
	pt := point{int32(x * dpi), int32(y * dpi)}
	procClientToScreen.Call(w.surf().hwnd, uintptr(unsafe.Pointer(&pt)))
	const mkControl = 0x0008
	wp := uintptr(uint16(int16(delta)))<<16 | mkControl
	lp := uintptr(uint16(int16(pt.Y)))<<16 | uintptr(uint16(int16(pt.X)))
	procSendMessageW.Call(w.surf().hwnd, wmMouseWheel, wp, lp)
	return math.Exp(float64(delta) / 120 * math.Ln2 / 3), true
}

// TestInMenuMode reports whether the foreground thread is in menu mode (a menu
// bar item highlighted, the window menu's loop, or a menu open), as after an
// Alt key the window did not take. The flags are GUITHREADINFO's.
func TestInMenuMode() bool {
	info := guiThreadInfo{size: uint32(unsafe.Sizeof(guiThreadInfo{}))}
	r, _, _ := user32.NewProc("GetGUIThreadInfo").Call(0, uintptr(unsafe.Pointer(&info)))
	const (
		guiInMenuMode     = 0x4
		guiSystemMenuMode = 0x8
		guiPopupMenuMode  = 0x10
	)
	return r != 0 && info.flags&(guiInMenuMode|guiSystemMenuMode|guiPopupMenuMode) != 0
}

// TestCloak cloaks a window, or shows it again, as Windows does a window of
// another virtual desktop: it stays visible to IsWindowVisible and shows
// nowhere.
func TestCloak(hwnd uintptr, on bool) error {
	v := uint32(0)
	if on {
		v = 1
	}
	if hr, _, _ := procDwmSetWindowAttribute.Call(hwnd, dwmwaCloak, uintptr(unsafe.Pointer(&v)), 4); hr != 0 {
		return fmt.Errorf("mygo: DwmSetWindowAttribute(DWMWA_CLOAK) failed: %#x", uint32(hr))
	}
	return nil
}

// TestMaximizedRects returns, in pixels, a window's rectangle, the part of
// it DWM shows (without its invisible borders), its client area on the
// screen, and the monitor and work area it is on, and whether it is
// zoomed.
func TestMaximizedRects(hwnd uintptr) (window, shown, client, monitor, work [4]int32, zoomed bool) {
	var r, s, c rect
	procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&s)), unsafe.Sizeof(s))
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&c)))
	var origin point
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&origin)))
	mon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	mi := monitorInfo(mon)
	z, _, _ := procIsZoomed.Call(hwnd)
	four := func(r rect) [4]int32 { return [4]int32{r.Left, r.Top, r.Right, r.Bottom} }
	return four(r), four(s), [4]int32{origin.X, origin.Y, origin.X + c.Right, origin.Y + c.Bottom}, four(mi.Monitor), four(mi.Work), z != 0
}

// TestSideEdges reports whether windows without a caption resize from side
// edges over their content, as on Windows 10 (sideBorders), rather than
// from borders outside it.
func TestSideEdges() bool { return !windows11() }

// TestFrameInset reports the Windows 10 border thickness absorbed into the
// client area of a captionless window (frameCalcSize), in pixels.
func TestFrameInset(hwnd uintptr) int32 {
	if w := theBackend.windows[hwnd]; w != nil {
		return w.frameInset
	}
	return 0
}

// TestHitTest reports what Windows' hit test answers at a point of a
// window, in pixels from the top-left of its client area (negative from
// the right or the bottom): the answer of the topmost visible window
// there, the top edge above the webview or the surface, or the window
// itself.
func TestHitTest(hwnd uintptr, x, y int32) uintptr {
	w := theBackend.windows[hwnd]
	if w == nil {
		return 0
	}
	var c rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&c)))
	if x < 0 {
		x += c.Right
	}
	if y < 0 {
		y += c.Bottom
	}
	const cwpSkipInvisible = 1
	child, _, _ := user32.NewProc("ChildWindowFromPointEx").Call(hwnd, uintptr(uint32(x))|uintptr(uint32(y))<<32, cwpSkipInvisible)
	if child == 0 {
		child = hwnd
	}
	pt := point{x, y}
	procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
	lp := uintptr(uint16(int16(pt.Y)))<<16 | uintptr(uint16(int16(pt.X)))
	hit, _, _ := procSendMessageW.Call(child, wmNCHitTest, 0, lp)
	return hit
}

// TestMenuItemIcon reports the size, in DIPs, of the icon an item of a
// window's menu bar shows, 0 by 0 for none, and whether it is checked.
func TestMenuItemIcon(hwnd uintptr, path ...string) (width, height int, checked bool, err error) {
	w := theBackend.windows[hwnd]
	if w == nil || w.menu == nil {
		return 0, 0, false, fmt.Errorf("mygo: the window has no menu bar")
	}
	items := w.menu.Items
	var uid int
	for i, label := range path {
		found := false
		for _, it := range items {
			if it.Label != label {
				continue
			}
			found = true
			if i == len(path)-1 {
				uid = it.ID
			} else if it.Submenu != nil {
				items = it.Submenu.Items
			}
			break
		}
		if !found {
			return 0, 0, false, fmt.Errorf("mygo: no menu item %q", label)
		}
	}
	for cmd, e := range theBackend.menus.entries {
		if e.uid != uid || e.owner != w.owner {
			continue
		}
		mi := menuItemInfo{Mask: miimBitmap | miimState}
		mi.Size = uint32(unsafe.Sizeof(mi))
		user32.NewProc("GetMenuItemInfoW").Call(e.menu, uintptr(cmd), 0, uintptr(unsafe.Pointer(&mi)))
		checked = mi.State&mfsChecked != 0
		dpi := dpiOf(hwnd)
		switch {
		case e.look != nil && e.look.icon != nil && e.look.icons && drawMenuIcon != nil:
			if img := iconAt(e.look.icon, toPx(16, dpi), 0); img != nil {
				width, height = toDIP(int32(img.W), dpi), toDIP(int32(img.H), dpi)
			}
		case e.look == nil && mi.BmpItem != 0:
			var ds dibSection
			procGetObjectW.Call(mi.BmpItem, unsafe.Sizeof(ds), uintptr(unsafe.Pointer(&ds)))
			width, height = toDIP(ds.bmWidth, dpi), toDIP(ds.bmHeight, dpi)
		}
		return width, height, checked, nil
	}
	return 0, 0, false, fmt.Errorf("mygo: menu item %q is not a command", path[len(path)-1])
}

// TestGDIObjects returns how many GDI objects the process holds, which a
// menu's bitmaps count in.
func TestGDIObjects() int {
	const grGDIObjects = 0
	process, _ := syscall.GetCurrentProcess()
	n, _, _ := user32.NewProc("GetGuiResources").Call(uintptr(process), grGDIObjects)
	return int(n)
}

// TestClickPage left-clicks (x, y), in CSS pixels, in the page of a
// window's web view, with the mouse events of the DevTools protocol, as a
// mouse does. It reports false for a window without a web view.
func TestClickPage(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.webview == 0 {
		return false
	}
	w.devtools("Input.dispatchMouseEvent", fmt.Sprintf(`{"type":"mousePressed","x":%g,"y":%g,"button":"left","buttons":1,"clickCount":1}`, x, y), func(string, error) {
		if w.closed || w.webview == 0 {
			return
		}
		w.devtools("Input.dispatchMouseEvent", fmt.Sprintf(`{"type":"mouseReleased","x":%g,"y":%g,"button":"left","buttons":0,"clickCount":1}`, x, y), nil)
	})
	return true
}

// TestRightClickPage right-clicks (x, y), in CSS pixels, in the page of a
// window's web view, with the mouse events of the DevTools protocol, as a
// mouse does. The page's context menu opens later. It reports false for a
// window without a web view.
func TestRightClickPage(hwnd uintptr, x, y float64) bool {
	w := theBackend.windows[hwnd]
	if w == nil || w.webview == 0 {
		return false
	}
	for _, typ := range []string{"mousePressed", "mouseReleased"} {
		w.devtools("Input.dispatchMouseEvent", fmt.Sprintf(`{"type":%q,"x":%g,"y":%g,"button":"right","buttons":2,"clickCount":1}`, typ, x, y), nil)
	}
	return true
}

// TestPageMenu returns the labels of the items of the popup menu the main
// thread shows, without their mnemonics' ampersands, "-" for separators,
// and false when it shows none: a page's context menu MyGo draws. The
// menu WebView2 draws itself is not MyGo's to read.
func TestPageMenu() ([]string, bool) {
	popups := threadPopups()
	if len(popups) == 0 {
		return nil, false
	}
	labels := popupLabels(popups[0])
	for i, l := range labels {
		labels[i] = withoutAmpersands(l)
	}
	return labels, true
}

// TestChoosePageMenuItem chooses the item labeled label, without its
// mnemonic's ampersand, of that menu, and reports whether it has one.
func TestChoosePageMenuItem(label string) bool {
	popups := threadPopups()
	if len(popups) == 0 {
		return false
	}
	for _, l := range popupLabels(popups[0]) {
		if withoutAmpersands(l) == label {
			return TestChoosePopupItem(l)
		}
	}
	return false
}

// TestBackgroundThrottlingOff reports whether the page of a window, or of
// its first web view, keeps running while it can't be seen: WebView2's
// browser runs with unthrottledArguments, the one setting, which all
// pages share.
func TestBackgroundThrottlingOff(hwnd uintptr, webView bool) (off bool, settings int) {
	w := theBackend.windows[hwnd]
	if w != nil && webView {
		if len(w.webViews) == 0 {
			return false, 0
		}
		w = w.webViews[0]
	}
	if w == nil || w.controller == 0 {
		return false, 0
	}
	return theBackend.envUnthrottled, 1
}

// TestThumbBarLive reports whether the shell has the window's thumbnail
// toolbar, which it has once the taskbar button exists. Call on the main thread.
func TestThumbBarLive(hwnd uintptr) bool {
	w := theBackend.windows[hwnd]
	return w != nil && w.thumb.live
}

// TestBadgeShown reports whether the shell has the app's badge as the
// overlay of the window's taskbar button. Call on the main thread.
func TestBadgeShown(hwnd uintptr) bool {
	w := theBackend.windows[hwnd]
	return w != nil && w.badgeShown
}

// TestThumbButtonClicked posts the WM_COMMAND the shell sends when the
// user clicks a thumbnail toolbar button, with the button's id.
func TestThumbButtonClicked(hwnd uintptr, id int) {
	procPostMessageW.Call(hwnd, wmCommand, uintptr(uint16(id))|uintptr(thbnClicked)<<16, 0)
}

// TestKeyboard says where keys typed now go, as seen from hwnd: the
// foreground window, and the window with the keyboard on its thread
// (GetGUIThreadInfo), for a test to tell where a key it pressed went.
func TestKeyboard(hwnd uintptr) string {
	var info struct {
		size, flags                                        uint32
		active, focus, capture, menuOwner, moveSize, caret uintptr
		caretRect                                          rect
	}
	info.size = uint32(unsafe.Sizeof(info))
	fg, _, _ := procGetForegroundWindow.Call()
	if r, _, err := user32.NewProc("GetGUIThreadInfo").Call(0, uintptr(unsafe.Pointer(&info))); r == 0 {
		return fmt.Sprintf("foreground %s, keyboard unknown (%v)", describeFrom(hwnd, fg), err)
	}
	return fmt.Sprintf("foreground %s, active %s, keyboard %s", describeFrom(hwnd, fg), describeFrom(hwnd, info.active), describeFrom(hwnd, info.focus))
}

// describeFrom names other as seen from hwnd: hwnd itself, its surface,
// another window of the app or another process's, with its class. (The
// fork's describeWindow, of one window, is another.)
func describeFrom(hwnd, other uintptr) string {
	if other == 0 {
		return "none"
	}
	var buf [64]uint16
	n, _, _ := procGetClassNameW.Call(other, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	class := syscall.UTF16ToString(buf[:n])
	switch w := theBackend.windows[hwnd]; {
	case other == hwnd:
		return "the window"
	case w != nil && w.surf() != nil && other == w.surf().hwnd:
		return "the window's surface"
	}
	if w := theBackend.windows[other]; w != nil {
		return fmt.Sprintf("another window of the app (%q, %s)", w.Title(), class)
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(other, uintptr(unsafe.Pointer(&pid)))
	if pid == uint32(syscall.Getpid()) {
		return fmt.Sprintf("a window of the app (%s)", class)
	}
	return fmt.Sprintf("another process's (%d, %s)", pid, class)
}

// TestMenuPainted reports whether the popup menu the main thread shows
// has been painted on the screen: whether any of it is the ink of its
// items, which is all a menu that Windows showed without invalidating it
// lacks. It reads the screen, what DWM composites, rather than asking the
// menu to print itself, which would paint it. ok is false when no menu
// shows.
func TestMenuPainted() (painted, ok bool) {
	popups := threadPopups()
	if len(popups) == 0 {
		return false, false
	}
	var r rect
	if got, _, _ := procGetWindowRect.Call(popups[0], uintptr(unsafe.Pointer(&r))); got == 0 {
		return false, false
	}
	w, h := r.Right-r.Left, r.Bottom-r.Top
	if w <= 0 || h <= 0 {
		return false, false
	}
	screen, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screen)
	dc, _, _ := procCreateCompatibleDC.Call(screen)
	defer procDeleteDC.Call(dc)
	bmp, _, _ := procCreateCompatibleBitmap.Call(screen, uintptr(w), uintptr(h))
	defer procDeleteObject.Call(bmp)
	old, _, _ := procSelectObject.Call(dc, bmp)
	defer procSelectObject.Call(dc, old)
	// CAPTUREBLT: with the layered windows, as a menu's is.
	const captureBlt = 0x40000000
	if got, _, _ := procBitBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), screen, uintptr(r.Left), uintptr(r.Top), srcCopy|captureBlt); got == 0 {
		return false, false
	}
	ink := theBackend.menuPalette().text
	near := func(px uint32) bool {
		for shift := 0; shift < 24; shift += 8 {
			if d := int(px>>shift&0xFF) - int(ink>>shift&0xFF); d < -24 || d > 24 {
				return false
			}
		}
		return true
	}
	for y := range h {
		for x := range w {
			if px, _, _ := procGetPixel.Call(dc, uintptr(x), uintptr(y)); near(uint32(px)) {
				return true, true
			}
		}
	}
	return false, true
}
