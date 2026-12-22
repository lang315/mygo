package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// ListAll lists the suggestions for Down in the empty input alone, Up starts
// from the first, and the list is as wide as the field; AddTogether tells of
// the tokens of one text once. Without them, a TokenField does neither.
func TestTokenFieldListAll(t *testing.T) {
	for _, all := range []bool{false, true} {
		tags, runs := strings_(nil), 0
		tt := NewTester(func() {
			f := TokenField(tags, []string{"alpha", "beta", "gamma"}).Label("Tags")
			if all {
				f.ListAll().AddTogether()
			}
			f.Style(style.Width(360)).OnChange(func() { runs++ })
		}, 500, 400)
		tt.Click("Tags")
		shown := func(step string, want ...string) {
			t.Helper()
			var got []string
			for _, o := range []string{"alpha", "beta", "gamma"} {
				if tt.HasText(o) {
					got = append(got, o)
				}
			}
			if !all {
				want = nil
			}
			if !slices.Equal(got, want) {
				t.Errorf("ListAll %v, %s: the list shows %q, want %q", all, step, got, want)
			}
		}
		shown("clicked")
		tt.Key(0, KeyUp)
		shown("Up")
		tt.Key(0, KeyDown)
		shown("Down", "alpha", "beta", "gamma")
		tt.Key(0, KeyEscape)
		shown("Escape")
		tt.Type("a")
		tt.Key(0, KeyEscape)
		tt.Key(0, KeyDown)
		shown("Down with a text")
		tt.Key(0, KeyBackspace)
		tt.Type("new")
		tt.Key(0, KeyEnter)
		shown("Enter")
		runs = 0
		tt.Type("x,y,")
		shown("commas")
		if want := map[bool]int{false: 2, true: 1}[all]; runs != want {
			t.Errorf("AddTogether %v: OnChange ran %d times for x,y, want %d", all, runs, want)
		}
		if got := tags.Peek(); !slices.Equal(got, []string{"new", "x", "y"}) {
			t.Fatalf("ListAll %v: tokens %q", all, got)
		}
		tt.Type("a")
		for _, n := range tt.accessTree().Nodes {
			if want := map[bool]float64{false: 160, true: 360}[all]; n.Role == platform.RoleList && n.Bounds.W != want {
				t.Errorf("ListAll %v: the list is %v wide, want %v", all, n.Bounds.W, want)
			}
		}
		tt.Key(0, KeyUp)
		tt.Key(0, KeyEnter)
		if got, want := tags.Peek()[3], map[bool]string{false: "gamma", true: "alpha"}[all]; got != want {
			t.Errorf("ListAll %v: Up and Enter chose %q, want %q", all, got, want)
		}
	}
}
