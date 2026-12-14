package widget

import (
	"runtime"
	"testing"
	"weak"

	"github.com/egoist/mygo/ui"
)

// Tests of the port of the text boxes to ui 1.0 (stage 3c): what they keep as
// they move, and what a password box leaves behind.

func TestATextBoxSurvivesMoves(t *testing.T) {
	for _, multi := range []bool{false, true} {
		for _, hasFocus := range []bool{true, false} {
			name := map[bool]string{false: "TextBox", true: "MultilineTextBox"}[multi] +
				map[bool]string{true: ", focused", false: ", not focused"}[hasFocus]
			t.Run(name, func(t *testing.T) {
				var w Control
				var text func() string
				if multi {
					m := MultilineTextBox().SetText("hello").SetAccessibleName("two")
					w, text = m, m.Text
				} else {
					b := TextBox().SetText("hello").SetAccessibleName("two")
					w, text = b, b.Text
				}
				from, to := VBox(0).Add(Label("first"), w), HBox(0).Add(Button("other"))
				tt := tester(t, VBox(0).Add(from, to))
				if err := tt.Focus("two"); err != nil {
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
					func() { from.Remove(w); to.Add(w) },
					func() { to.Remove(w); tt.Frame(); from.Add(w) },
				} {
					move()
					tt.Frame()
					tt.Frame()
					if hasFocus {
						if got := focused(tt); got != "two" {
							t.Fatalf("focus on %q, want two", got)
						}
					}
				}
				if !hasFocus {
					if err := tt.Focus("two"); err != nil {
						t.Fatal(err)
					}
				}
				tt.Type("Y")
				if got := text(); got != "XYhello" {
					t.Errorf("typing went on as %q, want XYhello", got)
				}
				if hasFocus { // the history goes with the focus
					tt.Key(ui.Cmd, ui.KeyZ)
					tt.Key(ui.Cmd, ui.KeyZ)
					tt.Frame()
					if got := text(); got != "hello" {
						t.Errorf("undone to %q, want hello", got)
					}
				}
			})
		}
	}
}

// The window's signal follows the widget's value: setting it to what it holds
// already must not take the history of edits away.
func TestTypingThenUndoInATextBox(t *testing.T) {
	tb := TextBox().SetAccessibleName("f")
	tt := tester(t, tb)
	if err := tt.Focus("f"); err != nil {
		t.Fatal(err)
	}
	tt.Type("a")
	tt.Type("b")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyZ)
	tt.Frame()
	if got := tb.Text(); got != "" {
		t.Fatalf("after undo %q, want the typing undone", got)
	}
}

func TestAPasswordDoesNotOutliveItsWindow(t *testing.T) {
	for _, moved := range []bool{false, true} {
		pw := TextBox().Password().SetAccessibleName("pw")
		var sig weak.Pointer[ui.Signal[string]]
		func() {
			box := VBox(0).Add(pw, Button("other"))
			tt := tester(t, box)
			if err := tt.Focus("pw"); err != nil {
				t.Fatal(err)
			}
			tt.Type("secret")
			tt.Frame()
			for k, v := range pw.kept {
				if k.part == "value:text" {
					sig = weak.Make(v.v.(*ui.Signal[string]))
				}
			}
			if sig.Value() == nil {
				t.Fatal("no signal kept for the window")
			}
			if moved { // what moved keeps its history and its focus place, in the window
				box.Remove(pw)
				tt.Frame()
				tt.Frame()
			}
			tt.Close()
		}()
		tester(t, Label("another")).Close() // ui's last Tester is no longer the one above
		for range 5 {
			runtime.GC()
		}
		if sig.Value() != nil {
			t.Errorf("moved %v: the text the window edited outlived it", moved)
		}
		if n := len(pw.kept); n != 0 {
			t.Errorf("moved %v: the box holds %d parts of a closed window", moved, n)
		}
		if got := pw.Text(); got != "secret" {
			t.Errorf("moved %v: the box's own value is %q, want secret", moved, got)
		}
		runtime.KeepAlive(pw)
	}
}

func TestAPasswordsHistoryDoesNotReachAnotherField(t *testing.T) {
	one := TextBox().Password().SetAccessibleName("one")
	two := TextBox().Password().SetAccessibleName("two")
	from, to := VBox(0).Add(one), VBox(0).Add(Button("other"))
	tt := tester(t, VBox(0).Add(from, to))
	if err := tt.Focus("one"); err != nil {
		t.Fatal(err)
	}
	tt.Type("secret")
	// two takes the place one had, in the same frame, with the focus there.
	from.Remove(one).Add(two)
	to.Add(one)
	tt.Frame()
	tt.Frame()
	if err := tt.Focus("two"); err != nil {
		t.Fatal(err)
	}
	if tt.Command("undo") {
		t.Error("the second field has an edit to undo before its first")
	}
	tt.Type("x")
	for range 3 {
		tt.Key(ui.Cmd, ui.KeyZ)
	}
	tt.Frame()
	if got := two.Text(); got != "" {
		t.Errorf("undo in the second field gives %q, want it empty", got)
	}
	if got := one.Text(); got != "secret" {
		t.Errorf("the first field holds %q, want secret", got)
	}
}
