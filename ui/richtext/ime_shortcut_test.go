package richtext

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/ui"
)

// compose types s as an input method does: composed, then committed.
func compose(tt *ui.Tester, s string) {
	tt.Compose(s, len([]rune(s)))
	tt.Type(s)
}

func TestRichTextComposedShortcut(t *testing.T) {
	doc := NewDocument(Text{})
	tt, _ := richTester(t, doc)
	t.Cleanup(tt.Close)
	typeRunes(tt, "**")
	compose(tt, "đậm**")
	if got := runsOf(doc.Text()); got != "*đậm*" {
		t.Fatalf("runs %q", got)
	}
	// The shortcut is a step of undo of its own.
	tt.Key(ui.Cmd, ui.KeyZ)
	if got := runsOf(doc.Text()); got != "**đậm**" {
		t.Fatalf("after one undo %q", got)
	}
}

func TestRichTextComposedWithoutMarker(t *testing.T) {
	doc := NewDocument(Text{})
	tt, _ := richTester(t, doc)
	t.Cleanup(tt.Close)
	typeRunes(tt, "**")
	compose(tt, "đậm")
	if got := runsOf(doc.Text()); got != "**đậm" {
		t.Fatalf("runs %q", got)
	}
}

// A commit replacing a range formats only when the range ended at the
// caret: an autocorrection elsewhere formats nothing.
func TestRichTextReplacedRangeShortcut(t *testing.T) {
	for _, c := range []struct {
		name  string
		caret int
		want  string
	}{
		{"at the caret", 6, "*đậm*"},
		{"elsewhere", 0, "**đậm**"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc := NewDocument(NewText("**dam*"))
			tt, _ := richTester(t, doc)
			t.Cleanup(tt.Close)
			doc.SetSelection(c.caret, c.caret)
			tt.Frame()
			client(t, tt).ReplaceText(&platform.TextRange{Start: 2, End: 6}, "đậm**")
			tt.Frame()
			if got := runsOf(doc.Text()); got != c.want {
				t.Fatalf("runs %q, want %q", got, c.want)
			}
		})
	}
}

// A commit replacing a range across what is still composed formats when the
// range ends where the composition does, the caret once it is in the text,
// and not when it ends inside it.
func TestRichTextReplacedComposedRangeShortcut(t *testing.T) {
	for _, c := range []struct {
		name, composed, want string
	}{
		{"to its end", "dam", "*đậm*"},
		{"inside it", "dam*", "**đậm***"},
	} {
		t.Run(c.name, func(t *testing.T) {
			doc := NewDocument(NewText("**"))
			tt, _ := richTester(t, doc)
			t.Cleanup(tt.Close)
			doc.SetSelection(2, 2)
			tt.Frame()
			cl := client(t, tt)
			cl.SetMarkedText(nil, c.composed, platform.TextRange{Start: 3, End: 3})
			cl.ReplaceText(&platform.TextRange{Start: 2, End: 5}, "đậm**")
			tt.Frame()
			if got := runsOf(doc.Text()); got != c.want {
				t.Fatalf("runs %q, want %q", got, c.want)
			}
		})
	}
}

// A middle-click's paste replaces an empty range where the caret may be: it
// formats nothing, as any paste.
func TestRichTextPastedAtTheCaretIsNoShortcut(t *testing.T) {
	doc := NewDocument(NewText("**dam"))
	tt, _ := richTester(t, doc)
	t.Cleanup(tt.Close)
	doc.SetSelection(5, 5)
	tt.Frame()
	client(t, tt).ReplaceText(&platform.TextRange{Start: 5, End: 5}, "**")
	tt.Frame()
	if got := runsOf(doc.Text()); got != "**dam**" {
		t.Fatalf("runs %q", got)
	}
}
