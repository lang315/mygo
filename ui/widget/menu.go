package widget

import (
	"image"
	"image/color"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is an item of a menu: Text, or a separator when Text is "".
// OnClick runs on the event goroutine when the user chooses it; an item
// with Children opens them as a submenu. Checked shows a check mark;
// Disabled greys the item out. Icon shows an SVG before the text, in the
// color of the text when it paints with currentColor only; IconPNG shows a
// PNG instead (32×32 pixels, shown at 16×16 points). Destructive marks an
// item that destroys, as Delete: it shows in the danger color and semibold
// where mygo draws the menu itself (Windows 11, the web), and as a normal
// item in native menus (macOS, Linux, Windows 10), which have no role for it.
// Shortcut shows a key by the item, as WinForms' ShortcutKeyDisplayString:
// it answers nothing, so give the form the same Form.Shortcut. The menus of
// MenuBar, MenuButton and ContextMenu show it; Form.SetMenuBar's native
// bar does not, as a key shown there is the system's to answer (MenuStrip's
// SetShortcut is).
type MenuItem struct {
	Text     string
	OnClick  func()
	Children []MenuItem
	Checked  bool
	Disabled bool
	Icon     *ui.SVG
	IconPNG  []byte
	Shortcut Shortcut

	Destructive bool
}

// Shortcut is a key with modifiers, as {ui.Ctrl, ui.KeyS}, which a menu item
// shows; the zero Shortcut is none.
type Shortcut struct {
	Mods ui.Modifiers
	Key  ui.Key
}

// buildMenu adds items to a ui menu, as it opens, posting the OnClick of the
// item chosen.
func buildMenu(m *ui.Menu, items []MenuItem) { addItems(m, items, false) }

// addItems is buildMenu; drawn, for a menu mygo draws, shows the text of an
// item without the "&" of its access key, which a native menu takes.
func addItems(m *ui.Menu, items []MenuItem, drawn bool) {
	dark := ui.Current().Theme().Dark
	for _, it := range items {
		text := it.Text
		if drawn {
			text, _, _ = parseMnemonic(text)
		}
		var item *ui.MenuItem
		switch {
		case it.Text == "":
			m.Separator()
			continue
		case len(it.Children) > 0:
			item = m.Submenu(text, func(m *ui.Menu) { addItems(m, it.Children, drawn) })
		default:
			item = m.Item(text).Shortcut(it.Shortcut.Mods, it.Shortcut.Key)
			if it.Checked { // as nativeMenu: an item not checked is a plain one, not a check box
				item.Checked(true)
			}
			if h := it.OnClick; h != nil {
				item.OnClick(func() { Post(h) })
			}
		}
		item.Disabled(it.Disabled)
		if it.Destructive {
			item.Danger()
		}
		if ic := it.icon(dark); ic != nil {
			item.Icon(ic)
		}
	}
}

// icon returns the icon of it in a light or a dark menu, nil for none.
func (it *MenuItem) icon(dark bool) *mygo.MenuIcon {
	switch {
	case it.IconPNG != nil:
		ic, _ := mygo.NewMenuIcon(it.IconPNG, false)
		return ic
	case it.Icon != nil:
		return svgMenuIcon(it.Icon, dark)
	}
	return nil
}

// nativeMenu makes mygo menu items of items, for a window's menu bar.
func nativeMenu(items []MenuItem) []*mygo.MenuItem {
	out := make([]*mygo.MenuItem, 0, len(items))
	for _, it := range items {
		if it.Text == "" {
			out = append(out, mygo.Separator())
			continue
		}
		mi := &mygo.MenuItem{Label: it.Text, Disabled: it.Disabled, Destructive: it.Destructive}
		switch {
		case len(it.Children) > 0:
			mi.Type, mi.Submenu = mygo.MenuItemSubmenu, nativeMenu(it.Children)
		case it.Checked:
			mi.Type, mi.Checked = mygo.MenuItemCheckbox, true
		}
		mi.Icon = it.icon(IsDark())
		if h := it.OnClick; h != nil {
			mi.Click = func(*mygo.MenuItem, *mygo.Window) { Post(h) }
		}
		out = append(out, mi)
	}
	return out
}

// svgIcons holds the menu icons made of SVGs, by SVG and theme: an icon is
// drawn and decoded once, not each time a menu is set.
var svgIcons sync.Map // svgIcon -> *mygo.MenuIcon

type svgIcon struct {
	svg  *ui.SVG
	dark bool
}

// svgMenuIcon returns the menu icon of s in the color of the text of the
// light or the dark theme, nil if it cannot be made.
// shortcut: entries stay as long as the program, one per SVG and theme used in a menu bar; an app that makes SVGs on the fly in menus should drop it.
func svgMenuIcon(s *ui.SVG, dark bool) *mygo.MenuIcon {
	key := svgIcon{s, dark}
	if ic, ok := svgIcons.Load(key); ok {
		return ic.(*mygo.MenuIcon)
	}
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	ic, err := mygo.NewMenuIconSVG(textSVG{s, t.Resolve(t.Text)}, s.OnlyCurrentColor())
	if err != nil {
		return nil
	}
	svgIcons.Store(key, ic)
	return ic
}

// textSVG is an SVG whose currentColor is text.
type textSVG struct {
	*ui.SVG
	text style.Color
}

func (s textSVG) Image(w, h int, _ color.Color) *image.RGBA {
	return s.SVG.Image(w, h, color.NRGBA{R: s.text.R, G: s.text.G, B: s.text.B, A: s.text.A})
}

// ContextMenu shows items in a menu when the widget is right-clicked; no
// items remove it. Set it again when the items change.
func (c *common[W]) ContextMenu(items ...MenuItem) *W {
	c.change(func() { c.menu, contextMenu = items, showContextMenu })
	return c.self
}

// contextMenu gives e, the element of b, its menu, set by ContextMenu: an app
// that gives none does not link the menus. Under mu.
var contextMenu func(b *core, e ui.Element)

func showContextMenu(b *core, e ui.Element) {
	e.ContextMenu(func(m *ui.Menu) {
		mu.Lock()
		items := b.menuOf()
		mu.Unlock()
		buildMenu(m, items)
	})
}

// menuOf returns the items of the menu b shows: its own, or once they are
// removed those of what holds it, as if it had none. Under mu.
func (b *core) menuOf() []MenuItem {
	if len(b.menu) > 0 {
		return b.menu
	}
	for _, h := range b.holders {
		if p := h.Value(); p != nil {
			if items := p.menuOf(); items != nil {
				return items
			}
		}
	}
	return nil
}

// MenuButtonWidget is a button that opens a menu.
type MenuButtonWidget struct {
	common[MenuButtonWidget]
	text  string
	items []MenuItem
}

// MenuButton makes a button showing text and an arrow, opening a menu.
func MenuButton(text string) *MenuButtonWidget {
	b := &MenuButtonWidget{text: text}
	b.init(b)
	b.control = true
	return b
}

func (b *MenuButtonWidget) SetText(s string) *MenuButtonWidget {
	b.change(func() { b.text = s })
	return b
}

// SetMenu sets the items of the menu; set it again when they change.
func (b *MenuButtonWidget) SetMenu(items ...MenuItem) *MenuButtonWidget {
	b.change(func() { b.items = items })
	return b
}

func (b *MenuButtonWidget) build(*ui.Context) ui.Element {
	mu.Lock()
	text := b.text
	mu.Unlock()
	return ui.MenuButton(text, func(m *ui.Menu) {
		mu.Lock()
		items := b.items
		mu.Unlock()
		buildMenu(m, items)
	})
}

// remake makes the button of a new text, which ui's takes once.
func (b *MenuButtonWidget) remake(_ *ui.Context, place func()) {
	ui.DynamicOn(read(&b.core, func() string { return b.text }), func(string) { place() })
}
