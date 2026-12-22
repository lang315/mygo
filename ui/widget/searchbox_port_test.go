package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A SearchBox moved to another box keeps its text, its caret, the focus and
// the history of edits, as a TextBox does (TestATextBoxSurvivesMoves).
func TestASearchBoxSurvivesMoves(t *testing.T) {
	for _, hasFocus := range []bool{true, false} {
		t.Run(map[bool]string{true: "focused", false: "not focused"}[hasFocus], func(t *testing.T) {
			s := SearchBox().SetText("hello").SetAccessibleName("find")
			from, to := VBox(0).Add(Label("first"), s), HBox(0).Add(Button("other"))
			tt := tester(t, VBox(0).Add(from, to))
			if err := tt.Focus("find"); err != nil {
				t.Fatal(err)
			}
			tt.Key(ui.Cmd, ui.KeyA)
			tt.Key(0, ui.KeyLeft) // the caret at the start
			tt.Type("X")
			if !hasFocus {
				if err := tt.Focus("other"); err != nil {
					t.Fatal(err)
				}
			}
			for _, move := range []func(){
				func() { from.Remove(s); to.Add(s) },
				func() { to.Remove(s); tt.Frame(); from.Add(s) },
			} {
				move()
				tt.Frame()
				tt.Frame()
				if hasFocus {
					if got := focused(tt); got != "find" {
						t.Fatalf("focus on %q, want find", got)
					}
				}
			}
			if !hasFocus {
				if err := tt.Focus("find"); err != nil {
					t.Fatal(err)
				}
			}
			tt.Type("Y")
			if got := s.Text(); got != "XYhello" {
				t.Errorf("typing went on as %q, want XYhello", got)
			}
			if hasFocus {
				tt.Key(ui.Cmd, ui.KeyZ)
				tt.Key(ui.Cmd, ui.KeyZ)
				tt.Frame()
				if got := s.Text(); got != "hello" {
					t.Errorf("undone to %q, want hello", got)
				}
			}
		})
	}
}
