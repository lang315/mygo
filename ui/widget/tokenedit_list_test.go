package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The list shows for what is typed, or when Down asks for it in the empty
// input: never by itself once the input empties, which would hide the form
// after each token.
func TestTokenEditListOpensOnlyWhenAsked(t *testing.T) {
	for _, c := range []struct {
		name   string
		do     func(tt *Tester)
		tokens []string
		want   []string
	}{
		{"typed", func(tt *Tester) { tt.Tester.Type("al") }, nil, []string{"alpha"}},
		{"Enter adds", func(tt *Tester) { tt.Tester.Type("new"); tt.Tester.Key(0, ui.KeyEnter) }, []string{"new"}, nil},
		{"a comma adds", func(tt *Tester) { tt.Tester.Type("new,") }, []string{"new"}, nil},
		{"a pick adds", func(tt *Tester) {
			tt.Tester.Type("al")
			tt.Tester.Key(0, ui.KeyDown)
			tt.Tester.Key(0, ui.KeyEnter)
		}, []string{"alpha"}, nil},
		{"the text is erased", func(tt *Tester) { tt.Tester.Type("a"); tt.Tester.Key(0, ui.KeyBackspace) }, nil, nil},
		{"a click", func(tt *Tester) { tt.Tester.ClickAt(tokenInput(t, tt).Bounds().Center()) }, nil, nil},
		{"Up", func(tt *Tester) { tt.Tester.Key(0, ui.KeyUp) }, nil, nil},
		{"Up twice, Enter", func(tt *Tester) {
			tt.Tester.Key(0, ui.KeyUp)
			tt.Tester.Key(0, ui.KeyUp)
			tt.Tester.Key(0, ui.KeyEnter)
		}, nil, nil},
		{"Down", func(tt *Tester) { tt.Tester.Key(0, ui.KeyDown) }, nil, []string{"alpha", "beta", "gamma"}},
		{"Down after a token", func(tt *Tester) {
			tt.Tester.Type("alpha")
			tt.Tester.Key(0, ui.KeyEnter)
			tt.Tester.Key(0, ui.KeyDown)
		}, []string{"alpha"}, []string{"beta", "gamma"}},
		{"Down, then typing filters", func(tt *Tester) { tt.Tester.Key(0, ui.KeyDown); tt.Tester.Type("be") }, nil, []string{"beta"}},
		{"Down, typed and erased", func(tt *Tester) {
			tt.Tester.Key(0, ui.KeyDown)
			tt.Tester.Type("b")
			tt.Tester.Key(0, ui.KeyBackspace)
		}, nil, nil},
		{"Down, Escape", func(tt *Tester) { tt.Tester.Key(0, ui.KeyDown); tt.Tester.Key(0, ui.KeyEscape) }, nil, nil},
		{"Down, Escape, a click", func(tt *Tester) {
			tt.Tester.Key(0, ui.KeyDown)
			tt.Tester.Key(0, ui.KeyEscape)
			tt.Tester.ClickAt(tokenInput(t, tt).Bounds().Center())
		}, nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			te := TokenEdit("alpha", "beta", "gamma")
			tt := NewTester(t, te, 400, 300)
			tokenInput(t, tt).Focus()
			c.do(tt)
			tt.Settle()
			wantTokens(t, te, c.tokens...)
			if got := listed(tt); !slices.Equal(got, c.want) {
				t.Errorf("the list shows %q, want %q", got, c.want)
			}
		})
	}
}

// Up in the list of what was typed goes to its first suggestion, as Down.
func TestTokenEditUpAfterTyping(t *testing.T) {
	te := TokenEdit("alpha", "beta", "gamma")
	tt := NewTester(t, te, 400, 300)
	tokenInput(t, tt).Type("a")
	tt.Tester.Key(0, ui.KeyUp)
	tt.Tester.Key(0, ui.KeyEnter)
	tt.Settle()
	wantTokens(t, te, "alpha")
}

// The list is as wide as the field, as a combo box's.
func TestTokenEditListIsAsWideAsTheField(t *testing.T) {
	te := TokenEdit("alpha")
	tt := NewTester(t, HBox(0).Add(Label("To")).Pack(te, true, true), 360, 300)
	field := tokenInput(t, tt).Bounds()
	tokenInput(t, tt).Type("al")
	if b := tt.Find(ByRole(ui.RoleList)).Bounds(); b.W < field.W || b.X > field.X || b.W > field.W+10 {
		t.Errorf("the list is at %v under an input at %v, want it as wide as the field", b, field)
	}
}

// Tokens typed or pasted in one go are one change, to OnChange and the binding.
func TestTokenEditCommasChangeOnce(t *testing.T) {
	for _, paste := range []bool{false, true} {
		fn, n := counted()
		var bound [][]string
		te := BindTokens(TokenEdit().OnChange(fn), func() []string { return nil }, func(v []string) { bound = append(bound, v) })
		tt := NewTester(t, te, 400, 300)
		tokenInput(t, tt).Focus()
		if paste {
			tt.Tester.SetClipboard("beta,gamma,de")
			tt.Tester.Command("paste")
		} else {
			tt.Tester.Type("beta,gamma,de")
		}
		tt.Settle()
		wantTokens(t, te, "beta", "gamma")
		wantRuns(t, n, 1)
		if len(bound) != 1 || !slices.Equal(bound[0], []string{"beta", "gamma"}) {
			t.Errorf("paste %v: the binding got %q, want [beta gamma] once", paste, bound)
		}
		if v := tokenInput(t, tt).Value(); v != "de" {
			t.Errorf("paste %v: the input is left with %q, want de", paste, v)
		}
	}
}

// Enter is the field's, with nothing typed too: a second Enter after a token
// does not click the form's accept button.
func TestTokenEditKeepsEnterFromTheForm(t *testing.T) {
	fn, n := counted()
	ok := Button("OK").OnClick(fn)
	te := TokenEdit()
	d := NewDialog(nil, "D", "", 300, 200, VBox(8).Add(te, ok))
	d.SetAcceptButton(ok)
	tt := TestDialog(t, d)
	go d.Run()
	tt.Settle()
	tokenInput(t, tt.Tester).Type("a")
	tt.Key(0, ui.KeyEnter)
	tt.Settle()
	tt.Key(0, ui.KeyEnter)
	tt.Settle()
	wantTokens(t, te, "a")
	wantRuns(t, n, 0)
}
