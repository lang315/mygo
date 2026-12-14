package ui

import (
	"slices"
	"testing"
)

// WatchFocus and OnFocus both hear the focus, whichever the element got
// first: neither replaces the other.
func TestWatchFocusBesideOnFocus(t *testing.T) {
	for _, watchFirst := range []bool{false, true} {
		var own, watched []bool
		tt := NewTester(func() {
			a := TextInput(NewSignal("")).Label("a")
			watch := func() { a.WatchFocus(func(on bool) { watched = append(watched, on) }) }
			if watchFirst {
				watch()
			}
			a.OnFocus(func(on bool) { own = append(own, on) })
			if !watchFirst {
				watch()
			}
			TextInput(NewSignal("")).Label("b")
		}, 300, 200)
		tt.Frame()
		if err := tt.Focus("a"); err != nil {
			t.Fatal(err)
		}
		if err := tt.Focus("b"); err != nil {
			t.Fatal(err)
		}
		want := []bool{true, false}
		if !slices.Equal(own, want) || !slices.Equal(watched, want) {
			t.Errorf("WatchFocus first %v: OnFocus heard %v, WatchFocus %v; want both %v", watchFirst, own, watched, want)
		}
		tt.Close()
	}
}
