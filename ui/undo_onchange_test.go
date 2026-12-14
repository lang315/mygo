package ui

import "testing"

// Undo and redo change the text as the user does: OnChange runs, as its doc
// says, so that what keeps the value of a widget hears of it.
func TestUndoAndRedoRunOnChange(t *testing.T) {
	for _, multi := range []bool{false, true} {
		text := NewSignal("")
		edits := 0
		tt := NewTester(func() {
			if multi {
				TextArea(text).Label("f").OnChange(func() { edits++ })
			} else {
				TextInput(text).Label("f").OnChange(func() { edits++ })
			}
		}, 300, 200)
		if err := tt.Focus("f"); err != nil {
			t.Fatal(err)
		}
		tt.Type("ab")
		edits = 0
		tt.Key(Cmd, KeyZ)
		if text.Peek() != "" || edits != 1 {
			t.Fatalf("multi %v: after undo %q, OnChange ran %d times, want once", multi, text.Peek(), edits)
		}
		tt.Key(Cmd|Shift, KeyZ)
		if text.Peek() != "ab" || edits != 2 {
			t.Fatalf("multi %v: after redo %q, OnChange ran %d times in all, want twice", multi, text.Peek(), edits)
		}
	}
}
