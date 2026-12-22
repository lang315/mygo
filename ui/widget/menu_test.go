package widget

import (
	"bytes"
	"image"
	pngpkg "image/png"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestNativeMenuIcons(t *testing.T) {
	check := ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor"><path d="M20 6 9 17l-5-5"/></svg>`))
	var png bytes.Buffer
	if err := pngpkg.Encode(&png, image.NewRGBA(image.Rect(0, 0, 32, 32))); err != nil {
		t.Fatal(err)
	}
	items := nativeMenu([]MenuItem{
		{Text: "Svg", Icon: check},
		{Text: "Png", IconPNG: png.Bytes()},
		{Text: "Both", Icon: check, IconPNG: png.Bytes()},
		{Text: "Sub", Icon: check, Children: []MenuItem{{Text: "In"}}},
		{Text: "Bad", IconPNG: []byte("not a png")},
	})
	svg := svgMenuIcon(check, IsDark())
	if items[0].Icon == nil || items[0].Icon != svg {
		t.Errorf("Svg: icon %p, want the cached icon of the SVG %p", items[0].Icon, svg)
	}
	if items[1].Icon == nil || items[1].Icon == svg {
		t.Errorf("Png: icon %p, want one made of the PNG", items[1].Icon)
	}
	if items[2].Icon == nil || items[2].Icon == svg {
		t.Errorf("Both: the PNG must win, got %p", items[2].Icon)
	}
	if items[3].Icon != svg {
		t.Error("Sub: a submenu item lost its icon")
	}
	if items[4].Icon != nil {
		t.Error("Bad: bytes that are not a PNG made an icon")
	}
	if again := nativeMenu([]MenuItem{{Text: "Svg", Icon: check}}); again[0].Icon != svg {
		t.Error("the icon of an SVG is made again each time a menu is set, not once")
	}
}

func TestMenuButtonChoosesAnItem(t *testing.T) {
	chosen := make(chan string, 1)
	b := MenuButton("Sort by").SetMenu(
		MenuItem{Text: "Name", OnClick: func() { chosen <- "Name" }},
		MenuItem{},
		MenuItem{Text: "Date", Checked: true, OnClick: func() { chosen <- "Date" }},
	)
	tt := tester(t, b)
	r := find(t, tt, "Sort by")
	tt.Press(point(r.X+r.W/2, r.Y+r.H/2), 0)
	tt.Frame()
	if got := tt.Menu(); len(got) != 3 || got[1] != "-" {
		t.Fatalf("menu %q, want Name, -, Date", got)
	}
	tt.Release(point(r.X+r.W/2, r.Y+r.H/2))
	if err := tt.ChooseMenuItem("Date"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if s := received(t, chosen); s != "Date" {
		t.Fatalf("chose %q", s)
	}
}

func TestContextMenuOnALabelWithASubmenu(t *testing.T) {
	chosen := make(chan string, 1)
	l := Label("Report.pdf").ContextMenu(
		MenuItem{Text: "Open"},
		MenuItem{Text: "More", Children: []MenuItem{{Text: "Delete", OnClick: func() { chosen <- "Delete" }}}},
	)
	tt := tester(t, l)
	if err := tt.RightClick("Report.pdf"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.ChooseMenuItem("More", "Delete"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	received(t, chosen)
}

// buildMenu, which MenuButton and ContextMenu build their menus with, makes
// an item a check box item only while it is Checked, as nativeMenu does. The
// system's menus of a headless window show no roles, so a drawn menu, whose
// items assistive technology sees, shows what buildMenu made.
func TestBuildMenuMakesOnlyACheckedItemACheckBoxItem(t *testing.T) {
	items := []MenuItem{{Text: "Name"}, {Text: "Date", Checked: true}}
	tt := ui.NewTester(func() {
		ui.PopoverMenuButton("Sort by", func(m *ui.Menu) { buildMenu(m, items) })
	}, 400, 300)
	tt.Frame()
	if err := tt.Click("Sort by"); err != nil {
		t.Fatal(err)
	}
	roles := map[string]ui.AccessRole{}
	for _, n := range nodesOf(tt) {
		if n.Label == "Name" || n.Label == "Date" {
			roles[n.Label] = n.Role
		}
	}
	if roles["Name"] != ui.RoleMenuItem || roles["Date"] != ui.RoleMenuItemCheckBox {
		t.Errorf("Name has role %d (want menu item %d), Date %d (want check box item %d)", roles["Name"], ui.RoleMenuItem, roles["Date"], ui.RoleMenuItemCheckBox)
	}
}
