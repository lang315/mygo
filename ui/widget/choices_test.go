//go:build widget_unported

package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSpinTypedValue(t *testing.T) {
	s := NumericUpDown(0, 100, 1).SetValue(5)
	tt := tester(t, s)
	focus(tt, 1)
	tt.Key(0, ui.KeyEnd)
	tt.Type("0")
	tt.Frame()
	if s.Int() != 50 || s.Value() != 50 {
		t.Fatalf("Value %v Int %d, want 50", s.Value(), s.Int())
	}
}

// Focus gives a spin's text field the keyboard, as InputInt does: typing
// goes in, and OnFocusOut waits for the focus to leave the field.
func TestSpinFocus(t *testing.T) {
	left := make(chan struct{}, 1)
	s := NumericUpDown(0, 100, 1).SetValue(5)
	s.OnFocusOut(func() { left <- struct{}{} })
	tt := tester(t, VBox(0).Add(s, TextBox()))
	s.Focus()
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Type("0")
	tt.Frame()
	if s.Int() != 50 {
		t.Fatalf("typed 0 after 5 in the focused spin: %v", s.Value())
	}
	select {
	case <-left:
		t.Fatal("OnFocusOut ran while the spin's field had the focus")
	default:
	}
	focus(tt, 1) // the arrows are no stops of Tab: to the text box
	received(t, left)
}

func TestRangeSpinValues(t *testing.T) {
	r := RangeSpin(0, 10, 0, 100, 1, "to", "seconds").SetValues(2, 30)
	tt := tester(t, r)
	for _, s := range []string{"to", "seconds"} {
		if !tt.HasText(s) {
			t.Errorf("no %q in %q", s, tt.Texts())
		}
	}
	if lo, hi := r.Ints(); lo != 2 || hi != 30 {
		t.Fatalf("Ints %d %d", lo, hi)
	}
}

func TestTagSelect(t *testing.T) {
	g := TagSelect(Option{"a", "Alpha"}, Option{"b", "Beta"})
	tt := tester(t, g)
	click(t, tt, "Beta")
	if got := g.Values(); !slices.Equal(got, []string{"b"}) {
		t.Fatalf("Values %v", got)
	}
}

func TestProgressAndSpinner(t *testing.T) {
	p := ProgressBar().SetFraction(0.5).SetText("Half")
	s := Spinner()
	tt := tester(t, VBox(0).Add(p, s))
	if !tt.HasText("Half") {
		t.Fatalf("texts %q", tt.Texts())
	}
	s.Start()
	tt.Frame()
	s.Stop()
	tt.Frame()
}
