package skin

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// The halves of the skins' tests that read a DataGridView alone, beside the
// tagged ones, which show it with controls not ported yet.

// gridOf is a grid of one column, Name, of three rows.
func gridOf() *widget.DataGridViewWidget[sizeRow, string] {
	return widget.DataGridView(func(r *sizeRow) string { return r.ID },
		widget.Column[sizeRow]{Title: "Name", Text: func(r *sizeRow) string { return r.Name }},
	).SetRows([]sizeRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}).SetSize(0, 240)
}

// A grid's rows and header are as high as the skin says at its density and the
// text scale, and as before any skin after Use(nil).
func TestGridSizesByTheSkin(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	tt := widget.NewTester(t, widget.VBox(8).Add(gridOf()), 600, 700)
	tt.Frame()
	plainRows, plainHeader := gridHeights(t, tt)
	for _, c := range []struct {
		name        string
		s           *Skin
		scale       float32
		row, header float32
	}{
		{"Calm", Calm, 1, 30, 30}, {"Classic", Classic, 1, 26, 26}, {"HighContrast", HighContrast, 1, 30, 30},
		{"Compact Calm", Calm.WithDensity(Compact), 1, 26, 26}, {"Compact Calm at text scale 1.5", Calm.WithDensity(Compact), 1.5, 39, 39},
		{"Calm after Compact", Calm, 1, 30, 30},
	} {
		tt.SetPreferences(ui.Preferences{TextScale: c.scale})
		Use(c.s)
		tt.Frame()
		rows, header := gridHeights(t, tt)
		wantRows(t, "with "+c.name, rows, c.row)
		if !same(header, c.header) {
			t.Errorf("with %s, the header is %v high, want %v", c.name, header, c.header)
		}
		if same(rows[0], plainRows[0]) {
			t.Errorf("a row is %v plain and with %s: the test does not see the skin", rows[0], c.name)
		}
	}
	// The OS's text scale changing alone.
	Use(Calm)
	for _, scale := range []float32{1.5, 1} {
		tt.SetPreferences(ui.Preferences{TextScale: scale})
		tt.Frame()
		rows, header := gridHeights(t, tt)
		wantRows(t, "after the text scale changed", rows, 30*scale)
		if !same(header, 30*scale) {
			t.Errorf("at text scale %v the header is %v high, want %v", scale, header, 30*scale)
		}
	}
	if want := Classic.Tokens(false).RowHeight - 4; !same(want, 26) {
		t.Errorf("Classic's RowHeight less 4 is %v, want 26", want)
	}
	Use(nil)
	tt.Frame()
	rows, header := gridHeights(t, tt)
	wantRows(t, "after Use(nil)", rows, plainRows[0])
	if !same(header, plainHeader) {
		t.Errorf("after Use(nil), the header is %v high, want its plain %v", header, plainHeader)
	}
}

// The grid lines are within a row's least height: plain, under Calm and at a
// height of the app's own, its rows are as high with them as without. Only a row
// that its text makes higher, as large text does without a skin, is higher by
// the line.
func TestGridLinesAddNoHeight(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	for _, s := range []*Skin{nil, Calm} {
		for _, set := range []float32{0, 40} {
			for _, scale := range []float32{1, 1.5} {
				Use(s)
				show := func(lines bool) []float32 {
					tt := widget.NewTester(t, gridOf().SetRowHeight(set).SetGridLines(lines), 400, 300)
					tt.SetPreferences(ui.Preferences{TextScale: scale})
					tt.Frame()
					rows, _ := gridHeights(t, tt)
					return rows
				}
				want := show(false)[0]
				if s == nil && set == 0 && scale > 1 {
					want++
				}
				wantRows(t, fmt.Sprintf("with lines, skin %v, a height of %v and text at %v", s != nil, set, scale), show(true), want)
			}
		}
	}
}

// The column header paints the GridHeader's look, light and dark, over at
// least half its cell, and none of it under Calm.
func TestGridHeaderLookReachesTheHeader(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(appearance(dark), func(t *testing.T) {
			tt := showSkin(t, widget.VBox(8).Add(lookGrid(3, nil)), 600, 400, looksSentinel(), dark, 1)
			head := nodeOf(t, tt, ui.RoleColumnHeader, "Name")
			if n, want := countColor(tt, head, rose600), int(head.W*head.H)/2; n < want {
				t.Errorf("the column header cell %v has %d pixels of the look's color, want at least half, %d", head, n, want)
			}
			Use(Calm)
			tt.Frame()
			if n := countColor(tt, ui.Rect{W: 600, H: 400}, rose600); n != 0 {
				t.Errorf("under Calm, %d pixels of the look's color: the test sees no change", n)
			}
		})
	}
}

// Classic's grid header cell is filled with Chrome and ends in a BorderStrong
// line.
func TestClassicGridHeader(t *testing.T) {
	type row struct{ ID, Name, Note string }
	for _, dark := range []bool{false, true} {
		t.Run(appearance(dark), func(t *testing.T) {
			tk := Classic.Tokens(dark)
			grid := widget.DataGridView(func(r *row) string { return r.ID },
				widget.Column[row]{Title: "Name", Text: func(r *row) string { return r.Name }},
				widget.Column[row]{Title: "Note", Text: func(r *row) string { return r.Note }},
			).SetRows([]row{{"1", "Ada", "a"}}).SetSize(0, 100)
			tt := showSkin(t, widget.VBox(8).Add(grid), 600, 400, Classic, dark, 1)
			img := tt.Image()
			near := func(c, want style.Color) bool { return dist(c, want) <= 3 }
			head := nodeOf(t, tt, ui.RoleColumnHeader, "Name")
			if c := colorAt(img, int(head.X)+4, int(head.Y+head.H/2)); !near(c, tk.Chrome) {
				t.Errorf("the grid header cell is %v, want Chrome %v", c, tk.Chrome)
			}
			if c := colorAt(img, int(head.X+head.W)-1, int(head.Y+head.H/2)); !near(c, tk.BorderStrong) {
				t.Errorf("the grid header cell's right edge is %v, want BorderStrong %v", c, tk.BorderStrong)
			}
		})
	}
}

// The icons of a grid are the skin's Icon at the text scale, and 16 without a
// skin, in the rows kept from frame to frame too.
func TestGridIconsTakeTheSkin(t *testing.T) {
	green := solid(iconGreen)
	var many []iconRow
	for i := range 50 {
		many = append(many, iconRow{fmt.Sprint(i), fmt.Sprint("Row ", i)})
	}
	grid := func(rows []iconRow, h float32) widget.Control {
		return widget.DataGridView(func(r *iconRow) string { return r.ID },
			widget.Column[iconRow]{Title: "Name", Text: func(r *iconRow) string { return r.Name }, Image: func(*iconRow) *ui.Bitmap { return green }},
		).SetRows(rows).SetSize(0, h)
	}
	whole := ui.Rect{W: 600, H: 400}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float32{1, 1.5} {
			t.Run(fmt.Sprintf("%s-%g", appearance(dark), scale), func(t *testing.T) {
				tt := showSkin(t, grid(many[:1], 200), 600, 400, readerSentinel(), dark, scale)
				if got, want := iconRun(tt, whole), 23*scale; !sideOf(got, want) {
					t.Errorf("with the sentinel skin the icon is %v wide, want %v", got, want)
				}
				Use(nil)
				tt.Frame()
				if got := iconRun(tt, whole); !sideOf(got, 16) {
					t.Errorf("after Use(nil) the icon is %v wide, want 16", got)
				}
			})
		}
	}
	tt := showSkin(t, grid(many, 360), 600, 400, Calm, false, 1)
	tt.Settle()
	if runs := iconRuns(tt, whole); len(runs) < 5*16 || slices.Max(runs) > 17 {
		t.Fatalf("with Calm, %d rows of icon pixels, the widest %d: want many, 16 wide", len(runs), slices.Max(runs))
	}
	Use(readerSentinel())
	tt.Settle()
	runs := iconRuns(tt, whole)
	if len(runs) < 5*23 {
		t.Fatalf("%d rows of icon pixels, want several icons", len(runs))
	}
	for _, w := range runs {
		if !sideOf(float32(w), 23) {
			t.Fatalf("a row of an icon's pixels is %d wide, want 23: a kept row is stale", w)
		}
	}
}

// The grid's own row height wins over the skin's, which still sizes its
// header.
func TestSetRowHeightWinsOverSkin(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	grid := widget.DataGridView(func(r *sizeRow) string { return r.ID },
		widget.Column[sizeRow]{Title: "Name", Text: func(r *sizeRow) string { return r.Name }},
	).SetRows([]sizeRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}).SetRowHeight(24).SetSize(0, 180)
	tt := widget.NewTester(t, widget.VBox(8).Add(grid), 600, 400)
	tt.Frame()
	rows, plainHeader := gridHeights(t, tt)
	wantRows(t, "without a skin, with SetRowHeight(24)", rows, 24)
	Use(Calm)
	tt.Frame()
	rows, header := gridHeights(t, tt)
	wantRows(t, "with Calm and SetRowHeight(24)", rows, 24)
	if !same(header, 30) {
		t.Errorf("with Calm and SetRowHeight(24), the header is %v high, want 30", header)
	}
	Use(nil)
	tt.Frame()
	if _, h := gridHeights(t, tt); !same(h, plainHeader) {
		t.Errorf("after Use(nil), the header is %v high, want its plain %v", h, plainHeader)
	}
}

// The rows a grid keeps from frame to frame (RowVersion) take the skin's
// row height in the frame after Use, and their plain one after Use(nil).
func TestKeptRowsResizeOnUse(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	var builds atomic.Int32
	grid := widget.DataGridView(func(r *sizeRow) string { return r.ID },
		widget.Column[sizeRow]{Title: "Name", Text: func(r *sizeRow) string { builds.Add(1); return r.Name }},
	).SetRows([]sizeRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}).SetSize(0, 180)
	note := widget.Label("one")
	tt := widget.NewTester(t, widget.VBox(8).Add(note, grid), 600, 400)
	tt.Frame()
	builds.Store(0)
	note.SetText("two") // the window builds again, the rows need not
	tt.Frame()
	if !tt.HasText("two") {
		t.Fatal("the label did not change: the window did not build again")
	}
	if n := builds.Load(); n != 0 {
		t.Fatalf("a frame that changed only a label built %d cells: the grid keeps no rows, and the test sees nothing", n)
	}
	plain, _ := gridHeights(t, tt)
	Use(Calm)
	tt.Frame()
	rows, _ := gridHeights(t, tt)
	wantRows(t, "after Use(Calm)", rows, 30)
	Use(nil)
	tt.Frame()
	rows, _ = gridHeights(t, tt)
	wantRows(t, "one frame after Use(nil)", rows, plain[0])
	if same(plain[0], 30) {
		t.Errorf("the plain row is 30, as Calm's: the test does not see the skin")
	}
	Use(Calm.WithPalette(Teal))
	tt.Frame()
	rows, _ = gridHeights(t, tt)
	wantRows(t, "after Use(Calm.WithPalette(Teal))", rows, 30)
}

// The rows a grid keeps take the row height of a skin made with New, after
// Calm's.
func TestKeptRowsResizeOnNew(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	var builds atomic.Int32
	grid := widget.DataGridView(func(r *sizeRow) string { return r.ID },
		widget.Column[sizeRow]{Title: "Name", Text: func(r *sizeRow) string { builds.Add(1); return r.Name }},
	).SetRows([]sizeRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}).SetSize(0, 180)
	note := widget.Label("one")
	tt := widget.NewTester(t, widget.VBox(8).Add(note, grid), 600, 400)
	Use(Calm)
	tt.Frame()
	rows, _ := gridHeights(t, tt)
	wantRows(t, "after Use(Calm)", rows, 30)
	builds.Store(0)
	note.SetText("two")
	tt.Frame()
	if n := builds.Load(); n != 0 {
		t.Fatalf("a frame that changed only a label built %d cells: the grid keeps no rows, and the test sees nothing", n)
	}
	l, d := Calm.Tokens(false), Calm.Tokens(true)
	l.RowHeight, d.RowHeight = 40, 40
	Use(New("Tall", l, d))
	tt.Frame()
	rows, _ = gridHeights(t, tt)
	wantRows(t, "after Use(New) with RowHeight 40", rows, 40)
	if l, d := skinhook.Get(false), skinhook.Get(true); l == nil || d == nil || l.RowHeight != 40 || d.RowHeight != 40 {
		t.Errorf("the hook's tokens are %p and %p, want the new skin's, RowHeight 40", l, d)
	}
}

func lookGrid(n int, builds *atomic.Int32) *widget.DataGridViewWidget[lookRow, string] {
	var rows []lookRow
	for i := range n {
		rows = append(rows, lookRow{fmt.Sprint(i), fmt.Sprint("Row ", i)})
	}
	return widget.DataGridView(func(r *lookRow) string { return r.ID },
		widget.Column[lookRow]{Title: "Name", Text: func(r *lookRow) string {
			if builds != nil {
				builds.Add(1)
			}
			return r.Name
		}},
	).SetRows(rows).SetSize(0, 360)
}

// A DataGridView whose rows are kept from frame to frame paints the new
// skin's Chrome in its header in the frame after Use, through a GridHeader
// look of bg-chrome.
func TestGridHeaderLookFollowsUse(t *testing.T) {
	t.Cleanup(func() { Use(nil) })
	skinWith := func(name string, chrome style.Color) *Skin {
		l, d := Calm.Tokens(false), Calm.Tokens(true)
		l.Chrome, d.Chrome = chrome, chrome
		return New(name, l, d).WithLooks(Looks{GridHeader: "bg-chrome"})
	}
	a, b := skinWith("A", style.Hex("#a10001")), skinWith("B", style.Hex("#0001b1"))
	var builds atomic.Int32
	grid := lookGrid(50, &builds)
	note := widget.Label("one")
	tt := widget.NewTester(t, widget.VBox(8).Add(note, grid), 600, 400)
	Use(a)
	tt.Settle()
	builds.Store(0)
	note.SetText("two")
	tt.Frame()
	if n := builds.Load(); n != 0 {
		t.Fatalf("a frame that changed only a label built %d cells: the grid keeps no rows", n)
	}
	head := nodeOf(t, tt, ui.RoleColumnHeader, "Name")
	if n, want := countColor(tt, head, style.Hex("#a10001")), int(head.W*head.H)/2; n < want {
		t.Fatalf("under A the header has %d pixels of A's Chrome, want at least %d", n, want)
	}
	Use(b)
	tt.Frame()
	head = nodeOf(t, tt, ui.RoleColumnHeader, "Name")
	if n, want := countColor(tt, head, style.Hex("#0001b1")), int(head.W*head.H)/2; n < want {
		t.Errorf("one frame after Use(B) the header has %d pixels of B's Chrome, want at least %d", n, want)
	}
	if n := countColor(tt, head, style.Hex("#a10001")); n != 0 {
		t.Errorf("one frame after Use(B) the header still has %d pixels of A's Chrome", n)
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

// What the theme alone paints moves with the tokens: a bordered plain
// button, and the selected row of a light and a dark DataGridView, under
// each built-in skin's metrics and looks.
func TestSentinelRule(t *testing.T) { forEachBuiltin(t, sentinelRule) }

// A grid's header is as big as the skin's Label says, at the text scale, and
// as ui has it without a skin, after one: as wide as the title drawn so beside
// it. It keeps ui's weight, which the skin does not reach.
func TestGridHeaderTextTakesTheSkin(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, scale := range []float32{1, 1.5} {
			t.Run(fmt.Sprintf("%s-%g", appearance(dark), scale), func(t *testing.T) {
				size := ui.NewSignal(11.5 * scale)
				want := widget.Custom(func(*ui.Context) ui.Element {
					return ui.Column().Style(style.Height(50), style.NoShrink(true), style.Padding(10)).Children(func() {
						ui.Text("Name").Style(style.Dynamic(func() style.Attr { return style.FontSize(size.Get()) }), style.FontWeight(style.Semibold))
					})
				})
				tt := showSkin(t, widget.VBox(8).Add(want, gridOf()), 700, 500, roleSentinel(), dark, scale)
				check := func(state string) {
					t.Helper()
					head := nodeOf(t, tt, ui.RoleColumnHeader, "Name")
					ref := ui.Rect{X: head.X, W: head.W, H: 50}
					got, want := inkWidth(tt, head), inkWidth(tt, ref)
					if want < 20 || got-want > 1 || want-got > 1 {
						t.Errorf("%s: the header's text is %d wide, want %d as at the size %v", state, got, want, size.Peek())
					}
				}
				check("skinned")
				Use(nil)
				size.Set(ui.LightTheme().FontSize * scale)
				tt.Frame()
				check("plain")
			})
		}
	}
}

// inkWidth is how wide what is drawn at the start of r is, a row of text on an
// even ground.
func inkWidth(tt *widget.Tester, r ui.Rect) int {
	img := tt.Image()
	ground := img.RGBAAt(int(r.X)+2, int(r.Y)+4)
	first, last := -1, -1
	for x := int(r.X) + 2; x < int(r.X)+120; x++ {
		for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
			if dist(style.RGB(ground.R, ground.G, ground.B), colorAt(img, x, y)) > 40 {
				if last = x; first < 0 {
					first = x
				}
			}
		}
	}
	return last - first + 1
}

// A header with a ground of its own, as Classic's, goes to the grid's edge,
// over the rows' scroll bar, without grid lines too.
func TestClassicGridHeaderReachesTheEdge(t *testing.T) {
	tt := showSkin(t, gridOf(), 600, 400, Classic, false, 1)
	head, grid := nodeOf(t, tt, ui.RoleColumnHeader, "Name"), nodeOf(t, tt, ui.RoleTable, "")
	if head.X+head.W < grid.X+grid.W-1 {
		t.Errorf("the last column's header %v ends before the grid %v", head, grid)
	}
}

// The check boxes of a grid, of its header and rows, and of its filters, in a
// drop-down and in the strip under it, are of the skin's CheckSize, as a
// CheckBox is.
func TestGridCheckBoxesTakeTheCheckSize(t *testing.T) {
	l := Calm.Tokens(false)
	l.CheckSize = 24 // over the text's height, which a box with a label keeps
	g := widget.DataGridView(func(r *sizeRow) string { return r.ID },
		widget.Column[sizeRow]{Title: "Name", Text: func(r *sizeRow) string { return r.Name }, Filterable: true},
	).SetRows([]sizeRow{{"1", "Ada"}, {"2", "Grace"}, {"3", "Edsger"}}).CheckboxColumn().SetFilterDropDowns(true).SetFilterPanel(true).
		SetColumnFilter("Name", widget.ColumnFilter{Contains: "a"})
	tt := showSkin(t, g, 600, 400, New("Big", l, Calm.Tokens(true)), false, 1)
	tt.Find(widget.ByRole(ui.RoleButton).Label("Filter Name")).Click()
	tt.Frame()
	var labels []string
	for _, n := range tt.Nodes() {
		if n.Role != ui.RoleCheckBox {
			continue
		}
		labels = append(labels, n.Label)
		if !same(n.Bounds.H, 24) {
			t.Errorf("the check box %q is %v high, want 24", n.Label, n.Bounds.H)
		}
	}
	for _, want := range []string{"Check all", "Check Ada", `Name contains "a"`, "Grace"} {
		if !slices.Contains(labels, want) {
			t.Errorf("no check box %q among %q", want, labels)
		}
	}
}
