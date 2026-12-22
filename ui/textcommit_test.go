package ui

import "testing"

// CommitCompositions has a text keep what was composed in it as the focus goes,
// one step of its history, where it is dropped without it
// (TestTextInputComposition); one that the user may not change keeps its own.
func TestCommitCompositions(t *testing.T) {
	for _, multi := range []bool{false, true} {
		v, readOnly := NewSignal("ab"), NewSignal(false)
		changes := 0
		tt := NewTester(func() {
			Current().CommitCompositions()
			if multi {
				TextArea(v).ReadOnly(readOnly).OnChange(func() { changes++ }).Label("name")
			} else {
				TextInput(v).ReadOnly(readOnly).OnChange(func() { changes++ }).Label("name")
			}
			Button("elsewhere")
		}, 400, 300)
		if err := tt.Focus("name"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, KeyEnd)
		tt.Compose("tiế", 3)
		tt.Frame()
		if err := tt.Focus("elsewhere"); err != nil {
			t.Fatal(err)
		}
		if v.Peek() != "abtiế" || changes != 1 {
			t.Errorf("multi %v: after the focus went: %q, %d changes, want abtiế, 1", multi, v.Peek(), changes)
		}
		tt.Focus("name")
		tt.Key(Cmd, KeyZ)
		if v.Peek() != "ab" {
			t.Errorf("multi %v: undone to %q, want ab", multi, v.Peek())
		}
	}
}
