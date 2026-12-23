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
