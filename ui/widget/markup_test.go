package widget

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

func TestParseMarkupPilotAppStrings(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []markupSpan
	}{
		// The pilot app's state.go: the Done and Error badges before a message.
		{`<span foreground='white' background='green' weight='800'>Done</span> msg`, []markupSpan{
			{Text: "Done", Color: style.RGB(255, 255, 255), Background: style.RGB(0, 255, 0), Weight: 800},
			{Text: " msg"},
		}},
		{`<span foreground='white' background='red' weight='800'>Error</span> checkpoint 282`, []markupSpan{
			{Text: "Error", Color: style.RGB(255, 255, 255), Background: style.RGB(255, 0, 0), Weight: 800},
			{Text: " checkpoint 282"},
		}},
		// The context menu's destructive items.
		{`<span foreground='red' weight='800'>Xóa 3 tài khoản</span>`, []markupSpan{
			{Text: "Xóa 3 tài khoản", Color: style.RGB(255, 0, 0), Weight: 800},
		}},
		{`<span foreground='#B91C1C' weight='800'>Lọc trùng UID 2 tài khoản</span>`, []markupSpan{
			{Text: "Lọc trùng UID 2 tài khoản", Color: style.RGB(0xB9, 0x1C, 0x1C), Weight: 800},
		}},
		{`<span foreground='yellow' background='black' weight='800'>Lưu ý</span>`, []markupSpan{
			{Text: "Lưu ý", Color: style.RGB(255, 255, 0), Background: style.RGB(0, 0, 0), Weight: 800},
		}},
		{`<b>Tên:</b> <i>Ada</i> <u>x</u>`, []markupSpan{
			{Text: "Tên:", Weight: 700}, {Text: " "}, {Text: "Ada", Italic: true}, {Text: " "}, {Text: "x", Underline: true},
		}},
		{`plain`, []markupSpan{{Text: "plain"}}},
		{``, nil},
	} {
		if got := parseMarkup(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseMarkup(%q)\n got %+v\nwant %+v", c.in, got, c.want)
		}
	}
}

func TestParseMarkupNestingAndWeights(t *testing.T) {
	got := parseMarkup(`<span weight="bold" foreground="#f00">a<i>b</i><span foreground="blue">c</span>d</span>`)
	want := []markupSpan{
		{Text: "a", Weight: 700, Color: style.RGB(255, 0, 0)},
		{Text: "b", Weight: 700, Color: style.RGB(255, 0, 0), Italic: true},
		{Text: "c", Weight: 700, Color: style.RGB(0, 0, 255)},
		{Text: "d", Weight: 700, Color: style.RGB(255, 0, 0)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestParseMarkupEntities(t *testing.T) {
	got := parseMarkup(`a &amp; b &lt;c&gt; &apos;d&apos; &quot;e&quot; &unknown; &#65;`)
	if len(got) != 1 || got[0].Text != `a & b <c> 'd' "e" &unknown; A` {
		t.Fatalf("got %+v", got)
	}
}

func TestParseMarkupBadInputIsKeptAsTextAndNeverPanics(t *testing.T) {
	for _, in := range []string{
		`<`, `a < b`, `<span`, `<span foreground='red'`, `</span>`, `</b></b>`, `<b>unclosed`, `<span foreground='nope'>x</span>`,
		`<span weight='abc'>x</span>`, `<unknown>x</unknown>`, `<span foreground=>x</span>`, `<<b>>`, "<span\x00>", `&`, `&amp`, "\xff\xfe<b>",
		`<span foreground='#12'>x</span>`, `<span foreground='#GGGGGG'>x</span>`,
	} {
		spans := parseMarkup(in)
		var text strings.Builder
		for _, s := range spans {
			text.WriteString(s.Text)
		}
		if in != "" && text.Len() == 0 && !strings.ContainsAny(in, "<&") {
			t.Errorf("ParseMarkup(%q) lost the text", in)
		}
	}
	// An unknown tag stays as text; an unclosed known one styles the rest.
	if got := parseMarkup(`<unknown>x</unknown>`); len(got) != 1 || got[0].Text != "<unknown>x</unknown>" {
		t.Errorf("unknown tag: %+v", got)
	}
	if got := parseMarkup(`<b>unclosed`); len(got) != 1 || got[0].Weight != 700 || got[0].Text != "unclosed" {
		t.Errorf("unclosed: %+v", got)
	}
	if got := parseMarkup(`a < b`); len(got) != 1 || got[0].Text != "a < b" {
		t.Errorf("a stray <: %+v", got)
	}
	if got := parseMarkup(`<span foreground='nope'>x</span>`); len(got) != 1 || got[0].Text != "x" || got[0].Color != (style.Color{}) {
		t.Errorf("unknown color: %+v", got)
	}
}

func FuzzParseMarkup(f *testing.F) {
	for _, s := range []string{`<span foreground='white' background='green' weight='800'>Done</span> msg`, `<b>a</b>`, `&amp;`, `<`, `</`, `<span`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { parseMarkup(s) })
}

func TestLabelRichTakesParsedMarkup(t *testing.T) {
	l := Label("").Rich(ParseMarkup(`<span foreground='white' background='green' weight='800'>Done</span> ok`)...)
	tt := tester(t, l)
	if l.Text() != "Done ok" || !tt.HasText("Done ok") {
		t.Fatalf("text %q, texts %q", l.Text(), tt.Texts())
	}
}

// ParseMarkup gives the runs the style of what the markup says: the badge is
// drawn on its green, its text white, and the text after it as the label's.
func TestParseMarkupStyles(t *testing.T) {
	count := func(markup string, want style.Color) (n int) {
		img := tester(t, Label("").Rich(ParseMarkup(markup)...)).Image()
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				if c := img.RGBAAt(x, y); c.R == want.R && c.G == want.G && c.B == want.B {
					n++
				}
			}
		}
		return n
	}
	green, red := style.RGB(0, 255, 0), style.RGB(255, 0, 0)
	if n := count(`<span background='green'>Done</span> msg`, green); n < 100 {
		t.Errorf("%d pixels of the badge's green", n)
	}
	if n := count(`Done msg`, green); n != 0 {
		t.Errorf("%d green pixels without markup", n)
	}
	plain, bold := count(`<span foreground='red'>Done</span>`, red), count(`<span foreground='red' weight='800'>Done</span>`, red)
	if plain == 0 || bold <= plain {
		t.Errorf("%d pixels of red text, %d bold: want more bold than plain, and some plain", plain, bold)
	}
	if u := count(`<span foreground='red'><u>Done</u></span>`, red); u <= plain {
		t.Errorf("%d pixels of red text underlined, %d not", u, plain)
	}
}

func TestParseMarkupUnknownTagsStayAsText(t *testing.T) {
	// The pilot app's logger puts an unescaped message inside a span.
	for in, want := range map[string]string{
		"err: <nil>":                              "err: <nil>",
		"if x<y then <b>bold</b>":                 "if x<y then bold",
		"<span foreground='red'>a <nil> b</span>": "a <nil> b",
		"a </nil> b":                              "a </nil> b",
	} {
		var text strings.Builder
		for _, s := range parseMarkup(in) {
			text.WriteString(s.Text)
		}
		if text.String() != want {
			t.Errorf("ParseMarkup(%q) text %q, want %q", in, text.String(), want)
		}
	}
	got := parseMarkup("if x<y then <b>bold</b>")
	if len(got) != 2 || got[1].Weight != 700 || got[1].Text != "bold" {
		t.Errorf("the <b> after a stray < lost its style: %+v", got)
	}
}

func TestParseMarkupColorsWithAlpha(t *testing.T) {
	for in, want := range map[string]style.Color{
		"#ff000080": {R: 255, A: 0x80},
		"#f008":     {R: 255, A: 0x88},
		"#102030":   {R: 0x10, G: 0x20, B: 0x30, A: 255},
	} {
		got := parseMarkup("<span foreground='" + in + "'>x</span>")
		if len(got) != 1 || got[0].Color.R != want.R || got[0].Color.G != want.G || got[0].Color.B != want.B || got[0].Color.A != want.A {
			t.Errorf("foreground %s: %+v, want %+v", in, got, want)
		}
	}
}

func TestParseMarkupWeightsAsPangoReadsThem(t *testing.T) {
	for in, want := range map[string]int{
		"1000": 1000, "ultraheavy": 1000, "book": 380, "semilight": 350, "100": 100, "heavy": 900,
	} {
		got := parseMarkup("<span weight='" + in + "'>x</span>")
		if len(got) != 1 || got[0].Weight != want {
			t.Errorf("weight %s: %+v, want %d", in, got, want)
		}
	}
}
