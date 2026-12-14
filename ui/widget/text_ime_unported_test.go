//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Red on ui 1.0 until the fork's #112 is ported to ui: 1.0 shows a composition
// past MaxLength uncut (it cuts only the commit), and cuts in UTF-16 units, not
// at a grapheme's end.

// Telex composes "việt" past MaxLength: what shows while composing is what is
// stored, and the commit is cut at the limit.
func TestTextBoxMaxLengthCutsAComposition(t *testing.T) {
	tb := TextBox().MaxLength(5).SetAccessibleName("f")
	tt := tester(t, tb)
	if err := tt.Focus("f"); err != nil {
		t.Fatal(err)
	}
	tt.Type("abc")
	tt.Compose("việt", 4) // only two places are free
	if got := tt.TextInputState().Text; got != "abcvi" {
		t.Errorf("shown while composing %q, want abcvi", got)
	}
	tt.Type("việt") // the input method commits it
	tt.Frame()
	if got := tb.Text(); got != "abcvi" {
		t.Fatalf("stored %q, want abcvi", got)
	}
}

// An accent typed as a rune of its own stays with its letter: one place free
// takes none of "é" written as two runes.
func TestTextBoxMaxLengthCutsAtAGraphemeBoundary(t *testing.T) {
	tb := TextBox().MaxLength(5).SetAccessibleName("f")
	tt := tester(t, tb)
	if err := tt.Focus("f"); err != nil {
		t.Fatal(err)
	}
	tt.Type("abcd")
	tt.SetClipboard("é")
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Frame()
	if got := tb.Text(); got != "abcd" {
		t.Fatalf("stored %q: the accent must not be dropped from its letter", got)
	}
}
