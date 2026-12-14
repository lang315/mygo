package skin

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/internal/allocrun"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// Tailwind's 600s (and two others), as tw gives them: the sentinel looks'
// colors, none of them a color Calm paints.
var (
	red600     = style.Hex("#dc2626")
	orange600  = style.Hex("#ea580c")
	amber600   = style.Hex("#d97706")
	yellow600  = style.Hex("#ca8a04")
	lime600    = style.Hex("#65a30d")
	green600   = style.Hex("#16a34a")
	emerald600 = style.Hex("#059669")
	teal600    = style.Hex("#0d9488")
	cyan600    = style.Hex("#0891b2")
	sky600     = style.Hex("#0284c7")
	pink600    = style.Hex("#db2777")
	rose600    = style.Hex("#e11d48")
	indigo600  = style.Hex("#4f46e5")
	violet600  = style.Hex("#7c3aed")
	purple600  = style.Hex("#9333ea")
	fuchsia600 = style.Hex("#c026d3")
	red800     = style.Hex("#991b1b")
)

// sentinelLooks is a look for every kind, each its own color; the open tab
// is pink.
var sentinelLooks = Looks{
	Button: "bg-red-600", ToolButton: "bg-orange-600", Field: "bg-amber-600", ComboBox: "bg-yellow-600",
	CheckBox: "bg-lime-600", RadioButton: "bg-green-600", GroupBox: "bg-emerald-600", Card: "bg-teal-600",
	TabStrip: "bg-cyan-600", TabHeader: "bg-sky-600 selected:bg-pink-600", GridHeader: "bg-rose-600",
	ToolStrip: "bg-indigo-600", StatusStrip: "bg-violet-600", MenuBar: "bg-purple-600", HeaderBar: "bg-fuchsia-600",
}

func looksSentinel() *Skin { return Calm.WithLooks(sentinelLooks) }

// countColor counts the pixels of r that are c exactly.
func countColor(tt *widget.Tester, r ui.Rect, c style.Color) int {
	img := tt.Image()
	n := 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if colorAt(img, x, y) == c {
				n++
			}
		}
	}
	return n
}

type lookRow struct{ ID, Name string }

// leastLook is the pixels of its color a look must paint: more than a
// border's or a fringe's.
const leastLook = 60

// nodeRect returns the bounds of the first node of role r that pick
// accepts, failing the test without one.
func nodeRect(t *testing.T, tt *widget.Tester, r ui.AccessRole, pick func(ui.Rect) bool) ui.Rect {
	t.Helper()
	for _, n := range tt.Nodes() {
		if n.Role == r && (pick == nil || pick(n.Bounds)) {
			return n.Bounds
		}
	}
	t.Fatalf("no %v node", r)
	return ui.Rect{}
}

// roleBox is the box typed into of a control whose node of role r it is.
func roleBox(r ui.AccessRole) func(*testing.T, *widget.Tester) []ui.Rect {
	return func(t *testing.T, tt *widget.Tester) []ui.Rect { return []ui.Rect{nodeRect(t, tt, r, nil)} }
}

// domainBox is a DomainUpDown's field: the control left of its stepper.
func domainBox(t *testing.T, tt *widget.Tester) []ui.Rect {
	s := nodeRect(t, tt, ui.RoleStepper, nil)
	return []ui.Rect{{X: 0, Y: s.Y, W: s.X, H: s.H}}
}

// dateTimeBoxes are a DateTimePicker's two fields: the date's button and
// the time's group after it.
func dateTimeBoxes(t *testing.T, tt *widget.Tester) []ui.Rect {
	date := nodeRect(t, tt, ui.RolePopUpButton, nil)
	tm := nodeRect(t, tt, ui.RoleGroup, func(r ui.Rect) bool { return r.X > date.X+date.W && r.H >= date.H-1 })
	return []ui.Rect{date, tm}
}

// Looks with dark: resolve in the dark appearance, and their sizes are DIPs
// or theme units as tw gives them, at text scale 1.5 too.
func TestLooksDarkAndScale(t *testing.T) {
	s := Calm.WithLooks(Looks{Button: "bg-red-600 dark:bg-red-800 h-12"})
	for _, dark := range []bool{false, true} {
		for _, scale := range []float32{1, 1.5} {
			t.Run(fmt.Sprintf("%s-%g", appearance(dark), scale), func(t *testing.T) {
				tt := showSkin(t, widget.VBox(8).Add(widget.Button("Go")), 400, 200, s, dark, scale)
				b := tt.Find(widget.ByLabel("Go")).Bounds()
				want := red600
				if dark {
					want = red800
				}
				if got := colorAt(tt.Image(), int(b.X)+4, int(b.Y+b.H/2)); got != want {
					t.Errorf("the button paints %v, want %v", got, want)
				}
				if b.H < 47.5 || b.H > 48.5 {
					t.Errorf("the button is %v high, want h-12's 48", b.H)
				}
			})
		}
	}
}

// A skin's look reaches the control of its kind, in both appearances, and goes
// with the skin.
func TestLooksReachEveryKind(t *testing.T) {
	whole := ui.Rect{W: 600, H: 400}
	for _, dark := range []bool{false, true} {
		t.Run("Button-"+appearance(dark), func(t *testing.T) {
			tt := showSkin(t, widget.VBox(8).Add(widget.Button("Go")), 600, 400, looksSentinel(), dark, 1)
			r := nodeRect(t, tt, ui.RoleButton, nil)
			if n, want := countColor(tt, r, red600), max(int(r.W*r.H)/2, leastLook); n < want {
				t.Errorf("the box %v has %d pixels of the look's %v, want at least %d", r, n, red600, want)
			}
			Use(Calm)
			tt.Frame()
			if n := countColor(tt, whole, red600); n != 0 {
				t.Errorf("under Calm, %d pixels of the look's %v: the test sees no change", n, red600)
			}
		})
	}
}

// The control's own styles win over its look: Apply's, and its methods over
// those.
func TestLooksPrecedence(t *testing.T) {
	s := Calm.WithLooks(Looks{Button: "bg-red-600"})
	for _, dark := range []bool{false, true} {
		t.Run(appearance(dark), func(t *testing.T) {
			accent := Calm.Tokens(dark).Accent.Base
			applied := widget.Button("Applied").Apply(widget.NewStyle().Background(widget.RoleAccent))
			own := widget.Button("Own").Apply(widget.NewStyle().Background(widget.RoleAccent)).Background(style.Hex("#123456"))
			tt := showSkin(t, widget.VBox(8).Add(applied, own), 600, 400, s, dark, 1)
			at := func(r ui.Rect) style.Color { return colorAt(tt.Image(), int(r.X)+3, int(r.Y+r.H/2)) }
			if got := at(tt.Find(widget.ByLabel("Applied")).Bounds()); got != accent {
				t.Errorf("an Apply'd accent under a red look paints %v, want the accent %v", got, accent)
			}
			if got := at(tt.Find(widget.ByLabel("Own")).Bounds()); got != style.Hex("#123456") {
				t.Errorf("the button's own Background paints %v, want #123456", got)
			}
		})
	}
}

// Without looks a skin paints its tokens alone.
func TestNoLooksNoChange(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(appearance(dark), func(t *testing.T) {
			face := style.Hex("#ffffff")
			if dark {
				face = style.Hex("#262a30")
			}
			tt := showSkin(t, widget.VBox(8).Add(widget.Button("Go")), 600, 500, Calm, dark, 1)
			b := tt.Find(widget.ByLabel("Go")).Bounds()
			if got := colorAt(tt.Image(), int(b.X)+4, int(b.Y+b.H/2)); got != face {
				t.Errorf("the button paints %v, want %v", got, face)
			}
		})
	}
}

// A frame in which nothing changed allocates nothing with every look on.
func TestLooksAllocs(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	look := widget.NewStyle().Padding(1).Radius(1).Background(widget.RoleSurface).
		Hover(widget.NewStyle().Background(widget.RoleSurfaceHover))
	for _, styled := range []bool{false, true} {
		t.Run(fmt.Sprintf("styled-%v", styled), func(t *testing.T) {
			box := widget.VBox(2)
			for i := range 100 {
				if i%3 == 0 {
					box.Add(widget.Label(fmt.Sprintf("Label %d", i)))
					continue
				}
				b := widget.Button(fmt.Sprintf("Button %d", i))
				if styled {
					b.Apply(look)
				}
				box.Add(b)
			}
			tt := widget.NewTester(t, box, 1280, 800)
			Use(looksSentinel())
			for range 10 {
				tt.Frame()
			}
			if n := allocrun.Least(30, tt.Frame); n != 0 {
				t.Errorf("%v allocations in a frame with every look on, want 0", n)
			}
		})
	}
}
