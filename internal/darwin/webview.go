//go:build darwin && !ios

package darwin

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/egoist/mygo/internal/platform"
)

// A web view in a window of native UI (platform.Surface.NewWebView) is a
// window of this package without an NSWindow of its own: win is its
// host's, which its sheets and panels use, and its MyGoWebView sits in a
// clip view, a subview of the host's content view under the surface. The
// surface's frames are transparent where the content shows the web view
// (holes), so what the content paints after it shows over the page, and
// its hitTest: lets the pointer through to the page there; the web view
// takes no mouse moves where the content painted over it. Its delegate is
// the web view's alone, never the NSWindow's, so it hears only of its
// page.
//
// A web view the content does not show is out of the window: its clip
// view leaves the host's content view, and comes back under the surface
// as the content places it again. WebKit frees a page's graphics and
// caches only once its view leaves the window (pageWillLeaveWindow); a
// hidden view still in it keeps them (#3381). Safari keeps its background
// tabs out of the window so, and NSTabView the views of its tabs not
// chosen.
//
// Between the clip view and the web view, a pane at the web view's frame
// cuts it to the corners of the content's hole. A transform of the
// content scaling the page scales the pane's bounds: the web view keeps
// its size, which the page lays out at, and shows scaled, as AppKit draws
// and finds the pointer in views of scaled bounds.

// nsViewMinYMargin is NSViewMinYMargin: the margin below a view grows,
// which keeps its distance to the top of an unflipped superview.
const nsViewMinYMargin = 8

func (s *surface) NewWebView(o *platform.WindowOptions, h platform.WindowHandler) (platform.WebView, error) {
	if !webViewBuilt {
		return nil, errBuiltWithoutWebView
	}
	host := s.w
	b := host.b
	v := &window{b: b, h: h, opts: o, win: host.win, host: host, downloads: map[id][2]string{}}
	withPool(func() {
		v.delegate = alloc("MyGoWindowDelegate")
		v.createWebView(NSRect{})
		send(v.web, "setAutoresizingMask:", 0)
		v.clip = msgInitRect(send(class("MyGoClipView"), "alloc"), sel("initWithFrame:"), NSRect{})
		send(v.clip, "setWantsLayer:", 1)
		send(send(v.clip, "layer"), "setMasksToBounds:", 1)
		send(v.clip, "setAutoresizingMask:", nsViewMinYMargin)
		v.pane = msgInitRect(send(class("MyGoClipView"), "alloc"), sel("initWithFrame:"), NSRect{})
		send(v.pane, "setWantsLayer:", 1)
		send(send(v.pane, "layer"), "setMasksToBounds:", 1)
		if o.BackgroundColor != nil && !o.Transparent {
			v.clipBackground(*o.BackgroundColor)
		}
		send(v.pane, "addSubview:", uintptr(v.web))
		send(v.clip, "addSubview:", uintptr(v.pane))
		// A page as tall as its content, which the native UI scrolls:
		// WebKit would paint all of it, which takes hundreds of MB for a
		// long one (#3344). It paints what shows instead, as it has a web
		// view that grows to fit its content do (_setMinimumLayoutWidth:).
		if o.ScrollToContainer && respondsTo(v.web, spiSetClipsToVisibleRect) {
			send(v.web, spiSetClipsToVisibleRect, 1)
			v.clipsToVisible = true
		}
	})
	b.byDelegate[v.delegate] = v
	b.byWebView[v.web] = v
	host.webViews = append(host.webViews, v)
	return v, nil
}

// EmbedView puts a view of a native module under the surface, which places
// it as it places web views.
func (s *surface) EmbedView(view uintptr) (platform.WebView, error) {
	host := s.w
	if host.closed {
		return nil, errors.New("darwin: the window is closed")
	}
	// It has no page to tell of: its handler is its host's, which hears
	// nothing from it.
	v := &window{b: host.b, h: host.h, opts: &platform.WindowOptions{}, win: host.win, host: host, foreign: true, web: id(view)}
	withPool(func() {
		retain(v.web)
		send(v.web, "removeFromSuperview")
		send(v.web, "setAutoresizingMask:", 0)
		v.clip = msgInitRect(send(class("MyGoClipView"), "alloc"), sel("initWithFrame:"), NSRect{})
		send(v.clip, "setWantsLayer:", 1)
		send(send(v.clip, "layer"), "setMasksToBounds:", 1)
		send(v.clip, "setAutoresizingMask:", nsViewMinYMargin)
		v.pane = msgInitRect(send(class("MyGoClipView"), "alloc"), sel("initWithFrame:"), NSRect{})
		send(v.pane, "setWantsLayer:", 1)
		send(send(v.pane, "layer"), "setMasksToBounds:", 1)
		send(v.pane, "addSubview:", uintptr(v.web))
		send(v.clip, "addSubview:", uintptr(v.pane))
	})
	host.webViews = append(host.webViews, v)
	return v, nil
}

// nsWindowBelow is NSWindowBelow, for addSubview:positioned:relativeTo:.
const nsWindowBelow = ^uintptr(0)

// clipBackground fills the pane with c until the page paints, inside the
// page's corners.
func (w *window) clipBackground(c platform.Color) {
	send(send(w.pane, "layer"), "setBackgroundColor:", uintptr(send(nsColor(c), "CGColor")))
}

// webViewAt returns the web view that takes the pointer at x, y in the
// surface: the last placed, as the content painted it over the others,
// whose placement takes it.
func (s *surface) webViewAt(x, y float64) *window {
	for i := len(s.placed) - 1; i >= 0; i-- {
		if p := &s.placed[i]; p.At(x, y) {
			if v, ok := p.WebView.(*window); ok && !v.closed {
				return v
			}
		}
	}
	return nil
}

// covered reports whether the content painted over the web view w where
// the mouse event ev happened, or does not show it there.
func (w *window) covered(ev id) bool {
	s := w.host.surface
	if s == nil {
		return false
	}
	x, y := s.location(ev)
	return s.webViewAt(x, y) != w
}

// top returns the window that shows w: its host for a web view.
func (w *window) top() *window {
	if w.host != nil {
		return w.host
	}
	return w
}

// hasKeyboard reports whether the web view, or a view in it, is the first
// responder of its window.
func (w *window) hasKeyboard() bool {
	r := send(w.win, "firstResponder")
	return r != 0 && sendBool(r, "isKindOfClass:", uintptr(class("NSView"))) &&
		sendBool(r, "isDescendantOf:", uintptr(w.web))
}

// pressed tells the content of the window that a button went down on the
// web view w, which takes the press.
func (w *window) pressed(ev id, button int) {
	if s := w.host.surface; s != nil && !w.host.closed {
		x, y := s.location(ev)
		s.send(platform.SurfaceEvent{Kind: platform.WebViewPress, X: x, Y: y, Button: button, Mods: eventMods(ev)})
	}
}

// TabInto gives the web view the keyboard as the window's key view loop
// does, which tells WebKit to focus the page's first element, or its last
// going back: the web view follows the surface in the loop, or precedes
// it.
func (w *window) TabInto(back bool) {
	s := w.host.surface
	if w.closed || s == nil {
		return
	}
	withPool(func() {
		if back {
			send(w.web, "setNextKeyView:", uintptr(s.view))
			send(w.win, "selectKeyViewPrecedingView:", uintptr(s.view))
		} else {
			send(s.view, "setNextKeyView:", uintptr(w.web))
			send(w.win, "selectKeyViewFollowingView:", uintptr(s.view))
		}
	})
}

// tabOut gives the content the keyboard back as Tab leaves the page of the
// web view w past its last element, or Shift+Tab past its first.
func (w *window) tabOut(back bool) {
	s := w.host.surface
	if s == nil || w.host.closed {
		return
	}
	send(w.win, "makeFirstResponder:", uintptr(s.view))
	ev := platform.SurfaceEvent{Kind: platform.WebViewTabOut, Key: platform.KeyTab, WebView: w}
	if back {
		ev.Mods = platform.ModShift
	}
	s.send(ev)
}

// webViewOf returns the web view that is view or holds it.
func webViewOf(view id) *window {
	for v := view; v != 0; v = send(v, "superview") {
		if w := theBackend.byWebView[v]; w != nil {
			return w
		}
	}
	return nil
}

// closeWebView closes a web view: by Close, or as its window closes.
func (w *window) closeWebView() {
	if w.closed {
		return
	}
	w.closed = true
	b := w.b
	withPool(func() {
		if w.hasKeyboard() && w.host.surface != nil {
			send(w.win, "makeFirstResponder:", uintptr(w.host.surface.view))
		}
		if w.foreign {
			send(w.web, "removeFromSuperview")
			send(w.clip, "removeFromSuperview")
			release(w.web)
			release(w.mask)
			release(w.pane)
			release(w.clip)
			return
		}
		w.stopObserving()
		send(w.ucc, "removeScriptMessageHandlerForName:", uintptr(nsString("mygo")))
		if w.opts.PictureInPicture {
			send(w.ucc, "removeScriptMessageHandlerForName:", uintptr(nsString(pipHandler)))
		}
		send(w.ucc, "removeAllUserScripts")
		send(w.web, "stopLoading")
		send(w.web, "setNavigationDelegate:", 0)
		send(w.web, "setUIDelegate:", 0)
		send(w.clip, "removeFromSuperview")
		delete(b.byDelegate, w.delegate)
		delete(b.byWebView, w.web)
		release(w.lastMouseDown)
		w.lastMouseDown = 0
		w.mouseOrder.close()
		release(w.ucc)
		release(w.web)
		release(w.mask)
		release(w.pane)
		release(w.clip)
		// WebKit may still hold the delegate as the page goes.
		autorelease(w.delegate)
	})
	h := w.host
	h.webViews = slices.DeleteFunc(h.webViews, func(v *window) bool { return v == w })
	if s := h.surface; s != nil {
		s.placed = slices.DeleteFunc(s.placed, func(p platform.WebViewPlacement) bool { return p.WebView == platform.WebView(w) })
	}
}

// closeWebViews closes the web views of a window that closes.
func (w *window) closeWebViews() {
	for len(w.webViews) > 0 {
		w.webViews[len(w.webViews)-1].closeWebView()
	}
}

var (
	exitOnce     sync.Once
	msgExitEvent func(cls id, sel objc.SEL, typ uint, loc NSPoint, flags uint, ts float64, wn int, ctx id, en, tn int, data uintptr) id
)

// leave tells the page of the web view w that the pointer left it, as it
// went onto what the content painted over the page: an exit outside the
// view, which WebKit takes as a move there, unhovering what was under the
// pointer.
func (w *window) leave(ev id) {
	exitOnce.Do(func() { purego.RegisterFunc(&msgExitEvent, msgSendAddr) })
	const typeMouseExited = 9 // NSEventTypeMouseExited
	exit := msgExitEvent(class("NSEvent"), sel("enterExitEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:trackingNumber:userData:"),
		typeMouseExited, NSPoint{X: -1e5, Y: -1e5}, 0, msgFloat(ev, sel("timestamp")), sendInt(w.win, "windowNumber"), 0, 0, 0, 0)
	mouseEventSuper(w.web, sel("mouseExited:"), exit)
}

// webViewMethods are the overrides of MyGoWebView for web views in a
// window of native UI: a press tells the content, which closes its
// popovers, and the mouse moving where the content painted over the page
// is the content's alone, which sets the cursor there; the page hears
// that it left.
func webViewMethods() []objc.MethodDef {
	press := func(button int) func(id, objc.SEL, id) {
		return func(self id, cmd objc.SEL, ev id) {
			if w := theBackend.byWebView[self]; w != nil && w.host != nil {
				w.pressed(ev, button)
			}
			mouseEventSuper(self, cmd, ev)
		}
	}
	moved := func(order bool) func(id, objc.SEL, id) {
		return func(self id, cmd objc.SEL, ev id) {
			if w := theBackend.byWebView[self]; w != nil && w.host != nil {
				if w.covered(ev) {
					if w.pointerIn {
						w.pointerIn = false
						w.leave(ev)
					}
					return
				}
				w.pointerIn = true
			}
			if order {
				mouseEventSuper(self, cmd, ev)
				return
			}
			sendSuper(self, "MyGoWebView", cmd, uintptr(ev))
		}
	}
	exited := func(self id, cmd objc.SEL, ev id) {
		if w := theBackend.byWebView[self]; w != nil {
			w.pointerIn = false
		}
		mouseEventSuper(self, cmd, ev)
	}
	return []objc.MethodDef{
		// An embedded page follows its host window's activation policy.
		method("acceptsFirstMouse:", func(self id, _ objc.SEL, ev id) bool {
			w := theBackend.byWebView[self]
			if w == nil {
				return true
			}
			if w.host != nil {
				w = w.host
			}
			return !w.opts.ConsumeActivationClick
		}),
		method("scrollWheel:", func(self id, cmd objc.SEL, ev id) {
			w := theBackend.byWebView[self]
			if w == nil || w.host == nil || w.host.surface == nil || w.opts == nil || !w.opts.ScrollToContainer {
				sendSuper(self, "MyGoWebView", cmd, uintptr(ev))
				return
			}
			scrollWheel(w.host.surface, ev)
		}),
		method("rightMouseDown:", press(1)),
		method("otherMouseDown:", press(2)),
		method("mouseMoved:", moved(true)),
		method("mouseEntered:", moved(true)),
		method("mouseExited:", exited),
		method("cursorUpdate:", moved(false)),
		// The content resizes a web view as its window resizes, frame by
		// frame: told of the window's live resize, WebKit would show the
		// page's scrollers throughout it, at the page's last width.
		method("viewWillStartLiveResize", func(self id, cmd objc.SEL) {
			if w := theBackend.byWebView[self]; w == nil || w.host == nil {
				sendSuper(self, "MyGoWebView", cmd)
			}
		}),
		method("viewDidEndLiveResize", func(self id, cmd objc.SEL) {
			if w := theBackend.byWebView[self]; w == nil || w.host == nil {
				sendSuper(self, "MyGoWebView", cmd)
			}
		}),
		method("accessibilityParent", func(self id, cmd objc.SEL) id {
			if w := theBackend.byWebView[self]; w != nil && w.accessParent != 0 {
				return w.accessParent
			}
			return sendSuper(self, "MyGoWebView", cmd)
		}),
	}
}

// unhandledKey gives the content a key that the page of the web view in
// the clip view clip left unhandled, and reports whether it did. WebKit
// sends such a key on up the responder chain, to the clip view: the
// surface, a sibling of the clip view, would never get it. Tab stays out
// of it, as WebKit moves the keyboard with it.
func unhandledKey(clip, ev id) bool {
	w := clipWebView(clip)
	if w == nil {
		return false
	}
	k := eventKey(ev)
	if k == platform.KeyTab {
		return false
	}
	w.host.surface.send(platform.SurfaceEvent{Kind: platform.WebViewKey, Key: k, PhysicalKey: physicalKey(ev), Mods: eventMods(ev), Repeat: sendBool(ev, "isARepeat"), WebView: w})
	return true
}

// unhandledCommand gives the content the key k of a command the page of
// the web view in the clip view clip left, and reports whether it did.
func unhandledCommand(clip id, k platform.Key) bool {
	w := clipWebView(clip)
	if w == nil {
		return false
	}
	w.host.surface.send(platform.SurfaceEvent{Kind: platform.WebViewKey, Key: k, WebView: w})
	return true
}

// clipWebView returns the web view in the clip view clip, or in the pane
// inside it, which is the web view's next responder, while its window
// shows native UI.
func clipWebView(clip id) *window {
	for _, v := range theBackend.byWebView {
		if v.clip == clip || v.pane == clip {
			if v.host == nil || v.host.closed || v.host.surface == nil {
				return nil
			}
			return v
		}
	}
	return nil
}

func registerClipViewClass() {
	classDef("MyGoClipView", "NSView", nil, []objc.MethodDef{
		method("isFlipped", func(self id, _ objc.SEL) bool { return true }),
		method("keyDown:", func(self id, cmd objc.SEL, ev id) {
			if !unhandledKey(self, ev) {
				sendSuper(self, "MyGoClipView", cmd, uintptr(ev))
			}
		}),
		// An Escape (or Cmd+.) the page left comes as the command it stands
		// for: WebKit sends the commands its web process does not know up
		// the responder chain first, and resends the key only if no
		// responder took the command, which a panel, as a flyout's, does.
		// NSView has no cancelOperation: of its own: a command no web view
		// takes goes on up the responder chain, as NSResponder's
		// doCommandBySelector: sends it.
		method("cancelOperation:", func(self id, cmd objc.SEL, sender id) {
			if !unhandledCommand(self, platform.KeyEscape) {
				if next := send(self, "nextResponder"); next != 0 {
					send(next, "doCommandBySelector:", uintptr(cmd))
				}
			}
		}),
		// Assistive technology finds the page in the element of the
		// content showing it, not beside the content.
		method("accessibilityChildren", func(self id, _ objc.SEL) id { return nsArray() }),
	})
}

// BridgeFetch reports whether the bridge posts its messages with fetch,
// through the handler of MyGo's schemes, rather than to the script message
// handler. WebKit before 622 (Safari 26, which older macOS gets with
// Safari's updates) turns the body of every script message into an
// Objective-C object with JavaScriptCore on the main thread, which
// registers that thread with the garbage collector of a VM in the app's
// process. The collector scans the stacks of the threads it knows from
// threads of its own, and when it catches the main thread running Go code,
// on a goroutine's stack outside the thread's, it reads a stack of a
// negative size and the app dies (#3131).
func (b *Backend) BridgeFetch() bool { return webViewBuilt && webKitConvertsWithJSC() }

var webKitConvertsWithJSC = sync.OnceValue(func() bool {
	if !webViewBuilt {
		return false
	}
	var v string
	withPool(func() {
		// Its bundle read from its path, which loads none of its code:
		// native UI's windows ask too, and an app whose windows all show it
		// never opens WebKit (openWebKit).
		bundle := send(class("NSBundle"), "bundleWithPath:", uintptr(nsString("/System/Library/Frameworks/WebKit.framework")))
		v = goString(send(send(bundle, "infoDictionary"), "objectForKey:", uintptr(nsString("CFBundleVersion"))))
	})
	return webKitBranch(v) < 622
})

// webKitBranch returns the branch of a WebKit bundle version, as 621 of
// 20621.3.11, whose leading digits tell the system it was built for; 0 for
// a version it does not read.
func webKitBranch(version string) int {
	major, _, _ := strings.Cut(version, ".")
	n, err := strconv.Atoi(major)
	if err != nil {
		return 0
	}
	return n % 1000
}
