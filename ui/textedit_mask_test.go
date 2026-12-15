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

// Every way the user edits reaches OnEdit: a selection deleted with
// Backspace or Delete, cut, a paste over it, and an input method's
// composition through the platform's client, which keeps the selection
// for its commit.
func TestTextInputOnEditSeesEveryEdit(t *testing.T) {
	value := NewSignal("")
	var edits []TextEdit
	tt := NewTester(func() {
		in := TextInput(value)
		in.Label("field").Style(style.Width(250))
		in.OnEdit(func(e TextEdit) (string, int, bool) {
			edits = append(edits, e)
			if e.Insert == "" && e.Start != e.End {
				return e.Text, e.Caret, true // deletions refused
			}
			r := []rune(e.Text)
			return string(r[:e.Start]) + strings.ToUpper(e.Insert) + string(r[e.End:]), e.Start + len([]rune(e.Insert)), true
		})
	}, 300, 200)
	tt.Focus("field")
	tt.Type("abcd")
	selectB := func() {
		tt.Key(Cmd, KeyA)
		tt.Key(0, KeyLeft)
		tt.Key(0, KeyRight)
		tt.Key(Shift, KeyRight)
	}
	for _, del := range []struct {
		name string
		mods Modifiers
		key  Key
	}{{"Backspace", 0, KeyBackspace}, {"Delete", 0, KeyDelete}, {"cut", Cmd, KeyX}} {
		selectB()
		n := len(edits)
		tt.Key(del.mods, del.key)
		if value.Peek() != "ABCD" || len(edits) != n+1 {
			t.Fatalf("%s of the selection: %q, %d edits seen, want ABCD and %d", del.name, value.Peek(), len(edits), n+1)
		}
		if e := edits[n]; e.Start != 1 || e.End != 2 || e.Insert != "" {
			t.Fatalf("%s: OnEdit saw %+v", del.name, e)
		}
	}
	selectB()
	tt.SetClipboard("xy")
	tt.Key(Cmd, KeyV)
	if value.Peek() != "AXYCD" {
		t.Fatalf("a paste over the selection: %q", value.Peek())
	}
	selectB()
	c := tt.TextInputState().Client
	n := len(edits)
	c.SetMarkedText(nil, "e", TextInputRange{Start: 1, End: 1})
	tt.Frame()
	if value.Peek() != "AXYCD" || len(edits) != n {
		t.Fatalf("marking text over the selection: %q, edits %+v", value.Peek(), edits[n:])
	}
	c.ReplaceText(nil, "é")
	tt.Frame()
	if value.Peek() != "AÉYCD" {
		t.Fatalf("the commit over the selection: %q", value.Peek())
	}
}
