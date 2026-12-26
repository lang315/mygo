//go:build windows && (amd64 || arm64)

package windows

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// touchHandler records what a surface sends, and answers DragRegionAt
// for the points in drag, as a title bar the content draws.
type touchHandler struct {
	platform.WindowHandler
	events []platform.SurfaceEvent
	drag   platform.RectF
}

func (h *touchHandler) SurfaceEvent(ev platform.SurfaceEvent) bool {
	if ev.Kind == platform.DragRegionAt {
		return h.drag.Contains(ev.X, ev.Y)
	}
	h.events = append(h.events, ev)
	return false
}

// touchPointers sets platform.TouchPointers, as ui.EnableTouch does, for
// the test.
func touchPointers(t *testing.T, on bool) {
	old := platform.TouchPointers
	platform.TouchPointers = on
	t.Cleanup(func() { platform.TouchPointers = old })
}

// fingerMsg is a finger's WM_POINTER message, as pointerMessage reads it.
type fingerMsg struct {
	m     uint32
	id    uint16
	flags uint16
	x, y  float64
	t     uint32
	lost  bool // WM_POINTERCAPTURECHANGED
}

const (
	fingerPrimary   = pointerMessageFlagPrimary | pointerMessageFlagInContact
	fingerInContact = pointerMessageFlagInContact
	fingerCanceled  = pointerMessageFlagCanceled
)

func fingerDown(id, flags uint16, x, y float64, t uint32) fingerMsg {
	return fingerMsg{wmPointerDown, id, flags, x, y, t, false}
}

func fingerMove(id uint16, x, y float64) fingerMsg {
	return fingerMsg{wmPointerUpdate, id, fingerInContact, x, y, 0, false}
}

func fingerHover(id uint16, x, y float64) fingerMsg {
	return fingerMsg{wmPointerUpdate, id, 0, x, y, 0, false}
}

func fingerUp(id, flags uint16, x, y float64, t uint32) fingerMsg {
	return fingerMsg{wmPointerUp, id, flags, x, y, t, false}
}

func fingerLost(id uint16) fingerMsg { return fingerMsg{lost: true, id: id} }

type fingerCase struct {
	name  string
	msgs  []fingerMsg
	taken []bool
	want  []platform.SurfaceEventKind
	check func(t *testing.T, evs []platform.SurfaceEvent)
}

// fingerSurface returns a surface with a drag region along its top, as a
// title bar the content draws, at a finger's sample time 12.5.
func fingerSurface() (*surface, *touchHandler) {
	h := &touchHandler{drag: platform.RectF{W: 400, H: 40}}
	return &surface{w: &window{h: h, opts: &platform.WindowOptions{}}, sample: pointerSample{kind: platform.PointerTouch, time: 12.5}}, h
}

// sendFingers feeds s msgs, and checks which it took.
func sendFingers(t *testing.T, s *surface, msgs []fingerMsg, taken []bool) {
	t.Helper()
	for i, mm := range msgs {
		wp := uintptr(mm.flags)<<16 | uintptr(mm.id)
		var took bool
		if mm.lost {
			took = s.touchCaptureLost(wp)
		} else {
			took = s.fingerMessage(mm.m, wp, mm.x, mm.y, 0.5, mm.t)
		}
		if taken != nil && took != taken[i] {
			t.Errorf("message %d (%#x of %d): taken %v, want %v", i, mm.m, mm.id, took, taken[i])
		}
	}
}

func kindsOf(evs []platform.SurfaceEvent) []platform.SurfaceEventKind {
	var kinds []platform.SurfaceEventKind
	for _, ev := range evs {
		kinds = append(kinds, ev.Kind)
	}
	return kinds
}

// testFingerCases runs cases, with platform.TouchPointers pointers.
func testFingerCases(t *testing.T, pointers bool, cases []fingerCase) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			touchPointers(t, pointers)
			s, h := fingerSurface()
			sendFingers(t, s, c.msgs, c.taken)
			if kinds := kindsOf(h.events); !slices.Equal(kinds, c.want) {
				t.Fatalf("sent %v, want %v", kinds, c.want)
			}
			if c.check != nil {
				c.check(t, h.events)
			}
		})
	}
}

// TestFingerMessages feeds a surface of an app that asked for
// platform.TouchPointers a finger's WM_POINTER messages, as
// pointerMessage reads them: the primary finger forwards Touch: true
// PointerDown/Move/Up/Leave events (matching mobile and web) so ui's touch
// engine handles dragging controls like sliders, scrolling, flinging, and
// long presses; two fingers cancel the active press and send PointerZoom;
// a canceled finger or one another window takes cancels without a click;
// and a finger landing on a drag region is left to DefWindowProc, whose
// mouse moves the window (#1712). Every finger also comes on its own, by
// its pointer ID (#1884).
func TestFingerMessages(t *testing.T) {
	const (
		primary   = fingerPrimary
		inContact = fingerInContact
		canceled  = fingerCanceled
	)
	type msg = fingerMsg
	down, move, hover, up, lost := fingerDown, fingerMove, fingerHover, fingerUp, fingerLost
	const (
		touchDown   = platform.TouchDown
		touchMove   = platform.TouchMove
		touchUp     = platform.TouchUp
		touchCancel = platform.TouchCancel
		movePtr     = platform.PointerMove
		press       = platform.PointerDown
		release     = platform.PointerUp
		zoom        = platform.PointerZoom
		leave       = platform.PointerLeave
	)
	testFingerCases(t, true, []fingerCase{
		{
			name:  "drag forwards Touch: true pointer stream",
			msgs:  []msg{down(7, primary, 100, 200, 0), move(7, 100, 190), move(7, 100, 150), up(7, 0, 100, 150, 300)},
			taken: []bool{true, true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, touchMove, movePtr, touchMove, movePtr, touchUp, release, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				for _, ev := range evs {
					if ev.Kind >= movePtr && ev.Kind <= leave {
						if !ev.Touch {
							t.Errorf("pointer event %v missing Touch: true: %+v", ev.Kind, ev)
						}
						if ev.Kind != leave && ev.Pointer != platform.PointerTouch {
							t.Errorf("pointer event %v missing PointerTouch: %+v", ev.Kind, ev)
						}
					}
				}
				if got := evs[6]; got.Kind != movePtr || got.X != 100 || got.Y != 150 || got.Time != 12.5 || got.TouchTime != 0.0125 {
					t.Errorf("drag move %+v: want x=100 y=150 time=12.5ms touchTime=0.0125s", got)
				}
			},
		},
		{
			name:  "tap",
			msgs:  []msg{down(7, primary, 100, 200, 0), move(7, 102, 201), up(7, 0, 102, 201, 100)},
			taken: []bool{true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, touchMove, movePtr, touchUp, release, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				p := evs[2]
				if p.Button != 0 || p.Clicks != 1 || p.X != 100 || p.Y != 200 || !p.Touch || p.Pointer != platform.PointerTouch {
					t.Errorf("tap's press %+v, want primary once where it landed with Touch: true", p)
				}
				if evs[0].ID != 7 || evs[5].ID != 7 {
					t.Errorf("the finger's IDs %d and %d, want its pointer ID 7", evs[0].ID, evs[5].ID)
				}
			},
		},
		{
			name: "pinch cancels press and zooms",
			msgs: []msg{
				down(7, primary, 100, 200, 0), down(8, inContact, 200, 200, 10),
				move(8, 300, 200), up(8, 0, 300, 200, 100), up(7, 0, 100, 200, 110),
			},
			taken: []bool{true, true, true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, touchDown, release, leave, touchMove, movePtr, zoom, touchUp, touchUp},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				if !evs[4].Canceled || !evs[4].Touch {
					t.Errorf("second finger should cancel active press: %+v", evs[4])
				}
				if evs[8].Kind != zoom || evs[8].Scale != 2 {
					t.Errorf("pinch zoom %+v, want scale=2", evs[8])
				}
			},
		},
		{
			name:  "canceled",
			msgs:  []msg{down(7, primary, 100, 200, 0), up(7, canceled, 100, 200, 50)},
			taken: []bool{true, true},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, touchCancel, release, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				if !evs[4].Canceled || !evs[4].Touch {
					t.Errorf("canceled up %+v, want Canceled: true, Touch: true", evs[4])
				}
			},
		},
		{
			name:  "taken by another window",
			msgs:  []msg{down(7, primary, 100, 200, 0), lost(7), up(7, 0, 100, 200, 50)},
			taken: []bool{true, true, false},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, release, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				if !evs[3].Canceled || !evs[3].Touch {
					t.Errorf("capture lost up %+v, want Canceled: true, Touch: true", evs[3])
				}
			},
		},
		{
			name:  "hover update ignored",
			msgs:  []msg{down(7, primary, 100, 200, 0), hover(7, 120, 220), up(7, 0, 100, 200, 50)},
			taken: []bool{true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, touchUp, release, leave},
		},
		{
			// DefWindowProc's mouse presses there, and the content's
			// StartDrag moves the window; pointerMessage sends the
			// finger itself.
			name:  "on a drag region",
			msgs:  []msg{down(7, primary, 100, 20, 0), move(7, 100, 80), up(7, 0, 100, 80, 50)},
			taken: []bool{false, false, false},
		},
		{
			// A second finger lands on the content while the first moves
			// the window.
			name:  "beside one on a drag region",
			msgs:  []msg{down(7, primary, 100, 20, 0), down(8, inContact, 100, 200, 10), up(8, 0, 100, 200, 60), up(7, 0, 100, 80, 70)},
			taken: []bool{false, true, true, false},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, touchUp, release, leave},
		},
		{
			name:  "new touches cancel stale primary",
			msgs:  []msg{down(7, primary, 100, 200, 0), down(9, primary, 300, 200, 1000), up(9, 0, 300, 200, 1050), up(7, 0, 100, 200, 1060)},
			taken: []bool{true, true, true, false},
			want:  []platform.SurfaceEventKind{touchDown, movePtr, press, release, leave, touchDown, movePtr, press, touchUp, release, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				if !evs[3].Canceled {
					t.Errorf("stale primary should cancel when new primary lands: %+v", evs[3])
				}
			},
		},
	})
}

// TestFingerGestureMessages feeds a surface of an app that did not ask
// for platform.TouchPointers a finger's WM_POINTER messages: its gesture
// turns them into what the mouse and a touchpad do, none marked Touch, as
// before #4189 and as on Linux. A drag scrolls rather than presses, a tap
// clicks and one held half a second right-clicks, two fingers zoom, a
// canceled finger or one another window takes taps nothing, and a finger
// landing on a drag region is left to DefWindowProc (#1712). Every finger
// the gesture takes also comes on its own, by its pointer ID (#1884).
func TestFingerGestureMessages(t *testing.T) {
	const (
		primary  = fingerPrimary
		canceled = fingerCanceled
		ic       = fingerInContact
	)
	type msg = fingerMsg
	down, move, up, lost := fingerDown, fingerMove, fingerUp, fingerLost
	const (
		touchDown   = platform.TouchDown
		touchMove   = platform.TouchMove
		touchUp     = platform.TouchUp
		touchCancel = platform.TouchCancel
		press       = platform.PointerDown
		release     = platform.PointerUp
		scroll      = platform.PointerScroll
		zoom        = platform.PointerZoom
		leave       = platform.PointerLeave
	)
	// clicked checks a tap's press and release: button once at 100, 200,
	// where it landed, by a finger, not marked Touch.
	clicked := func(button int) func(t *testing.T, evs []platform.SurfaceEvent) {
		return func(t *testing.T, evs []platform.SurfaceEvent) {
			for _, ev := range evs {
				if ev.Touch {
					t.Errorf("%v marked Touch: %+v", ev.Kind, ev)
				}
				if ev.Kind != press && ev.Kind != release {
					continue
				}
				if ev.Button != button || ev.X != 100 || ev.Y != 200 || ev.Pointer != platform.PointerTouch {
					t.Errorf("%v %+v, want button %d where the finger landed, 100, 200, by a finger", ev.Kind, ev, button)
				}
				if ev.Kind == press && (ev.Clicks != 1 || ev.Time != 12.5) {
					t.Errorf("press %+v, want one click at the finger's sample time 12.5", ev)
				}
			}
		}
	}
	testFingerCases(t, false, []fingerCase{
		{
			name:  "drag",
			msgs:  []msg{down(7, primary, 100, 200, 0), move(7, 100, 190), move(7, 100, 150), up(7, 0, 100, 150, 300)},
			taken: []bool{true, true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, touchMove, scroll, touchMove, scroll, touchUp, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				// Past the slop, the content follows the finger from
				// where it landed.
				var dy float64
				for _, ev := range evs {
					if ev.Kind == scroll {
						if !ev.Precise || ev.Pointer != platform.PointerTouch || ev.Touch {
							t.Errorf("scroll %+v: not precise, not a finger's, or marked Touch", ev)
						}
						dy += ev.DY
					}
				}
				if dy != 50 {
					t.Errorf("scrolled %v, want 50", dy)
				}
			},
		},
		{
			name:  "tap",
			msgs:  []msg{down(7, primary, 100, 200, 0), move(7, 102, 201), up(7, 0, 102, 201, 100)},
			taken: []bool{true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, touchMove, touchUp, press, release, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				clicked(0)(t, evs)
				if evs[0].ID != 7 || evs[2].ID != 7 {
					t.Errorf("the finger's IDs %d and %d, want its pointer ID 7", evs[0].ID, evs[2].ID)
				}
			},
		},
		{
			name:  "press and hold",
			msgs:  []msg{down(7, primary, 100, 200, 1000), up(7, 0, 100, 200, 1500)},
			taken: []bool{true, true},
			want:  []platform.SurfaceEventKind{touchDown, touchUp, press, release, leave},
			check: clicked(1),
		},
		{
			name:  "held just short",
			msgs:  []msg{down(7, primary, 100, 200, 1000), up(7, 0, 100, 200, 1499)},
			taken: []bool{true, true},
			want:  []platform.SurfaceEventKind{touchDown, touchUp, press, release, leave},
			check: clicked(0),
		},
		{
			name: "pinch",
			msgs: []msg{
				down(7, primary, 100, 200, 0), down(8, ic, 200, 200, 10),
				move(8, 300, 200), up(8, 0, 300, 200, 100), up(7, 0, 100, 200, 110),
			},
			taken: []bool{true, true, true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, touchDown, touchMove, scroll, zoom, touchUp, touchUp, leave},
			check: func(t *testing.T, evs []platform.SurfaceEvent) {
				scale := 1.0
				for _, ev := range evs {
					if ev.Kind == zoom {
						scale *= ev.Scale
					}
				}
				if scale != 2 {
					t.Errorf("zoomed by %v in all, want 2", scale)
				}
			},
		},
		{
			name:  "canceled, then a tap",
			msgs:  []msg{down(7, primary, 100, 200, 0), up(7, canceled, 100, 200, 50), down(8, primary, 100, 200, 1000), up(8, 0, 100, 200, 1050)},
			taken: []bool{true, true, true, true},
			want:  []platform.SurfaceEventKind{touchDown, touchCancel, leave, touchDown, touchUp, press, release, leave},
			check: clicked(0),
		},
		{
			name:  "taken by another window, then a tap",
			msgs:  []msg{down(7, primary, 100, 200, 0), lost(7), up(7, 0, 100, 200, 50), down(8, primary, 100, 200, 1000), up(8, 0, 100, 200, 1050)},
			taken: []bool{true, true, false, true, true},
			want:  []platform.SurfaceEventKind{touchDown, leave, touchDown, touchUp, press, release, leave},
			check: clicked(0),
		},
		{
			// DefWindowProc's mouse presses there, and the content's
			// StartDrag moves the window; pointerMessage sends the
			// finger itself.
			name:  "on a drag region",
			msgs:  []msg{down(7, primary, 100, 20, 0), move(7, 100, 80), up(7, 0, 100, 80, 50)},
			taken: []bool{false, false, false},
		},
		{
			// A second finger lands on the content while the first moves
			// the window.
			name:  "beside one on a drag region",
			msgs:  []msg{down(7, primary, 100, 20, 0), down(8, ic, 100, 200, 10), up(8, 0, 100, 200, 60), up(7, 0, 100, 80, 70)},
			taken: []bool{false, true, true, false},
			want:  []platform.SurfaceEventKind{touchDown, touchUp, press, release, leave},
			check: clicked(0),
		},
		{
			name:  "new touches",
			msgs:  []msg{down(7, primary, 100, 200, 0), down(9, primary, 300, 200, 1000), up(9, 0, 300, 200, 1050), up(7, 0, 100, 200, 1060)},
			taken: []bool{true, true, true, false},
			// The first finger's end went unseen: the second taps alone.
			want: []platform.SurfaceEventKind{touchDown, touchDown, touchUp, press, release, leave},
		},
	})
}

// TestFingerKeepsItsPath turns platform.TouchPointers on and off with a
// finger down: the finger ends in the way it landed in, and the next
// touches take the new one.
func TestFingerKeepsItsPath(t *testing.T) {
	const (
		touchDown = platform.TouchDown
		touchMove = platform.TouchMove
		touchUp   = platform.TouchUp
		movePtr   = platform.PointerMove
		press     = platform.PointerDown
		release   = platform.PointerUp
		scroll    = platform.PointerScroll
		leave     = platform.PointerLeave
	)
	for _, c := range []struct {
		name     string
		pointers bool
		want     []platform.SurfaceEventKind
		touch    bool // the pointer events marked Touch
	}{
		{"gesture, then pointers", false, []platform.SurfaceEventKind{touchDown, touchMove, scroll, touchUp, leave}, false},
		{"pointers, then gesture", true, []platform.SurfaceEventKind{touchDown, movePtr, press, touchMove, movePtr, touchUp, release, leave}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			touchPointers(t, c.pointers)
			s, h := fingerSurface()
			sendFingers(t, s, []fingerMsg{fingerDown(7, fingerPrimary, 100, 200, 0)}, []bool{true})
			platform.TouchPointers = !c.pointers
			sendFingers(t, s, []fingerMsg{fingerMove(7, 100, 150), fingerUp(7, 0, 100, 150, 100)}, []bool{true, true})
			if kinds := kindsOf(h.events); !slices.Equal(kinds, c.want) {
				t.Fatalf("sent %v, want %v", kinds, c.want)
			}
			for _, ev := range h.events {
				if ev.Kind >= movePtr && ev.Kind <= leave && ev.Touch != c.touch {
					t.Errorf("%v %+v: Touch %v, want %v", ev.Kind, ev, ev.Touch, c.touch)
				}
			}
			// The next touches take the way set now.
			h.events = nil
			sendFingers(t, s, []fingerMsg{fingerDown(9, fingerPrimary, 100, 200, 1000)}, []bool{true})
			if got := slices.Contains(kindsOf(h.events), press); got != !c.pointers {
				t.Errorf("the next finger pressed as it landed: %v, want %v (%v)", got, !c.pointers, kindsOf(h.events))
			}
		})
	}
}

// TestFingerRawTouches checks that OnTouch's fingers, the raw TouchDown,
// TouchMove, TouchUp and TouchCancel of each, come alike whether the
// app asked for platform.TouchPointers or not.
func TestFingerRawTouches(t *testing.T) {
	for _, c := range []struct {
		name string
		msgs []fingerMsg
		want []platform.SurfaceEventKind
	}{
		{"drag", []fingerMsg{fingerDown(7, fingerPrimary, 100, 200, 0), fingerMove(7, 100, 150), fingerUp(7, 0, 100, 150, 300)}, []platform.SurfaceEventKind{platform.TouchDown, platform.TouchMove, platform.TouchUp}},
		{"pinch", []fingerMsg{fingerDown(7, fingerPrimary, 100, 200, 0), fingerDown(8, fingerInContact, 200, 200, 10), fingerMove(8, 300, 200), fingerUp(8, 0, 300, 200, 100), fingerUp(7, 0, 100, 200, 110)}, []platform.SurfaceEventKind{platform.TouchDown, platform.TouchDown, platform.TouchMove, platform.TouchUp, platform.TouchUp}},
		{"canceled", []fingerMsg{fingerDown(7, fingerPrimary, 100, 200, 0), fingerUp(7, fingerCanceled, 100, 200, 50)}, []platform.SurfaceEventKind{platform.TouchDown, platform.TouchCancel}},
		{"taken by another window", []fingerMsg{fingerDown(7, fingerPrimary, 100, 200, 0), fingerLost(7), fingerUp(7, 0, 100, 200, 50)}, []platform.SurfaceEventKind{platform.TouchDown}},
	} {
		t.Run(c.name, func(t *testing.T) {
			type finger struct {
				kind                          platform.SurfaceEventKind
				id                            uint64
				x, y, pressure, width, height float64
				mods                          platform.Modifiers
			}
			var raw [2][]finger
			for i, pointers := range []bool{false, true} {
				touchPointers(t, pointers)
				s, h := fingerSurface()
				sendFingers(t, s, c.msgs, nil)
				for _, ev := range h.events {
					if ev.Kind >= platform.TouchDown && ev.Kind <= platform.TouchCancel {
						raw[i] = append(raw[i], finger{ev.Kind, ev.ID, ev.X, ev.Y, ev.Pressure, ev.Width, ev.Height, ev.Mods})
					}
				}
			}
			var kinds []platform.SurfaceEventKind
			for _, f := range raw[0] {
				kinds = append(kinds, f.kind)
			}
			if !slices.Equal(kinds, c.want) {
				t.Errorf("sent %v, want %v", kinds, c.want)
			}
			if !slices.Equal(raw[0], raw[1]) {
				t.Errorf("fingers without TouchPointers %+v, with it %+v", raw[0], raw[1])
			}
		})
	}
}
