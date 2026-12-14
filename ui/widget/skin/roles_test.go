package skin

import (
	"testing"

	"github.com/egoist/mygo/ui/widget"
)

// roleSentinel is Calm with roles of text no plain theme or Calm has.
func roleSentinel() *Skin {
	l, d := Calm.Tokens(false), Calm.Tokens(true)
	for _, tk := range []*Tokens{&l, &d} {
		tk.Label = Type{Size: 11.5, Weight: 800}
		tk.Caption = Type{Size: 9.5, Weight: 400}
		tk.Heading = Type{Size: 17.5, Weight: 700}
		tk.Title = Type{Size: 23.5, Weight: 700}
	}
	return New("Roles", l, d)
}

// near says whether the inspector's size, to one decimal, is want.
func near(got, want float32) bool { return got-want < 0.06 && want-got < 0.06 }

type roleRow struct{ ID, Name string }

// roleCase is a control whose text takes a role: what shows it, and the
// text to inspect.
type roleCase struct {
	name, text string
	show       func(t *testing.T) *widget.Tester
}
