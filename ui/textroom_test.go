package ui

import "testing"

// TestMaxLengthCutsAtAGraphemesEnd: an accent written as a rune of its
// own goes with its letter, which one unit of room does not take.
func TestMaxLengthCutsAtAGraphemesEnd(t *testing.T) {
	v := NewSignal("")
	tt := NewTester(func() { TextInput(v).MaxLength(5).Label("field") }, 400, 100)
	tt.Focus("field")
	tt.Type("abcd")
	tt.SetClipboard("é")
	tt.Command("paste")
	if v.Peek() != "abcd" {
		t.Errorf("pasted %q, want the accent kept with its letter", v.Peek())
	}
}

// TestMaxRunesCutsAMarkedText counts runes, an emoji one, and cuts a
// composition through the text client to the room left as it shows,
// as it commits; MaxLength after it counts UTF-16 units again.
func TestMaxRunesCutsAMarkedText(t *testing.T) {
	v := NewSignal("")
	tt := NewTester(func() { TextInput(v).MaxRunes(5).Label("field") }, 400, 100)
	tt.Focus("field")
	tt.Type("a😀c")
	c := tt.TextInputState().Client
	if c == nil {
		t.Fatal("no text input client")
	}
	c.SetMarkedText(nil, "việt", TextInputRange{Start: 4, End: 4})
	r, ok := c.MarkedRange()
	if s, _ := c.TextForRange(r); !ok || s != "vi" {
		t.Errorf("marked %q, want vi", s)
	}
	c.ReplaceText(nil, "việt")
	tt.Frame()
	if v.Peek() != "a😀cvi" {
		t.Errorf("committed %q, want a😀cvi", v.Peek())
	}
	v = NewSignal("")
	tt = NewTester(func() { TextInput(v).MaxRunes(5).MaxLength(2).Label("field") }, 400, 100)
	tt.Focus("field")
	tt.Type("😀x")
	if v.Peek() != "😀" {
		t.Errorf("typed %q under MaxLength, want 😀 alone", v.Peek())
	}
}
