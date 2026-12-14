//go:build widget_unported

package skin

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"sort"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// The sentinel test asks of each pixel whether it moves when the tokens
// move. The gallery is drawn twice, under two skins whose every color differs
// (A and B) and whose metrics are the same: a pixel the same in both, and
// neither white nor black (the neutral materials: knobs, shadows, scrims),
// is a color no token gave, a literal.
//
// Known hole: a translucent or sub-pixel literal over a token's ground moves
// with the ground and passes; thin text in a literal color may too.
// TestNoNewLiteralColors (PR #486) keeps literals out of ui/widget's code
// statically.

// sentinelTolerance is how far apart, in 0-255 RGB, two pixels may be and
// count as the same, and how near white or black a pixel is neutral.
const sentinelTolerance = 3

var black = ui.Color{A: 255} // white is the package's

// colorFields returns pointers to every ui.Color of v, an addressable
// struct, in its fields, the fields of its structs and of its arrays.
func colorFields(v reflect.Value) []*ui.Color {
	var out []*ui.Color
	switch v.Kind() {
	case reflect.Struct:
		if c, ok := v.Addr().Interface().(*ui.Color); ok {
			return []*ui.Color{c}
		}
		for i := range v.NumField() {
			out = append(out, colorFields(v.Field(i))...)
		}
	case reflect.Array:
		for i := range v.Len() {
			out = append(out, colorFields(v.Index(i))...)
		}
	}
	return out
}

// sentinelColors returns n opaque colors, each a CIE76 ΔE of 20 or more from
// the others, from white and from black: picked one by one from a grid of
// RGB, each the farthest from those picked so far.
func sentinelColors(n int) []ui.Color {
	var grid []ui.Color
	for r := 0; r <= 255; r += 51 {
		for g := 0; g <= 255; g += 51 {
			for b := 0; b <= 255; b += 51 {
				grid = append(grid, ui.Color{R: uint8(r), G: uint8(g), B: uint8(b), A: 255})
			}
		}
	}
	picked := []ui.Color{white, black}
	for len(picked) < n+2 {
		best, far := ui.Color{}, -1.0
		for _, c := range grid {
			near := math.Inf(1)
			for _, p := range picked {
				near = min(near, deltaE(c, p, nil))
			}
			if near > far {
				best, far = c, near
			}
		}
		picked = append(picked, best)
	}
	return picked[2:]
}

// sentinelTokens returns a copy of the skin base's tokens in one appearance,
// at its density, whose i-th color is sents[(i+shift) % len], keeping its
// alpha (opaque where the token is empty, as a shadow left out).
func sentinelTokens(base *Skin, dark bool, sents []ui.Color, shift int) *skinhook.Tokens {
	tk := base.light
	if dark {
		tk = base.dark
	}
	if base.density == Compact {
		tk = compact(tk)
	}
	for i, c := range colorFields(reflect.ValueOf(&tk).Elem()) {
		s := sents[(i+shift)%len(sents)]
		s.A = c.A
		if c.A == 0 {
			s.A = 255
		}
		*c = s
	}
	return &tk
}

// sentinelSkins are two skins of sentinels, A and B, made from one built-in
// skin: its metrics and looks, and each color of A another sentinel in B.
type sentinelSkins struct {
	sents []ui.Color
	a, b  [2]*skinhook.Tokens // light, dark
	base  *Skin
}

// forEachBuiltin runs f in a subtest per built-in skin, and fails unless it
// ran for each of the three.
func forEachBuiltin(t *testing.T, f func(t *testing.T, s *Skin)) {
	ran := 0
	for _, s := range builtins {
		t.Run(s.Name(), func(t *testing.T) { f(t, s) })
		ran++
	}
	if ran != 3 {
		t.Errorf("the case ran for %d skins, want 3: Calm, Classic and HighContrast", ran)
	}
}

func newSentinelSkins(t *testing.T, base *Skin) *sentinelSkins {
	t.Helper()
	base = base.get() // a built-in skin's fields, made at its first use
	n := len(colorFields(reflect.ValueOf(&skinhook.Tokens{}).Elem()))
	sents := sentinelColors(n)
	for i, a := range sents {
		for _, b := range append(slices.Clone(sents[:i]), white, black) {
			if d := deltaE(a, b, nil); d < 20 {
				t.Fatalf("sentinels %v and %v are ΔE %.1f apart, want 20", a, b, d)
			}
		}
	}
	s := &sentinelSkins{sents: sents, base: base}
	for i, dark := range []bool{false, true} {
		s.a[i], s.b[i] = sentinelTokens(base, dark, sents, 0), sentinelTokens(base, dark, sents, 1)
		ca, cb := colorFields(reflect.ValueOf(s.a[i]).Elem()), colorFields(reflect.ValueOf(s.b[i]).Elem())
		for j := range ca {
			if *ca[j] == (ui.Color{}) || *cb[j] == (ui.Color{}) {
				t.Fatalf("dark=%v: color %d of the tokens is zero", dark, j)
			}
			if x, y := *ca[j], *cb[j]; deltaE(ui.Color{R: x.R, G: x.G, B: x.B, A: 255}, ui.Color{R: y.R, G: y.G, B: y.B, A: 255}, nil) < 20 {
				t.Fatalf("dark=%v: color %d is %v in A and %v in B, want them ΔE 20 apart", dark, j, x, y)
			}
		}
	}
	return s
}

// use installs skin A (b false) or B as Use does, until the test ends.
func (s *sentinelSkins) use(t *testing.T, b bool) {
	tk := s.a
	if b {
		tk = s.b
	}
	skinhook.Set(tk[0], tk[1])
	skinhook.SetLooks(s.base.parsed)
	ui.SetDefaultThemes(themeOf(tk[0], false), themeOf(tk[1], true))
	// The base skin's looks are on: Classic's and HighContrast's buttons
	// draw theirs under the sentinels.
	if s.base.looks.Button != "" && skinhook.Look(skinhook.KindButton) == nil {
		t.Fatalf("%s: its Button look %q is not on", s.base.name, s.base.looks.Button)
	}
	if n := countLooks(); (n > 0) != (s.base.looks != Looks{}) {
		t.Fatalf("%s: %d looks on, for the looks %+v", s.base.name, n, s.base.looks)
	}
	t.Cleanup(func() { Use(nil) })
}

// countLooks is how many kinds have a look on.
func countLooks() int {
	n := 0
	for k := range skinhook.NumKinds {
		if skinhook.Look(k) != nil {
			n++
		}
	}
	return n
}

func colorAt(img *image.RGBA, x, y int) ui.Color {
	p := img.RGBAAt(x, y)
	return ui.Color{R: p.R, G: p.G, B: p.B, A: 255}
}

func dist(a, b ui.Color) float64 {
	dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

// miss is a pixel that did not move: its color, where, and the deepest node
// over it.
type miss struct {
	c    ui.Color
	x, y int
	node ui.TestNode
}

func (m miss) String() string {
	return fmt.Sprintf("%v at (%d, %d) in %v %q", m.c, m.x, m.y, m.node.Role, m.node.Label)
}

// deepest returns the smallest node of nodes over the pixel (x, y), and
// whether one of them is skipped.
func deepest(nodes []ui.TestNode, x, y int, skip func(n ui.TestNode) bool) (ui.TestNode, bool) {
	fx, fy := float32(x)+0.5, float32(y)+0.5
	var best ui.TestNode
	least := float32(math.MaxFloat32)
	for _, n := range nodes {
		r := n.Bounds
		if fx < r.X || fy < r.Y || fx >= r.X+r.W || fy >= r.Y+r.H {
			continue
		}
		if skip != nil && skip(n) {
			return n, true
		}
		if a := r.W * r.H; a < least {
			least, best = a, n
		}
	}
	return best, false
}

// bitmapNode tells the nodes whose bitmap content the test skips: images.
func bitmapNode(n ui.TestNode) bool { return n.Role == ui.RoleImage }

// knobNode tells the nodes that draw a knob, white over its black shadow
// (the neutral materials): sliders, track bars and switches.
func knobNode(n ui.TestNode) bool { return n.Role == ui.RoleSlider || n.Role == ui.RoleSwitch }

// inKnob reports whether a node holding the pixel (x, y), the deepest or one
// around it, draws a knob.
func inKnob(nodes []ui.TestNode, x, y int) bool {
	fx, fy := float32(x)+0.5, float32(y)+0.5
	for _, n := range nodes {
		r := n.Bounds
		if knobNode(n) && fx >= r.X && fy >= r.Y && fx < r.X+r.W && fy < r.Y+r.H {
			return true
		}
	}
	return false
}

// knobBlend reports whether c is what a knob's edge paints: within
// sentinelTolerance of the segment from white or black to black, white or
// a sentinel (a gray, or white or the shadow over a little of the track).
// The segment's far end barely moves with the tokens, so the pixel does
// not either.
func (s *sentinelSkins) knobBlend(c ui.Color) bool {
	for _, end := range append([]ui.Color{white, black}, s.sents...) {
		for _, near := range []ui.Color{white, black} {
			if toSegment(c, near, end) <= sentinelTolerance {
				return true
			}
		}
	}
	return false
}

// toSegment is the distance, in 0-255 RGB, of c from the segment ab.
func toSegment(c, a, b ui.Color) float64 {
	f := func(x ui.Color) [3]float64 { return [3]float64{float64(x.R), float64(x.G), float64(x.B)} }
	p, pa, pb := f(c), f(a), f(b)
	var ab, ap [3]float64
	var l, d float64
	for i := range 3 {
		ab[i], ap[i] = pb[i]-pa[i], p[i]-pa[i]
		l += ab[i] * ab[i]
		d += ab[i] * ap[i]
	}
	k := 0.0
	if l > 0 {
		k = min(max(d/l, 0), 1)
	}
	var e float64
	for i := range 3 {
		v := p[i] - (pa[i] + k*ab[i])
		e += v * v
	}
	return math.Sqrt(e)
}

// still draws what tt shows under skin A and under skin B, and returns the
// pixels inside area (all of the window when empty) that are the same in
// both and neither white nor black, one per color and node. It fails the
// test when the two frames do not lay out alike.
func (s *sentinelSkins) still(t *testing.T, tt *widget.Tester, area ui.Rect) []miss {
	t.Helper()
	s.use(t, false)
	tt.Frame()
	imgA, nodes := tt.Image(), tt.Nodes()
	s.use(t, true)
	tt.Frame()
	imgB, nodesB := tt.Image(), tt.Nodes()
	if len(nodes) != len(nodesB) {
		t.Fatalf("%d nodes under A, %d under B", len(nodes), len(nodesB))
	}
	for i := range nodes {
		if nodes[i].Bounds != nodesB[i].Bounds || nodes[i].Label != nodesB[i].Label {
			t.Fatalf("node %d is %q %v under A, %q %v under B", i, nodes[i].Label, nodes[i].Bounds, nodesB[i].Label, nodesB[i].Bounds)
		}
	}
	b := imgA.Bounds()
	if area.W == 0 {
		area = ui.Rect{W: float32(b.Dx()), H: float32(b.Dy())}
	}
	seen := map[string]bool{}
	var out []miss
	for y := max(int(area.Y), 0); y < int(area.Y+area.H) && y < b.Dy(); y++ {
		for x := max(int(area.X), 0); x < int(area.X+area.W) && x < b.Dx(); x++ {
			a := colorAt(imgA, x, y)
			if dist(a, colorAt(imgB, x, y)) > sentinelTolerance || dist(a, white) <= sentinelTolerance || dist(a, black) <= sentinelTolerance {
				continue
			}
			n, skipped := deepest(nodes, x, y, bitmapNode)
			if skipped || s.knobBlend(a) && inKnob(nodes, x, y) {
				continue
			}
			if key := fmt.Sprint(a, n.ID); !seen[key] {
				seen[key] = true
				out = append(out, miss{a, x, y, n})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].node.Label < out[j].node.Label })
	return out
}

// report fails the test with the misses, at most 40 lines.
func report(t *testing.T, dark bool, ms []miss) {
	t.Helper()
	for i, m := range ms {
		if i == 40 {
			t.Errorf("dark=%v: %d misses more", dark, len(ms)-40)
			break
		}
		t.Errorf("dark=%v: %v does not move with the tokens", dark, m)
	}
}

// What the theme alone paints moves with the tokens: a bordered plain
// button, and the selected row of a light and a dark DataGridView, under
// each built-in skin's metrics and looks.
func TestSentinelRule(t *testing.T) { forEachBuiltin(t, sentinelRule) }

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

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// Literals planted in the gallery's form are each reported, naming their
// node: a panel in the plain accent, a 1 px literal gray border around a box
// of a sentinel, square and rounded, 20 seeded random fills, and a label in
// a literal red (thin text: logged when it slips through, a known hole);
// under each built-in skin's metrics and looks.
func TestSentinelRuleCatchesPlantedLiterals(t *testing.T) { forEachBuiltin(t, sentinelPlanted) }

func sentinelPlanted(t *testing.T, base *Skin) {
	s := newSentinelSkins(t, base)
	planted := widget.FlowPanel(8).Add(
		widget.Button("").SetAccessibleName("planted panel").Background(ui.Hex("#2563eb")).SetSize(60, 24),
		widget.Label("Planted text").TextColor(ui.Hex("#dc2626")),
		widget.Button("").SetAccessibleName("planted border").Background(s.sents[0]).Border(1, ui.Hex("#71717a")).SetSize(40, 24),
		widget.Button("").SetAccessibleName("planted corner").Background(s.sents[0]).Border(1, ui.Hex("#71717a")).Radius(6).SetSize(40, 24),
		// A gray, which only a knob may paint.
		widget.Button("").SetAccessibleName("planted gray").Background(ui.Hex("#808080")).SetSize(40, 24),
		// And a near white, what a knob's edge over its track is.
		widget.Button("").SetAccessibleName("planted near white").Background(ui.RGB(255, 251, 251)).SetSize(40, 24),
	)
	want := []string{"planted panel", "planted border", "planted corner", "planted gray", "planted near white"}
	// Both are what a knob may paint (the near white is a track bar's knob
	// edge on Windows' CI), so only where they are tells them from literals.
	for _, c := range []ui.Color{ui.Hex("#808080"), ui.RGB(255, 251, 251)} {
		if !s.knobBlend(c) {
			t.Errorf("%v is no knob blend", c)
		}
	}
	rng := rand.New(rand.NewPCG(3, 4))
	for i := 0; i < 20; {
		c := ui.Color{R: uint8(rng.IntN(256)), G: uint8(rng.IntN(256)), B: uint8(rng.IntN(256)), A: 255}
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

// Every pixel of every control of the gallery, light and dark, moves when
// the tokens move, but white and black: no control paints a color the skin
// does not give it; under each built-in skin's metrics and looks.
func TestSentinelSkinReachesEveryPixel(t *testing.T) { forEachBuiltin(t, sentinelEveryPixel) }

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
