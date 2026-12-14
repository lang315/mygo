//go:build widget_unported

package skin

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// The icons of a TextBox, a DataGridView, a ListBox, a TreeView and a small
// icon ListView are the skin's Icon at the text scale, and 16 without a
// skin; a ListView's large icons keep their SetIconSize.
func TestIconsTakeTheSkinUnported(t *testing.T) {
	green := solid(iconGreen)
	img := func(*iconRow) *ui.Bitmap { return green }
	rows := []iconRow{{"1", "Ada"}}
	key := func(r *iconRow) string { return r.ID }
	name := func(r *iconRow) string { return r.Name }
	cases := []struct {
		name string
		make func() widget.Control
	}{
		{"TreeView", func() widget.Control {
			return widget.TreeView(key, name).SetImage(img).SetRoots(rows).SetSize(0, 200)
		}},
		{"ListView", func() widget.Control {
			return widget.ListView(key, widget.Column[iconRow]{Title: "Name", Text: name}).SetImage(img).
				SetView(widget.ViewSmallIcon).SetRows(rows).SetSize(0, 200)
		}},
	}
	whole := ui.Rect{W: 600, H: 400}
	for _, c := range cases {
		for _, dark := range []bool{false, true} {
			for _, scale := range []float32{1, 1.5} {
				t.Run(fmt.Sprintf("%s-%s-%g", c.name, appearance(dark), scale), func(t *testing.T) {
					tt := showSkin(t, c.make(), 600, 400, readerSentinel(), dark, scale)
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
	}
	// Large icons keep the size the app set.
	lv := widget.ListView(key, widget.Column[iconRow]{Title: "Name", Text: name}).SetImage(img).
		SetView(widget.ViewLargeIcon).SetIconSize(40).SetRows(rows).SetSize(0, 200)
	tt := showSkin(t, lv, 600, 400, readerSentinel(), false, 1.5)
	if got := iconRun(tt, whole); !sideOf(got, 40) {
		t.Errorf("a large icon of SetIconSize(40) is %v wide under the sentinel skin, want 40", got)
	}
}

// The rows a DataGridView keeps from frame to frame show the new icon side
// in the frame after a skin switch: none stays at the old one.
func TestIconsRepaintKeptRows(t *testing.T) {
	green := solid(iconGreen)
	var rows []iconRow
	for i := range 50 {
		rows = append(rows, iconRow{fmt.Sprint(i), fmt.Sprint("Row ", i)})
	}
	key := func(r *iconRow) string { return r.ID }
	col := widget.Column[iconRow]{Title: "Name", Text: func(r *iconRow) string { return r.Name },
		Image: func(*iconRow) *ui.Bitmap { return green }}
	for _, c := range []struct {
		name string
		w    widget.Control
	}{
		{"DataGridView", widget.DataGridView(key, col).SetRows(rows).SetSize(0, 360)},
		{"ListView", widget.ListView(key, col).SetView(widget.ViewSmallIcon).SetRows(rows).SetSize(0, 360)},
	} {
		t.Run(c.name, func(t *testing.T) {
			tt := showSkin(t, c.w, 600, 400, Calm, false, 1)
			tt.Settle()
			if runs := iconRuns(tt, ui.Rect{W: 600, H: 400}); len(runs) < 5*16 || slices.Max(runs) > 17 {
				t.Fatalf("with Calm, %d rows of icon pixels, the widest %d: want many, 16 wide", len(runs), slices.Max(runs))
			}
			Use(readerSentinel())
			tt.Settle()
			runs := iconRuns(tt, ui.Rect{W: 600, H: 400})
			if len(runs) < 5*23 {
				t.Fatalf("%d rows of icon pixels, want several icons", len(runs))
			}
			for _, w := range runs {
				if !sideOf(float32(w), 23) {
					t.Fatalf("a row of an icon's pixels is %d wide, want 23: a kept row is stale", w)
				}
			}
		})
	}
}

// The rows a ListView keeps take the new icon side when the text scale
// changes under a skin.
func TestListViewKeptRowsFollowTheTextScale(t *testing.T) {
	green := solid(iconGreen)
	var rows []iconRow
	for i := range 50 {
		rows = append(rows, iconRow{fmt.Sprint(i), fmt.Sprint("Row ", i)})
	}
	lv := widget.ListView(func(r *iconRow) string { return r.ID }, widget.Column[iconRow]{Title: "Name",
		Text: func(r *iconRow) string { return r.Name }, Image: func(*iconRow) *ui.Bitmap { return green }}).
		SetView(widget.ViewSmallIcon).SetRows(rows).SetSize(0, 360)
	tt := showSkin(t, lv, 600, 400, readerSentinel(), false, 1)
	tt.Settle()
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Settle()
	runs := iconRuns(tt, ui.Rect{W: 600, H: 400})
	if len(runs) < 3*34 {
		t.Fatalf("%d rows of icon pixels, want several icons", len(runs))
	}
	for _, w := range runs {
		if !sideOf(float32(w), 34.5) {
			t.Fatalf("a row of an icon's pixels is %d wide, want 34.5: a kept row is stale", w)
		}
	}
}

// A ListView in the list view gives an item room for the skin's icon and
// its margin, over the row height.
func TestListViewRowsFitTheIcon(t *testing.T) {
	green := solid(iconGreen)
	rows := []iconRow{{"1", "Ada"}, {"2", "Grace"}}
	lv := widget.ListView(func(r *iconRow) string { return r.ID }, widget.Column[iconRow]{Title: "Name",
		Text: func(r *iconRow) string { return r.Name }, Image: func(*iconRow) *ui.Bitmap { return green }}).
		SetView(widget.ViewList).SetRows(rows).SetSize(0, 300)
	tt := showSkin(t, lv, 600, 400, readerSentinel(), false, 1)
	// The item's text fills its height.
	for _, s := range []string{"Ada", "Grace"} {
		if r, ok := tt.Tester.Find(s); !ok || r.H < 31-0.01 {
			t.Errorf("the item %q is %v high, want at least the icon and its margin, 31", s, r.H)
		}
	}
}
