package reactive

import "testing"

func TestReads(t *testing.T) {
	root := NewRoot()
	defer root.Dispose()
	root.Run(func() {
		s := NewSignal(1)
		m := NewMemo(func() int { return s.Get() * 2 })
		if Reads(func() { _ = 1 + 1 }) {
			t.Error("a function reading nothing reads")
		}
		if !Reads(func() { s.Get() }) || !Reads(func() { m.Get() }) {
			t.Error("a function reading a signal, or a memo, reads nothing")
		}
		if Reads(func() { s.Peek(); Untrack(func() int { return s.Get() }) }) {
			t.Error("untracked reads count")
		}
		if !Reads(func() { panic("not ready") }) {
			t.Error("a panic is no read")
		}
		if !Reads(func() { NewEffect(func() {}) }) || Reads(func() {}) {
			t.Error("making something is no read, or the probe kept it")
		}
		// Nothing follows what it read: a write runs nothing, and an
		// effect made after reads as before.
		runs := 0
		NewEffect(func() { s.Get(); runs++ })
		Reads(func() { s.Get(); s.Set(5) })
		s.Set(7)
		if runs != 3 || probe.deps != nil || probe.subs != nil {
			t.Errorf("the effect ran %d times, want 3; the probe has deps %v", runs, probe.deps)
		}
	})
}
