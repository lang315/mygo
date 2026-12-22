//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"time"
	"unicode/utf16"
	"unsafe"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/wincb"
	"github.com/egoist/mygo/transfer"
)

// Hooks for tests of native UI with input methods, file drops and
// assistive technology.

func surfaceByHandle(hwnd uintptr) *surface {
	if w := theBackend.windows[hwnd]; w != nil {
		return w.surf()
	}
	return nil
}

// TestDocumentFeed returns the text around the caret that input methods
// get from a window showing native UI with IMR_DOCUMENTFEED, and the
// selection in it, in runes.
func TestDocumentFeed(hwnd uintptr) (text string, start, length int, ok bool) {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return "", 0, 0, false
	}
	size, _, _ := procSendMessageW.Call(s.hwnd, wmImeRequest, imrDocumentFeed, 0)
	if size == 0 {
		return "", 0, 0, true
	}
	buf := make([]uint32, (size+3)/4)
	rs := (*reconvertString)(unsafe.Pointer(&buf[0]))
	rs.Size = uint32(size)
	procSendMessageW.Call(s.hwnd, wmImeRequest, imrDocumentFeed, uintptr(unsafe.Pointer(rs)))
	units := unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(rs), rs.StrOffset)), rs.StrLen)
	from := int(rs.TargetStrOffset / 2)
	to := from + int(rs.TargetStrLen)
	return string(utf16.Decode(units)), runeOffset(units, from), runeOffset(units, to) - runeOffset(units, from), true
}

// TestComposeOver does what an input method that converts typed text again
// does: unless from is -1, it settles the reconversion of length runes from
// rune from of the text around the caret; then it composes text with the
// caret at caret, or commits it.
func TestComposeOver(hwnd uintptr, text string, caret int, commit bool, from, length int) bool {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return false
	}
	if from >= 0 {
		doc, _, _, _ := TestDocumentFeed(hwnd)
		units := utf16Units(doc)
		head := uint32(unsafe.Sizeof(reconvertString{}))
		buf := make([]uint32, (int(head)+len(units)*2+3)/4)
		rs := (*reconvertString)(unsafe.Pointer(&buf[0]))
		a, b := unitOffset(doc, from), unitOffset(doc, from+length)
		*rs = reconvertString{Size: head + uint32(len(units))*2, StrLen: uint32(len(units)), StrOffset: head,
			CompStrLen: uint32(b - a), CompStrOffset: uint32(a) * 2, TargetStrLen: uint32(b - a), TargetStrOffset: uint32(a) * 2}
		copy(unsafe.Slice((*uint16)(unsafe.Add(unsafe.Pointer(rs), head)), len(units)), units)
		if r, _, _ := procSendMessageW.Call(s.hwnd, wmImeRequest, imrConfirmReconvertString, uintptr(unsafe.Pointer(rs))); r == 0 {
			return false
		}
	}
	// Input methods compose in contexts out of the test's reach: send what
	// WM_IME_COMPOSITION would.
	if commit {
		s.composed(platform.SurfaceEvent{Kind: platform.TextInput, Text: text})
	} else {
		s.composed(platform.SurfaceEvent{Kind: platform.TextComposition, Text: text, Caret: caret})
	}
	return true
}

// testDataObject is an IDataObject holding files, as Explorer's are.
type testDataObject struct {
	vtbl  *[12]uintptr
	refs  int32
	paths []string
}

var (
	testDataVtbl    [12]uintptr
	testDataObjects = map[uintptr]*testDataObject{}
)

func newTestDataObject(paths []string) uintptr {
	if testDataVtbl[0] == 0 {
		const eNotImpl, dvFormatEtc = 0x80004001, 0x80040064
		data := func(this uintptr) *testDataObject { return testDataObjects[this] }
		isHDrop := func(f uintptr) bool {
			fe := (*formatEtc)(native(f))
			return fe.Format == cfHDrop && fe.Tymed&tymedHGlobal != 0
		}
		notImpl := wincb.New(func(this, a, b, c uintptr) uintptr { return eNotImpl })
		testDataVtbl = [12]uintptr{
			wincb.New(func(this, riid, out uintptr) uintptr {
				*(*uintptr)(native(out)) = this
				data(this).refs++
				return sOK
			}),
			wincb.New(func(this uintptr) uintptr { d := data(this); d.refs++; return uintptr(d.refs) }),
			wincb.New(func(this uintptr) uintptr {
				d := data(this)
				if d.refs--; d.refs == 0 {
					delete(testDataObjects, this)
				}
				return uintptr(d.refs)
			}),
			// GetData: a DROPFILES followed by the paths, as an HDROP.
			wincb.New(func(this, format, medium uintptr) uintptr {
				if !isHDrop(format) {
					return dvFormatEtc
				}
				var names []uint16
				for _, p := range data(this).paths {
					names = append(names, utf16z(p)...)
				}
				names = append(names, 0)
				const headSize, gmemZeroInit = 20, 0x40 // DROPFILES: pFiles, pt, fNC, fWide
				h, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, uintptr(headSize+2*len(names)))
				p, _, _ := procGlobalLock.Call(h)
				*(*uint32)(native(p)) = headSize
				*(*uint32)(unsafe.Add(native(p), 16)) = 1 // fWide
				copy(unsafe.Slice((*uint16)(unsafe.Add(native(p), headSize)), len(names)), names)
				procGlobalUnlock.Call(h)
				*(*stgMedium)(native(medium)) = stgMedium{Tymed: tymedHGlobal, Handle: h}
				return sOK
			}),
			notImpl,
			wincb.New(func(this, format uintptr) uintptr { // QueryGetData
				if isHDrop(format) {
					return sOK
				}
				return dvFormatEtc
			}),
			notImpl, notImpl, notImpl, notImpl, notImpl, notImpl,
		}
	}
	d := &testDataObject{vtbl: &testDataVtbl, refs: 1, paths: paths}
	p := uintptr(unsafe.Pointer(d))
	testDataObjects[p] = d
	return p
}

// TestDropFiles drags files from Explorer to (x, y), in DIPs, of a window
// showing native UI and drops them there, through its drop target, and
// reports whether the content took them over there and when dropped.
func TestDropFiles(hwnd uintptr, x, y float64, paths []string) (over, dropped bool) {
	s := surfaceByHandle(hwnd)
	if s == nil || s.dropTarget == 0 {
		return false, false
	}
	data := newTestDataObject(paths)
	defer release(data)
	scale := float64(s.dpi()) / 96
	pt := point{int32(x * scale), int32(y * scale)}
	procClientToScreen.Call(s.hwnd, uintptr(unsafe.Pointer(&pt)))
	pl := uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32 // a POINTL, passed by value
	const all = dropEffectCopy | 2 | dropEffectLink         // and DROPEFFECT_MOVE, as Explorer allows
	effect := uint32(all)
	comCall(s.dropTarget, 3, data, 0, pl, uintptr(unsafe.Pointer(&effect))) // DragEnter
	effect = all
	comCall(s.dropTarget, 4, 0, pl, uintptr(unsafe.Pointer(&effect))) // DragOver
	over = effect == dropEffectCopy
	effect = all
	comCall(s.dropTarget, 6, data, 0, pl, uintptr(unsafe.Pointer(&effect))) // Drop
	return over, effect == dropEffectCopy
}

// TestDropData uses the production IDataObject and OLE destination with
// no process-local token, exercising serialized data and delayed rendering.
func TestDropData(hwnd uintptr, x, y float64, d transfer.Data, ops transfer.Operation) (operation transfer.Operation, dropped bool) {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return
	}
	data := newDragData(platform.DragRequest{Data: d.Snapshot()})
	defer release(data)
	scale := float64(s.dpi()) / 96
	pt := point{int32(x * scale), int32(y * scale)}
	procClientToScreen.Call(s.hwnd, uintptr(unsafe.Pointer(&pt)))
	pl := uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32
	effect := uint32(ops)
	comCall(s.dropTarget, 3, data, 0, pl, uintptr(unsafe.Pointer(&effect)))
	operation = transfer.Operation(effect)
	effect = uint32(ops)
	comCall(s.dropTarget, 6, data, 0, pl, uintptr(unsafe.Pointer(&effect)))
	dropped = effect != 0
	return
}

// TestDragFiles drags files from another application to (x, y), in DIPs,
// of a window showing native UI and drops them there, as OLE does: through
// the window's drop target, with the production IDataObject, asking the
// target again while the window runs until it takes them, as the page of
// a web view answers later, for a few seconds. It reports whether the
// drop took them.
func TestDragFiles(hwnd uintptr, x, y float64, paths []string) (dropped bool) {
	s := surfaceByHandle(hwnd)
	files, err := transfer.FileData(paths...)
	if s == nil || err != nil {
		return false
	}
	data := newDragData(platform.DragRequest{Data: files.Snapshot()})
	defer release(data)
	scale := float64(s.dpi()) / 96
	pt := point{int32(x * scale), int32(y * scale)}
	procClientToScreen.Call(s.hwnd, uintptr(unsafe.Pointer(&pt)))
	pl := uintptr(uint32(pt.X)) | uintptr(uint32(pt.Y))<<32
	const all = dropEffectCopy | dropEffectMove | dropEffectLink
	effect := uint32(all)
	comCall(s.dropTarget, 3, data, 0, pl, uintptr(unsafe.Pointer(&effect))) // DragEnter
	for end := time.Now().Add(5 * time.Second); effect == 0 && time.Now().Before(end); {
		theBackend.Step()
		effect = all
		comCall(s.dropTarget, 4, 0, pl, uintptr(unsafe.Pointer(&effect))) // DragOver
	}
	if effect == 0 {
		comCall(s.dropTarget, 5) // DragLeave
		return false
	}
	effect = all
	comCall(s.dropTarget, 6, data, 0, pl, uintptr(unsafe.Pointer(&effect))) // Drop
	return effect != 0
}

// TestAccessNode is an element of native UI as UI Automation reads it: the
// name of its control type, its name, and its value.
type TestAccessNode struct {
	Role, Label, Value string
	simple             uintptr
}

var uiaControlTypeNames = map[int32]string{50000: "Button", 50002: "CheckBox", 50003: "ComboBox", 50004: "Edit",
	50005: "Hyperlink", 50006: "Image", 50008: "List", 50012: "ProgressBar", 50013: "RadioButton", 50015: "Slider",
	50020: "Text", 50022: "ToolTip", 50026: "Group", 50033: "Pane", 50007: "ListItem", 50028: "DataGrid", 50029: "DataItem", 50036: "Table",
	50035: "HeaderItem", 50038: "Separator"}

// uiaPattern returns an element's provider of a pattern, or 0.
func uiaPattern(simple uintptr, pattern int) uintptr {
	var p uintptr
	comCall(simple, 4, uintptr(pattern), uintptr(unsafe.Pointer(&p))) // GetPatternProvider
	return p
}

func uiaProperty(simple uintptr, property int) variant {
	var v variant
	comCall(simple, 5, uintptr(property), uintptr(unsafe.Pointer(&v))) // GetPropertyValue
	return v
}

func takeBSTR(b uintptr) string {
	s := wstr(b)
	procSysFreeString.Call(b)
	return s
}

// TestAccessibility reads the elements of a window showing native UI as UI
// Automation's clients do, in order, and reports false when it cannot.
func TestAccessibility(hwnd uintptr) ([]TestAccessNode, bool) {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return nil, false
	}
	var nodes []TestAccessNode
	var walk func(fragment uintptr)
	walk = func(fragment uintptr) {
		var child uintptr
		comCall(fragment, 3, 3, uintptr(unsafe.Pointer(&child))) // Navigate(FirstChild)
		for child != 0 {
			simple := queryInterface(child, &uiaIIDs[ifaceSimple])
			n := TestAccessNode{simple: simple}
			n.Role = uiaControlTypeNames[int32(uiaProperty(simple, uiaControlTypeProperty).Val)]
			if v := uiaProperty(simple, uiaNameProperty); v.VT == vtBSTR {
				n.Label = takeBSTR(uintptr(v.Val))
			}
			if p := uiaPattern(simple, 10015); p != 0 { // Toggle
				var state int32
				comCall(p, 4, uintptr(unsafe.Pointer(&state)))
				n.Value = strconv.Itoa(int(state))
				release(p)
			} else if p := uiaPattern(simple, 10002); p != 0 { // Value
				var b uintptr
				comCall(p, 4, uintptr(unsafe.Pointer(&b)))
				n.Value = takeBSTR(b)
				release(p)
			} else if p := uiaPattern(simple, 10003); p != 0 { // RangeValue
				var v float64
				comCall(p, 4, uintptr(unsafe.Pointer(&v)))
				n.Value = strconv.FormatFloat(v, 'g', -1, 64)
				release(p)
			} else if n.Role == "Text" {
				n.Value = n.Label
			}
			nodes = append(nodes, n)
			walk(child)
			var next uintptr
			comCall(child, 3, 1, uintptr(unsafe.Pointer(&next))) // Navigate(NextSibling)
			release(simple)
			release(child)
			child = next
		}
	}
	walk(s.accessRoot().ptr(ifaceFragment))
	return nodes, true
}

// TestAccessibilityPerform acts on the element labeled label as UI
// Automation's clients do: "press", "increment", "decrement", "focus", or
// "value" to set its text to value. It reports whether the element can.
func TestAccessibilityPerform(hwnd uintptr, label, action, value string) bool {
	nodes, _ := TestAccessibility(hwnd)
	for _, n := range nodes {
		if n.Label != label {
			continue
		}
		call := func(pattern, method int, args ...uintptr) bool {
			p := uiaPattern(n.simple, pattern)
			if p == 0 {
				return false
			}
			defer release(p)
			return comCall(p, method, args...) == sOK
		}
		switch action {
		case "press":
			// Invoke, Toggle, SelectionItem's Select, or ExpandCollapse's
			// Expand.
			return call(10000, 3) || call(10015, 3) || call(10010, 3) || call(10005, 3)
		case "increment", "decrement":
			p := uiaPattern(n.simple, 10003)
			if p == 0 {
				return false
			}
			defer release(p)
			var v float64
			comCall(p, 4, uintptr(unsafe.Pointer(&v)))
			if action == "increment" {
				v++
			} else {
				v--
			}
			if runtime.GOARCH == "amd64" {
				// Go's calls set the XMM registers too, where SetValue
				// takes its double.
				return comCall(p, 3, uintptr(math.Float64bits(v))) == sOK
			}
			return uiaOf(p).setRangeValue(v) == sOK
		case "focus":
			f := queryInterface(n.simple, &uiaIIDs[ifaceFragment])
			defer release(f)
			return comCall(f, 7) == sOK // SetFocus
		case "value":
			text := u16(value)
			defer runtime.KeepAlive(text)
			return call(10002, 3, uintptr(unsafe.Pointer(text)))
		}
		return false
	}
	return false
}

// TestSurfacePixel returns the color the screen shows at (x, y), in DIPs,
// in a window showing native UI, once what was drawn shows: there, in a
// window without a redirection bitmap, the frames over the material.
func TestSurfacePixel(hwnd uintptr, x, y float64) (r, g, b uint8, ok bool) {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return 0, 0, 0, false
	}
	dwmapi.NewProc("DwmFlush").Call()
	scale := float64(s.dpi()) / 96
	pt := point{int32(math.Round(x * scale)), int32(math.Round(y * scale))}
	procClientToScreen.Call(s.hwnd, uintptr(unsafe.Pointer(&pt)))
	screen, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screen)
	px, _, _ := gdi32.NewProc("GetPixel").Call(screen, uintptr(pt.X), uintptr(pt.Y))
	if px == 0xFFFFFFFF { // CLR_INVALID
		return 0, 0, 0, false
	}
	return uint8(px), uint8(px >> 8), uint8(px >> 16), true
}

// TestUIAClientEdits reads the Edit elements of a window as a client of UI
// Automation does (CUIAutomation: ElementFromHandle, FindAll of the
// descendants), through UI Automation's core, which is how a screen reader
// gets the bounding rectangles: left, top, width and height on the screen,
// in pixels. It must run off the main thread, which answers the core's calls
// to the provider.
func TestUIAClientEdits(hwnd uintptr) (rects [][4]int32, ok bool) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	procCoInitializeEx.Call(0, 0) // a multithreaded apartment
	clsid := GUID{0xff48dba4, 0x60ef, 0x4201, [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
	iid := GUID{0x30cbe57d, 0xd9d0, 0x452a, [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
	var auto uintptr
	if hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsid)), 0, clsctxInprocServer, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&auto))); failed(hr) {
		return nil, false
	}
	defer release(auto)
	var root, cond, found uintptr
	if failed(comCall(auto, 6, hwnd, uintptr(unsafe.Pointer(&root)))) { // ElementFromHandle
		return nil, false
	}
	defer release(root)
	comCall(auto, 21, uintptr(unsafe.Pointer(&cond))) // CreateTrueCondition
	defer release(cond)
	if failed(comCall(root, 6, 4, cond, uintptr(unsafe.Pointer(&found)))) { // FindAll(TreeScope_Descendants)
		return nil, false
	}
	defer release(found)
	var n int32
	comCall(found, 3, uintptr(unsafe.Pointer(&n))) // get_Length
	for i := range n {
		var el uintptr
		comCall(found, 4, uintptr(i), uintptr(unsafe.Pointer(&el))) // GetElement
		var typ int32
		comCall(el, 21, uintptr(unsafe.Pointer(&typ))) // get_CurrentControlType
		if typ == 50004 {
			var r [4]int32                               // RECT: left, top, right, bottom
			comCall(el, 43, uintptr(unsafe.Pointer(&r))) // get_CurrentBoundingRectangle
			rects = append(rects, [4]int32{r[0], r[1], r[2] - r[0], r[3] - r[1]})
		}
		release(el)
	}
	return rects, true
}

// TestWindowPixelsUnderSurface reads the window's own pixels (its
// redirection bitmap) across its client area, under the surface showing
// native UI too, which DWM shows where the surface shrinks before the
// window does (fillUnder), and returns the first that is not the content's
// background, as "(x, y) is #rrggbb", or "" when all are. ok is false when
// it cannot tell: the content has no opaque background yet, the window
// has no pixels of its own, or the frames are drawn into them (GDI).
func TestWindowPixelsUnderSurface(hwnd uintptr) (off string, ok bool) {
	offs, _, _, ok := pixelsUnderSurface(hwnd, 1)
	if len(offs) > 0 {
		off = offs[0]
	}
	return off, ok
}

// TestPixelsUnderSurfaceDiag describes the window's own pixels under its
// surface for a test that found one that is not the content's background:
// the client area and the surface's rectangle, how many of the samples are
// off and the first of them, then the same once fillUnder painted them
// again. Off samples that the fill clears say no fill ran after the last
// change of size; ones it does not clear say something paints over the
// fill, or the pixels read are not the ones painted.
func TestPixelsUnderSurfaceDiag(hwnd uintptr) string {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return "no surface"
	}
	var c, sr rect
	procGetClientRect.Call(s.w.hwnd, uintptr(unsafe.Pointer(&c)))
	procGetWindowRect.Call(s.hwnd, uintptr(unsafe.Pointer(&sr)))
	var origin point
	procClientToScreen.Call(s.w.hwnd, uintptr(unsafe.Pointer(&origin)))
	d := fmt.Sprintf("the client area is %dx%d at (%d, %d) on the screen, the surface (%d, %d)-(%d, %d), cloaked %v, drawn %v",
		c.Right, c.Bottom, origin.X, origin.Y, sr.Left, sr.Top, sr.Right, sr.Bottom, s.cloaked, s.drawn)
	offs, off, n, ok := pixelsUnderSurface(hwnd, 8)
	d += fmt.Sprintf("; %d of %d samples off (readable %v), the first %v", off, n, ok, offs)
	s.fillUnder()
	offs, off, n, ok = pixelsUnderSurface(hwnd, 8)
	return d + fmt.Sprintf("; after fillUnder again, %d of %d off (readable %v), the first %v", off, n, ok, offs)
}

// pixelsUnderSurface samples the window's own pixels as
// TestWindowPixelsUnderSurface does, and returns the first keep of the
// samples that are not the content's background, how many are not (off),
// and how many it read (n).
func pixelsUnderSurface(hwnd uintptr, keep int) (offs []string, off, n int, ok bool) {
	s := surfaceByHandle(hwnd)
	if s == nil || s.bgBrush == 0 || s.pixels || s.viaComposition() {
		return nil, 0, 0, false
	}
	var c rect
	procGetClientRect.Call(s.w.hwnd, uintptr(unsafe.Pointer(&c)))
	if c.Right <= 0 || c.Bottom <= 0 {
		return nil, 0, 0, false
	}
	const dcxCache = 0x2
	dc, _, _ := procGetDCEx.Call(s.w.hwnd, 0, dcxCache)
	if dc == 0 {
		return nil, 0, 0, false
	}
	defer procReleaseDC.Call(s.w.hwnd, dc)
	return offBackground(s, dc, c, keep)
}

// TestSurfacePixels reads the pixels of the window's surface showing
// native UI drawn in memory, which GDI copied into the window, as DWM
// shows them, and returns the first that is not the content's background,
// as "(x, y) is #rrggbb", or "" when all are. ok is false when it cannot
// tell: the content has no opaque background yet, or its frames show
// otherwise (a GPU renderer's swap chain, DirectComposition).
func TestSurfacePixels(hwnd uintptr) (off string, ok bool) {
	s := surfaceByHandle(hwnd)
	if s == nil || s.bgBrush == 0 || !s.pixels || s.viaComposition() {
		return "", false
	}
	var c rect
	procGetClientRect.Call(s.hwnd, uintptr(unsafe.Pointer(&c)))
	if c.Right <= 0 || c.Bottom <= 0 {
		return "", false
	}
	dc, _, _ := procGetDC.Call(s.hwnd)
	if dc == 0 {
		return "", false
	}
	defer procReleaseDC.Call(s.hwnd, dc)
	offs, _, _, ok := offBackground(s, dc, c, 1)
	if len(offs) > 0 {
		off = offs[0]
	}
	return off, ok
}

// offBackground samples the pixels of dc within c, and returns the first
// keep of those that are not the content's background, as "(x, y) is
// #rrggbb", how many are not (off), and how many it read (n). ok is false
// when a pixel cannot be read.
func offBackground(s *surface, dc uintptr, c rect, keep int) (offs []string, off, n int, ok bool) {
	want := uint32(s.bg.R) | uint32(s.bg.G)<<8 | uint32(s.bg.B)<<16
	// A grid of 17 by 17 pixels, the edges of the client area among them.
	const grid = 16
	for i := range grid + 1 {
		for j := range grid + 1 {
			x, y := (c.Right-1)*int32(j)/grid, (c.Bottom-1)*int32(i)/grid
			px, _, _ := procGetPixel.Call(dc, uintptr(x), uintptr(y))
			if px == 0xFFFFFFFF { // CLR_INVALID
				return nil, off, n, false
			}
			n++
			if uint32(px) != want {
				off++
				if len(offs) < keep {
					offs = append(offs, fmt.Sprintf("(%d, %d) is #%02x%02x%02x", x, y, byte(px), byte(px>>8), byte(px>>16)))
				}
			}
		}
	}
	return offs, off, n, true
}

// TestCloaked reports whether DWM keeps the window hwnd out of sight
// (DWMWA_CLOAKED), and whether the first frame of its native UI reached
// its surface.
func TestCloaked(hwnd uintptr) (cloaked, drawn bool) {
	const dwmwaCloaked = 14
	var v uint32
	procDwmGetWindowAttribute.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
	s := surfaceByHandle(hwnd)
	return v != 0, s != nil && s.drawn
}

// TestUncloaks reports how many windows of native UI came out of DWM's cloak
// by the frame that showed in them, and how many by the timer that shows a
// window no frame showed in.
func TestUncloaks() (byFrame, byTimer int) { return uncloaks.frame, uncloaks.timer }

// TestShowedCloaked reports whether DWM kept the window hwnd out of sight
// as it last showed, which keeps DWM from playing its open animation.
func TestShowedCloaked(hwnd uintptr) bool {
	s := surfaceByHandle(hwnd)
	return s != nil && s.showedCloaked
}

// TestSurfaceComposed reports whether the frames of the native UI in the window
// hwnd show through DirectComposition: in a window without a redirection
// bitmap, as a flyout's, and over web views.
func TestSurfaceComposed(hwnd uintptr) bool {
	s := surfaceByHandle(hwnd)
	return s != nil && s.viaComposition()
}

// TestWindowAnimations has windows of native UI show as though the system's
// window animations were on, or off, until restore. Both are called on the
// main thread.
func TestWindowAnimations(on bool) (restore func()) {
	prev := windowsAnimate
	windowsAnimate = func() bool { return on }
	return func() { windowsAnimate = prev }
}

// TestHoldReveal has the windows of native UI that show cloaked stay so
// after their first frame, as though DWM had not composed it yet (reveal),
// until release, which restores the wait: those shown meanwhile do not show
// when timerUncloak would fire either. Both are called on the main thread.
func TestHoldReveal() (release func()) {
	held := make(chan struct{})
	prevWait, prevAfter := awaitComposition, uncloakAfter
	awaitComposition = func() { <-held }
	uncloakAfter = time.Minute
	return func() {
		awaitComposition, uncloakAfter = prevWait, prevAfter
		close(held)
	}
}

// TestUndrawnCloaked reports how many windows of native UI have not had
// their first frame reach their surface, and whether DWM keeps all of them
// out of sight: a window's first frame may build while NewWindow creates
// it, before a test has its handle.
func TestUndrawnCloaked() (n int, cloaked bool) {
	cloaked = true
	for _, h := range theBackend.surfaces {
		s := h.(*surface)
		if s.drawn {
			continue
		}
		n++
		c, _ := TestCloaked(s.w.hwnd)
		cloaked = cloaked && c
	}
	return n, cloaked
}

// TestWindowEdges returns the colors the screen shows at the middle of the
// window's left, top, right and bottom edges, on the outermost pixels of
// what DWM shows of it (DWMWA_EXTENDED_FRAME_BOUNDS, within the invisible
// borders), inset by in pixels: on Windows 11, the thickness of the border
// DWM draws there (DWMWA_VISIBLE_FRAME_BORDER_THICKNESS), so the colors
// are the content's just inside it. ok is false when they cannot be read.
func TestWindowEdges(hwnd uintptr) (edges [4][3]uint8, in int32, ok bool) {
	const dwmwaVisibleFrameBorderThickness = 37
	var s rect
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&s)), unsafe.Sizeof(s)); hr != 0 || s.Right <= s.Left || s.Bottom <= s.Top {
		return edges, 0, false
	}
	if windows11() {
		in = 1
		var t uint32
		if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaVisibleFrameBorderThickness, uintptr(unsafe.Pointer(&t)), unsafe.Sizeof(t)); hr == 0 {
			in = int32(t)
		}
	}
	procDwmFlush.Call()
	screen, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screen)
	x, y := (s.Left+s.Right)/2, (s.Top+s.Bottom)/2
	for i, pt := range [4]point{{s.Left + in, y}, {x, s.Top + in}, {s.Right - 1 - in, y}, {x, s.Bottom - 1 - in}} {
		px, _, _ := procGetPixel.Call(screen, uintptr(pt.X), uintptr(pt.Y))
		if px == 0xFFFFFFFF { // CLR_INVALID
			return edges, in, false
		}
		edges[i] = [3]uint8{uint8(px), uint8(px >> 8), uint8(px >> 16)}
	}
	return edges, in, true
}

// TestDevToolsWaiting returns how many DevTools calls the web views of a
// window of native UI made and have no answer to yet.
func TestDevToolsWaiting(hwnd uintptr) int {
	s := surfaceByHandle(hwnd)
	if s == nil {
		return -1
	}
	n := 0
	for _, v := range s.w.webViews {
		n += len(v.calls)
	}
	return n
}
