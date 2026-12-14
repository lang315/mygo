//go:build widget_unported

package skin

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// A theme of the app's with fields of its own for the roles: 1.0's theme has
// no such fields.
func TestSkinRolesThemeFields(t *testing.T) {
	tt := showSkin(t, roleLabels(), 300, 400, roleColorSentinel(), false, 1)
	Use(nil)
	th := ui.LightTheme()
	th.ControlBorder = style.Color{}
	th.ButtonBorder, th.RowHover, th.RowSelected = style.Hex("#c10011"), style.Hex("#c20012"), style.Hex("#c30013")
	ui.SetDefaultThemes(th, nil)
	t.Cleanup(func() { ui.SetDefaultThemes(nil, nil) })
	tt.Frame()
	want := map[string]style.Color{
		"chrome": style.Hex("#f4f4f5"), "border-strong": style.Hex("#d9d9de"),
		"control-border": style.Hex("#d9d9de"), // no ControlBorder: Border
		"button-border":  style.Hex("#c10011"), "row-hover": style.Hex("#c20012"), "row-selected": style.Hex("#c30013"),
		"info": style.Hex("#2563eb"),
	}
	for _, r := range skinRoles {
		if got := backgroundOf(t, tt, r.name); got != want[r.name] {
			t.Errorf("%s paints %v, want %v", r.name, got, want[r.name])
		}
	}
	// ButtonBorder unset, ControlBorder unset: Border.
	th.ButtonBorder = style.Color{}
	ui.SetDefaultThemes(th, nil)
	tt.Frame()
	if got := backgroundOf(t, tt, "button-border"); got != style.Hex("#d9d9de") {
		t.Errorf("button-border with neither border set paints %v, want Border #d9d9de", got)
	}
}

// A grid styled with RoleChrome, whose rows are kept from frame to frame,
// paints the new skin's Chrome under every row in the frame after Use.
//
// It does not hold a role read inside a kept row: the grid's style resolves
// in its own render every frame, and no widget API styles a cell yet. That
// case comes with S2b's GridHeader look (ui.ListState.HeaderCell).
func TestSkinRoleSwitchRepaints(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	skinWith := func(name string, chrome style.Color) *Skin {
		l, d := Calm.Tokens(false), Calm.Tokens(true)
		l.Chrome, d.Chrome = chrome, chrome
		return New(name, l, d)
	}
	a, b := skinWith("A", style.Hex("#a10001")), skinWith("B", style.Hex("#0001b1"))
	var builds atomic.Int32
	grid := widget.DataGridView(func(r *chromeRow) string { return r.ID },
		widget.Column[chromeRow]{Title: "Name", Text: func(r *chromeRow) string { builds.Add(1); return r.Name }},
	).SetRows([]chromeRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}).SetSize(0, 180)
	grid.Apply(widget.NewStyle().Background(widget.RoleChrome))
	note := widget.Label("one")
	tt := widget.NewTester(t, widget.VBox(8).Add(note, grid), 600, 400)
	Use(a)
	tt.Frame()
	builds.Store(0)
	note.SetText("two")
	tt.Frame()
	if n := builds.Load(); n != 0 {
		t.Fatalf("a frame that changed only a label built %d cells: the grid keeps no rows", n)
	}
	rowsPaint := func(when string, want style.Color) {
		t.Helper()
		seen := 0
		for _, n := range tt.Nodes() {
			if n.Role != ui.RoleRow || (n.Label != "Ada" && n.Label != "Grace" && n.Label != "Edsger") {
				continue
			}
			seen++
			r := n.Bounds
			if got := colorAt(tt.Image(), int(r.X+r.W)-8, int(r.Y+r.H/2)); got != want {
				t.Errorf("%s, row %q paints %v, want %v", when, n.Label, got, want)
			}
		}
		if seen != 3 {
			t.Fatalf("%s: %d rows, want 3", when, seen)
		}
	}
	rowsPaint("under A", style.Hex("#a10001"))
	Use(b)
	tt.Frame()
	rowsPaint("one frame after Use(B)", style.Hex("#0001b1"))
}
