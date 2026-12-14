//go:build widget_unported

package widget

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
)

// source is a value a control is bound to, guarded as an app's config is,
// with the values set recorded in order.
type source[T comparable] struct {
	mu   sync.Mutex
	v    T
	sets []T
}

func TestBindNumericUpDown(t *testing.T) {
	src := newSource(5.0)
	n := Bind(NumericUpDown(0, 100, 1), src.get, src.set)
	if n.Value() != 5 {
		t.Fatalf("Value %v", n.Value())
	}
	tt := tester(t, n)
	focus(tt, 1)
	tt.Key(0, ui.KeyEnd)
	tt.Type("0")
	tt.Frame()
	if v := only(t, src); v != 50 {
		t.Fatalf("set got %v, want 50", v)
	}
}

// The source's value is clamped to the range as the control takes it, and
// the clamped value is not written back.
func TestBindNumericUpDownClampsWithoutWritingBack(t *testing.T) {
	src := newSource(500.0)
	n := Bind(NumericUpDown(0, 100, 1), src.get, src.set)
	tt := tester(t, n)
	tt.Frame()
	if n.Value() != 100 {
		t.Fatalf("Value %v, want 100", n.Value())
	}
	if got := src.calls(); len(got) != 0 || src.get() != 500 {
		t.Fatalf("source %v, set calls %v: a clamp must not be written back", src.get(), got)
	}
}

func TestBindIntNumericUpDown(t *testing.T) {
	src := newSource(7)
	n := BindInt(NumericUpDown(0, 100, 1), src.get, src.set)
	if n.Int() != 7 {
		t.Fatalf("Int %d", n.Int())
	}
	tt := tester(t, n)
	focus(tt, 1)
	tt.Key(0, ui.KeyEnd)
	tt.Type("2")
	tt.Frame()
	if v := only(t, src); v != 72 {
		t.Fatalf("set got %d, want 72", v)
	}
	src.change(9)
	Reload(n)
	if n.Int() != 9 {
		t.Fatalf("Int %d after Reload", n.Int())
	}
}

func TestBindRange(t *testing.T) {
	src := newSource([2]float64{2, 8})
	var o order
	r := RangeSpin(0, 10, 0, 10, 1, "to", "").OnChange(func() { o.note("OnChange") })
	BindRange(r, func() (lo, hi float64) { v := src.get(); return v[0], v[1] },
		func(lo, hi float64) { o.note("set"); src.set([2]float64{lo, hi}) })
	if lo, hi := r.Values(); lo != 2 || hi != 8 {
		t.Fatalf("values %v, %v, want the source's 2, 8", lo, hi)
	}
	tt := tester(t, r)
	clickNode(t, tt, "maximum Increase")
	if v := only(t, src); v != [2]float64{2, 9} {
		t.Fatalf("set got %v, want [2 9]", v)
	}
	o.want(t, "OnChange", "set")
	r.SetValues(3, 4)
	tt.Frame()
	src.change([2]float64{5, 60}) // the high one is clamped to 10, not written back
	Reload(r)
	tt.Frame()
	if lo, hi := r.Values(); lo != 5 || hi != 10 || len(src.calls()) != 1 {
		t.Fatalf("values %v, %v after Reload, set calls %v: SetValues and Reload must not call set", lo, hi, src.calls())
	}
}

// The value set gets is taken as the user commits it: OnChange's setter
// is not what the source gets.
func TestBindRangeTakesTheValueAsCommitted(t *testing.T) {
	src := newSource([2]float64{2, 8})
	var r *RangeSpinWidget
	r = RangeSpin(0, 10, 0, 10, 1, "to", "").OnChange(func() { r.SetValues(0, 0) })
	BindRange(r, func() (lo, hi float64) { v := src.get(); return v[0], v[1] },
		func(lo, hi float64) { src.set([2]float64{lo, hi}) })
	tt := tester(t, r)
	clickNode(t, tt, "minimum Increase")
	if v := only(t, src); v != [2]float64{3, 8} {
		t.Fatalf("set got %v, want the user's [3 8]", v)
	}
}
