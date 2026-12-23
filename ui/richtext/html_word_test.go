package richtext

import (
	"fmt"
	"strings"
	"testing"
)

// wordItem is a list paragraph in the shape of Word's clipboard HTML,
// written by hand: not a capture.
func wordItem(level int, marker, text string) string {
	return fmt.Sprintf(`<p class=MsoListParagraph style='text-indent:-18.0pt;mso-list:l0 level%d lfo1'>`+
		`<![if !supportLists]><span style='font-family:Symbol'><span style='mso-list:Ignore'>%s`+
		`<span style='font:7.0pt "Times New Roman"'>&nbsp;&nbsp;&nbsp; </span></span></span><![endif]>%s<o:p></o:p></p>`+"\n", level, marker, text)
}

func TestParseHTMLWordLists(t *testing.T) {
	src := wordItem(1, "·", "một") + wordItem(2, "o", "hai") + wordItem(3, "§", "ba") +
		wordItem(1, "1.", "bốn") + wordItem(2, "a)", "năm") + wordItem(2, "iv.", "sáu") +
		`<p class=MsoNormal>after</p>`
	var got []string
	for _, p := range ParseHTML(src).Paragraphs() {
		var text strings.Builder
		for _, r := range p.Runs {
			text.WriteString(r.Text)
		}
		kind := map[ListKind]string{NoList: "-", Bullets: "ul", Numbers: "ol"}[p.Style.List]
		got = append(got, fmt.Sprintf("%s%d %s", kind, p.Style.Indent, text.String()))
	}
	want := []string{"ul0 một", "ul1 hai", "ul2 ba", "ol0 bốn", "ol1 năm", "ol1 sáu", "-0 after"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// A level past the deepest is the deepest, as any pasted indent.
func TestParseHTMLWordListLevelBound(t *testing.T) {
	if got := ParseHTML(wordItem(1000000, "·", "deep")).ParagraphStyleAt(0).Indent; got != 8 {
		t.Fatalf("indent %d", got)
	}
}

// Markers number in other ways than "1." and "a)".
func TestParseHTMLWordNumberMarkers(t *testing.T) {
	for marker, want := range map[string]ListKind{
		"a/": Numbers, "(b)": Numbers, "一、": Numbers, "①": Numbers, "12": Numbers,
		"o": Bullets, "§": Bullets, "-": Bullets, "ü": Bullets,
	} {
		if got := ParseHTML(wordItem(1, marker, "x")).ParagraphStyleAt(0).List; got != want {
			t.Errorf("the marker %q makes a list %v, want %v", marker, got, want)
		}
	}
}
