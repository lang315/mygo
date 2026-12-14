//go:build widget_unported

package skin

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

func sentinelRule(t *testing.T, base *Skin) {
	s := newSentinelSkins(t, base)
	type row struct{ ID, Name string }
	for _, dark := range []bool{false, true} {
		grid := widget.DataGridView(func(r *row) string { return r.ID },
			widget.Column[row]{Title: "Name", Text: func(r *row) string { return r.Name }},
		).SetRows([]row{{"1", "Ada"}, {"2", "Grace"}}).SetSize(0, 120)
		s.use(t, false)
		tt := widget.NewTester(t, widget.VBox(8).Add(widget.Button("Plain"), grid), 300, 200)
		tt.SetDark(dark)
		tt.Find(widget.ByRole(ui.RoleRow).Label("Grace")).Click()
		for _, q := range []widget.Query{widget.ByLabel("Plain"), widget.ByRole(ui.RoleRow).Label("Grace")} {
			report(t, dark, s.still(t, tt, tt.Find(q).Bounds()))
		}
		// It is chosen: its end is B's RowSelected over B's Background.
		tk, r := s.b[b2i(dark)], tt.Find(widget.ByRole(ui.RoleRow).Label("Grace")).Bounds()
		if got, want := colorAt(tt.Image(), int(r.X+r.W-4), int(r.Y+r.H/2)), tk.RowSelected.Over(tk.Background); dist(got, want) > 2 {
			t.Errorf("dark=%v: the clicked row fills %v, want RowSelected over Background %v", dark, got, want)
		}
	}
}

func sentinelPlanted(t *testing.T, base *Skin) {
	s := newSentinelSkins(t, base)
	planted := widget.FlowPanel(8).Add(
		widget.Button("").SetAccessibleName("planted panel").Background(style.Hex("#2563eb")).SetSize(60, 24),
		widget.Label("Planted text").TextColor(style.Hex("#dc2626")),
		widget.Button("").SetAccessibleName("planted border").Background(s.sents[0]).Border(1, style.Hex("#71717a")).SetSize(40, 24),
		widget.Button("").SetAccessibleName("planted corner").Background(s.sents[0]).Border(1, style.Hex("#71717a")).Radius(6).SetSize(40, 24),
		// A gray, which only a knob may paint.
		widget.Button("").SetAccessibleName("planted gray").Background(style.Hex("#808080")).SetSize(40, 24),
		// And a near white, what a knob's edge over its track is.
		widget.Button("").SetAccessibleName("planted near white").Background(style.RGB(255, 251, 251)).SetSize(40, 24),
	)
	want := []string{"planted panel", "planted border", "planted corner", "planted gray", "planted near white"}
	// Both are what a knob may paint (the near white is a track bar's knob
	// edge on Windows' CI), so only where they are tells them from literals.
	for _, c := range []style.Color{style.Hex("#808080"), style.RGB(255, 251, 251)} {
		if !s.knobBlend(c) {
			t.Errorf("%v is no knob blend", c)
		}
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for i := 0; i < 20; {
		c := style.Color{R: uint8(rng.IntN(256)), G: uint8(rng.IntN(256)), B: uint8(rng.IntN(256)), A: 255}
		if dist(c, white) < 40 || dist(c, black) < 40 {
			continue
		}
		name := fmt.Sprintf("random %d %v", i, c)
		planted.Add(widget.Button("").SetAccessibleName(name).Background(c).SetSize(24, 24))
		want = append(want, name)
		i++
	}
	for _, dark := range []bool{false, true} {
		s.use(t, false)
		tt := widget.TestForm(t, gallery(planted))
		tt.SetDark(dark)
		found := map[string]bool{}
		for _, m := range s.still(t, tt, ui.Rect{}) {
			found[m.node.Label] = true
		}
		for _, name := range want {
			if !found[name] {
				t.Errorf("dark=%v: no miss is reported in %q", dark, name)
			}
		}
		if !found["Planted text"] {
			t.Logf("dark=%v: the planted red text is not reported: thin text, a known hole", dark)
		}
	}
}

func sentinelEveryPixel(t *testing.T, base *Skin) {
	s := newSentinelSkins(t, base)
	for _, dark := range []bool{false, true} {
		s.use(t, false)
		tt := widget.TestForm(t, gallery())
		tt.SetDark(dark)
		galleryStates(tt)
		report(t, dark, s.still(t, tt, ui.Rect{}))
	}
}

// What the theme alone paints moves with the tokens: a bordered plain
// button, and the selected row of a light and a dark DataGridView, under
// each built-in skin's metrics and looks.
func TestSentinelRule(t *testing.T) { forEachBuiltin(t, sentinelRule) }

// Literals planted in the gallery's form are each reported, naming their
// node: a panel in the plain accent, a 1 px literal gray border around a box
// of a sentinel, square and rounded, 20 seeded random fills, and a label in
// a literal red (thin text: logged when it slips through, a known hole);
// under each built-in skin's metrics and looks.
func TestSentinelRuleCatchesPlantedLiterals(t *testing.T) { forEachBuiltin(t, sentinelPlanted) }

// Every pixel of every control of the gallery, light and dark, moves when
// the tokens move, but white and black: no control paints a color the skin
// does not give it; under each built-in skin's metrics and looks.
func TestSentinelSkinReachesEveryPixel(t *testing.T) { forEachBuiltin(t, sentinelEveryPixel) }
