package ui

import "time"

// toastFade is how long a toast takes to fade in, and out.
const toastFade = 200 * time.Millisecond

// Fade returns how opaque the toast is, for toast (ToastViewportBase) to give
// its Root: from 0 to 1 over its first 200 ms and back to 0 over its last, and
// 1 while its time is stopped, as with the pointer or the focus in the
// toasts.
//
//	t.Root.Style(s.Opacity(t.Fade()))
//
// style.Enter fades in alike, but style.Exit only once the toast is closed.
func (t ToastParts) Fade() func() float32 {
	ts, en := t.ts, t.en
	e := ts.c.e
	made, v := e.clock(), NewSignal(float32(0))
	var wake func()
	// step sets v as it is at now, and reports whether it moves.
	step := func(now time.Time) bool {
		if wake != nil {
			wake()
			wake = nil
		}
		at, moves := float32(1), false
		left := en.left
		if en.cancel != nil {
			left -= now.Sub(en.since)
		}
		switch age := now.Sub(made); {
		case ts.paused:
		case age < toastFade:
			at, moves = float32(age)/float32(toastFade), true
		case en.left < 0: // it shows until closed
		case left <= toastFade:
			at, moves = float32(max(left, 0))/float32(toastFade), true
		default:
			wake = e.schedule(left-toastFade, en.timed)
		}
		v.Set(at)
		return moves
	}
	loop := OnFrame(func(f Frame) bool { return step(f.Now) })
	en.timed = loop.Start
	OnCleanup(func() {
		en.timed = nil
		if wake != nil {
			wake()
		}
	})
	return v.Get
}
