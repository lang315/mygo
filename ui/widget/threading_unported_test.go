//go:build widget_unported

package widget

import (
	"testing"
)

func TestAPanicInBindSetIsReported(t *testing.T) {
	got := reports(t)
	tb := Bind(TextBox(), func() string { return "" }, func(string) { panic("set") })
	tt := tester(t, tb)
	typeInto(t, tt, 1, "x")
	if r := received(t, got); r.v != "set" {
		t.Fatalf("reported %v", r.v)
	}
}

// A callback that runs under the package lock and panics must not leave it
// held: the next frame and every setter would wait for it for ever.
func TestAPanicUnderTheLockLeavesItFree(t *testing.T) {
	for name, trigger := range map[string]func(){
		"UpdateRow's fn": func() {
			src := NewRowSource(func(r *pubRow) int { return r.k }).SetRows([]pubRow{{k: 1}})
			src.UpdateRow(1, func(r *pubRow) { *r.p = 1 }) // p is nil
		},
		"a RowSource's key func": func() {
			NewRowSource(func(r *pubRow) int {
				if r.k < 0 {
					panic("bad key")
				}
				return r.k
			}).AddRows([]pubRow{{k: -1}})
		},
		"a control's change":   func() { Label("x").change(func() { panic("in change") }) },
		"a form's change":      func() { NewForm("t", 10, 10).change(func() { panic("in change") }) },
		"the package's change": func() { change(func() { panic("in change") }) },
	} {
		func() {
			defer func() { recover() }()
			trigger()
		}()
		t.Run(name, func(t *testing.T) { unlocked(t) })
	}
}

// After such a panic, a setter still redraws its window.
func TestASetterStillRedrawsAfterAPanicUnderTheLock(t *testing.T) {
	got := reports(t)
	l := Label("x")
	_, w := showFrame(t, l)
	src := NewRowSource(func(r *pubRow) int { return r.k }).SetRows([]pubRow{{k: 1}})
	Post(func() { src.UpdateRow(1, func(r *pubRow) { *r.p = 1 }) })
	received(t, got)
	redrawn := recordInvalidations(t)
	l.SetText("after") // would hang on the lock
	wantRedrawn(t, redrawn(), w)
}
