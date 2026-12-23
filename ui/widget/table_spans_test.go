package widget

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	badgeGreen = style.RGB(0, 160, 0)
	badgeWhite = style.RGB(255, 255, 255)
)

// badge is the look of a badge's span, of a weight unless 0.
func badge(weight int) style.Attr {
	a := style.Of(style.TextColor(badgeWhite), style.Background(badgeGreen), style.Radius(4))
	if weight != 0 {
		a = style.Of(a, style.FontWeight(weight))
	}
	return a
}

// badgeTable is a table of ann, bob and cat whose Name cells draw a green
// badge "Done" before the name, or the plain name when plain.
func badgeTable(plain bool, tail ...style.Color) (*DataGridViewWidget[acct, int], *ui.Tester) {
	col := Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 300, Sortable: true, Filterable: true}
	if !plain {
		col.Spans = func(a *acct) []ui.Span {
			return []ui.Span{
				{Text: "Done", Style: badge(800)},
				{Text: " " + a.name, Style: style.When(len(tail) > 0, style.TextColor(append(tail, style.Color{})[0]))},
			}
		}
	}
	tb := DataGridView(func(a *acct) int { return a.id }, col).
		SetRows([]acct{{1, "ann", 1}, {2, "bob", 2}, {3, "cat", 3}}).Expand()
	return tb, spansTester(tb)
}

func spansTester(tb Control) *ui.Tester {
	tt := ui.NewTester(content(tb), 800, 600)
	tt.Frame()
	return tt
}

// ink is the pixel of r farthest from bg: the core of the glyphs drawn.
func inkOf(img *image.RGBA, r ui.Rect, bg color.RGBA) color.RGBA {
	best, far := bg, -1
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			c := img.RGBAAt(x, y)
			d := absInt(int(c.R)-int(bg.R)) + absInt(int(c.G)-int(bg.G)) + absInt(int(c.B)-int(bg.B))
			if d > far {
				best, far = c, d
			}
		}
	}
	return best
}

// badgeColor is the color most of the badge of the rich cell b is made of:
// its background, whichever way a platform blends the glyphs' edges.
func badgeColor(img *image.RGBA, b ui.Rect) color.RGBA {
	count := map[color.RGBA]int{}
	best, most := color.RGBA{}, 0
	for y := int(b.Y); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X)+30; x++ {
			c := img.RGBAAt(x, y)
			if count[c]++; count[c] > most {
				best, most = c, count[c]
			}
		}
	}
	return best
}

// afterBadge is the last letters of the rich cell "Done ann" r, past the badge.
func afterBadge(t *testing.T, tt *ui.Tester, badge ui.Rect) ui.Rect {
	t.Helper()
	return ui.Rect{X: badge.X + badge.W - 20, Y: badge.Y, W: 18, H: badge.H}
}

func TestSpansBadgeBackgroundIsGreen(t *testing.T) {
	_, tt := badgeTable(false)
	b := find(t, tt, "Done ann")
	if c := badgeColor(tt.Image(), b); !near(c, badgeGreen) {
		t.Fatalf("badge background %v, want green", c)
	}
}

func TestSpansTextAfterTheBadgeIsInTheRowColor(t *testing.T) {
	_, tt := badgeTable(false)
	_, plain := badgeTable(true)
	b := find(t, tt, "Done ann")
	got := inkOf(tt.Image(), afterBadge(t, tt, b), page(tt))
	want := inkOf(plain.Image(), ui.Rect{X: b.X, Y: b.Y, W: 18, H: b.H}, page(plain)) // the plain cell's "ann"
	if !near(got, style.RGB(want.R, want.G, want.B)) {
		t.Fatalf("text after the badge is %v, the plain cell's is %v", got, want)
	}
}

func TestSpansSelectedRowKeepsTheBadgeAndTakesTheSelectionTextColor(t *testing.T) {
	_, tt := badgeTable(false, red) // a span with a color of its own
	_, plain := badgeTable(true)
	click(t, tt, "ann")
	click(t, plain, "ann")
	b := find(t, tt, "Done ann")
	if c := badgeColor(tt.Image(), b); !near(c, badgeGreen) {
		t.Fatalf("selected row's badge %v, want green", c)
	}
	bg := plain.Image().RGBAAt(700, int(b.Y+b.H/2)) // the selection's fill
	got := inkOf(tt.Image(), afterBadge(t, tt, b), bg)
	want := inkOf(plain.Image(), ui.Rect{X: b.X, Y: b.Y, W: 18, H: b.H}, bg)
	if !near(got, style.RGB(want.R, want.G, want.B)) {
		t.Fatalf("selected text after the badge is %v, the plain selected cell's is %v", got, want)
	}
}

func TestSpansSortFilterAndCopyFollowText(t *testing.T) {
	tb, tt := badgeTable(false)
	click(t, tt, "Name")
	click(t, tt, "Name") // descending by Text: cat, bob, ann
	inOrder(t, tt, "Done cat", "Done bob", "Done ann")
	tb.Search("Name", "bo") // the badge's "Done" has no "bo": Text is "bob"
	tt.Frame()
	if tt.HasText("Done ann") || !tt.HasText("Done bob") {
		t.Fatalf("search by Text: %q", tt.Texts())
	}
	tb.Search("Name", "Done") // the badge text is not Text
	tt.Frame()
	if tt.HasText("Done bob") {
		t.Fatalf("search matched the badge's text: %q", tt.Texts())
	}
	tb.Search("Name", "")
	tt.Frame()
	click(t, tt, "Done bob")
	tt.Command("copy")
	if got := tt.Clipboard(); got != "bob" {
		t.Fatalf("copied %q, want Text", got)
	}
}

func TestEmptySpansDrawTheText(t *testing.T) {
	col := Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 300,
		Spans: func(a *acct) []ui.Span {
			if a.id == 2 {
				return []ui.Span{} // no badge for bob
			}
			return nil
		}}
	tb := DataGridView(func(a *acct) int { return a.id }, col).SetRows([]acct{{1, "ann", 1}, {2, "bob", 2}})
	tt := spansTester(tb)
	row := ui.Rect{X: 10, Y: 74, W: 24, H: 15} // bob's cell
	if c := inkOf(tt.Image(), row, page(tt)); c == page(tt) {
		t.Fatal("an empty Spans drew a blank cell, not Text")
	}
}

func TestSpansOfASelectedRowAreNotWrittenTo(t *testing.T) {
	kept := []ui.Span{{Text: "Done", Style: badge(0)}, {Text: " ann", Style: style.TextColor(red)}}
	col := Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 300,
		Spans: func(*acct) []ui.Span { return kept }} // spans kept with the row
	was := slices.Clone(kept)
	tb := DataGridView(func(a *acct) int { return a.id }, col).SetRows([]acct{{1, "ann", 1}})
	tt := spansTester(tb)
	click(t, tt, "Done ann")
	tt.Frame()
	if kept[0].Style != was[0].Style || kept[1].Style != was[1].Style {
		t.Fatalf("the app's spans were changed by drawing a selected row: %v %v", kept[0].Style, kept[1].Style)
	}
}

func TestNilSpansIsTheTextCell(t *testing.T) {
	_, tt := badgeTable(true)
	if !slices.Contains(tt.Texts(), "ann") {
		t.Fatalf("texts %q", tt.Texts())
	}
}

// BenchmarkTableSpansFrame builds an idle frame of a table of 100,000 rows
// whose first column shows the name as a plain text, as spans the app kept
// with its rows, or as spans a closure builds on each call; selectAll has
// every row selected, which copies the spans of each cell drawn.
func BenchmarkTableSpansFrame(b *testing.B) {
	rows := manyAccts(100_000)
	made := make([][]ui.Span, len(rows))
	for i := range rows {
		made[i] = []ui.Span{{Text: "Done", Style: badge(800)}, {Text: " " + rows[i].name}}
	}
	for _, c := range []struct {
		name  string
		spans func(*acct) []ui.Span
		all   bool
	}{
		{"text", nil, false},
		{"spans", func(a *acct) []ui.Span { return made[a.id] }, false},
		{"spansPerCall", func(a *acct) []ui.Span {
			return []ui.Span{{Text: "Done", Style: badge(800)}, {Text: " " + a.name}}
		}, false},
		{"textSelectAll", nil, true},
		{"spansSelectAll", func(a *acct) []ui.Span { return made[a.id] }, true},
	} {
		b.Run(c.name, func(b *testing.B) {
			col := Column[acct]{Title: "Name", Text: func(a *acct) string { return a.name }, Width: 300, Sortable: true, Spans: c.spans}
			tb := DataGridView(func(a *acct) int { return a.id }, col).CheckboxColumn().SetRows(rows)
			tt := ui.NewTester(content(tb), 400, 600)
			b.Cleanup(tt.Close)
			if c.all {
				if err := tt.Click(rows[0].name); err != nil {
					b.Fatal(err)
				}
				tt.Key(ui.Cmd, ui.KeyA)
			}
			for range 10 {
				tt.Frame()
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
