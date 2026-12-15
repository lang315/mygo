package ui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

// OnEdit rewrites the user's edits, a text it leaves as it was refuses the
// edit, CaretLimit holds the caret, and a composition over a selection
// leaves the selection to its commit.
func TestTextInputOnEditAndCaretLimit(t *testing.T) {
	value := NewSignal("")
	var edits []TextEdit
	changes := 0
	tt := NewTester(func() {
		in := TextInput(value)
		in.Label("field").Style(style.Width(250))
		in.OnEdit(func(e TextEdit) (string, int, bool) {
			edits = append(edits, e)
			if strings.ContainsAny(e.Insert, "0123456789") {
				return e.Text, e.Caret, true // refused
			}
			r := []rune(e.Text)
			out := string(r[:e.Start]) + strings.ToUpper(e.Insert) + string(r[e.End:])
			return out, e.Start + len([]rune(e.Insert)), true
		}).
			CaretLimit(func(text string) int { return max(len([]rune(text))-1, 0) }).
			OnChange(func() { changes++ })
	}, 300, 200)
	tt.Focus("field")
	ed := editOf(t, tt, "field")
	tt.Type("abc")
	if value.Peek() != "ABC" || changes == 0 {
		t.Fatalf("typed abc: %q (%d changes)", value.Peek(), changes)
	}
	n := changes
	tt.Type("1")
	if value.Peek() != "ABC" || changes != n {
		t.Fatalf("a refused edit: %q (%d changes, want %d)", value.Peek(), changes, n)
	}
	tt.Key(0, KeyLeft)
	tt.Key(0, KeyEnd)
	if ed.caret != 2 {
		t.Fatalf("End went to %d, want the limit 2", ed.caret)
	}
	tt.Key(0, KeyLeft)
	tt.Key(Shift, KeyRight) // B selected
	tt.Compose("1", 1)
	if value.Peek() != "ABC" {
		t.Fatalf("composing over the selection: %q", value.Peek())
	}
	tt.Type("1")
	if value.Peek() != "ABC" {
		t.Fatalf("a refused commit over the selection: %q", value.Peek())
	}
	if e := edits[len(edits)-1]; e.Start != 1 || e.End != 2 || e.Insert != "1" {
		t.Fatalf("the commit's edit %+v, want 1..2 by 1", e)
	}
}
