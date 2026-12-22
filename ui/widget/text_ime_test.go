package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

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
	// ui 1.0 tells input methods the text without the composition
	// (TextInputState); its client reads it with it.
	got, _ := tt.TextInputState().Client.TextForRange(ui.TextInputRange{Start: 0, End: 100})
	if got != "abcvi" {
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

// MaxLength counts runes, as the fork did, while typing and in SetText: an
// emoji is one place, where UTF-16 counts two.
func TestTextBoxMaxLengthCountsRunes(t *testing.T) {
	tb := TextBox().MaxLength(3).SetAccessibleName("f")
	tt := tester(t, tb)
	if err := tt.Focus("f"); err != nil {
		t.Fatal(err)
	}
	tt.Type("a😀b😀")
	tt.Frame()
	if got := tb.Text(); got != "a😀b" {
		t.Fatalf("typed: stored %q, want a😀b", got)
	}
	tb.SetText("😀😀😀😀")
	tt.Frame()
	if got := tb.Text(); got != "😀😀😀" {
		t.Fatalf("SetText: stored %q, want 😀😀😀", got)
	}
}
