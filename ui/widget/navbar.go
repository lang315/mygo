package widget

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavBarWidget is a side panel of groups, each a header that opens and
// closes its items: an icon and a text, one of them selected, as the
// navigation pane of an app (DevExpress's NavBarControl).
type NavBarWidget struct {
	common[NavBarWidget]
	groups   []*navGroup
	keys     map[string]struct{}
	selected string
	onSelect func(key string)
}

// navGroup is a group of a NavBar: one with no title has no header and
// stays open.
type navGroup struct {
	title string
	open  mirror[bool]
	items []*navItem
}

// navItem is an item of a NavBar.
type navItem struct {
	key, text string
	icon      *ui.SVG
}

// NavBar creates a NavBar with no group.
func NavBar() *NavBarWidget {
	n := &NavBarWidget{}
	n.init(n)
	return n
}

// AddGroup adds a group titled title, open, after the others.
func (n *NavBarWidget) AddGroup(title string) *NavBarWidget {
	n.change(func() { n.addGroup(title) })
	return n
}

// addGroup adds an open group. Under mu.
func (n *NavBarWidget) addGroup(title string) {
	g := &navGroup{title: title}
	g.open.set(true)
	n.groups = append(n.groups, g)
}

// AddItem adds an item to the last group added: key names it, text shows
// beside icon (nil for none). Before any group it adds one with no title,
// which has no header and stays open. A key given twice panics.
func (n *NavBarWidget) AddItem(key, text string, icon *ui.SVG) *NavBarWidget {
	n.change(func() {
		if _, ok := n.keys[key]; ok {
			panic(fmt.Sprintf("widget: NavBar: duplicate key %q: a key stands for one item", key))
		}
		if n.keys == nil {
			n.keys = map[string]struct{}{}
		}
		n.keys[key] = struct{}{}
		if len(n.groups) == 0 {
			n.addGroup("")
		}
		it := &navItem{key: key, text: text, icon: icon}
		g := n.groups[len(n.groups)-1]
		g.items = append(g.items, it)
	})
	return n
}

// pick selects the item of key as the user clicked it, and runs OnSelect
// if that changed the selection.
func (n *NavBarWidget) pick(key string) {
	var fn func(string)
	n.change(func() {
		if n.selected == key {
			return
		}
		n.selected, fn = key, n.onSelect
	})
	if fn != nil {
		Post(func() { fn(key) })
	}
}

// Selected returns the key of the selected item, "" for none.
func (n *NavBarWidget) Selected() string { mu.Lock(); defer mu.Unlock(); return n.selected }

// SetSelected selects the item of key, firing no event; "" selects none,
// and a key that is not an item is ignored.
func (n *NavBarWidget) SetSelected(key string) *NavBarWidget {
	n.change(func() {
		if _, ok := n.keys[key]; ok || key == "" {
			n.selected = key
		}
	})
	return n
}

// OnSelect runs fn on the event goroutine with the key of the item the
// user selected, when it changes. A setter does not run it.
func (n *NavBarWidget) OnSelect(fn func(key string)) *NavBarWidget {
	n.change(func() { n.onSelect = fn })
	return n
}

// SetGroupOpen opens or closes the group of index i, in the order added.
func (n *NavBarWidget) SetGroupOpen(i int, open bool) *NavBarWidget {
	n.change(func() {
		if i >= 0 && i < len(n.groups) && n.groups[i].title != "" {
			n.groups[i].open.set(open)
		}
	})
	return n
}

// GroupOpen reports whether the group of index i is open.
func (n *NavBarWidget) GroupOpen(i int) bool {
	mu.Lock()
	defer mu.Unlock()
	if i < 0 || i >= len(n.groups) {
		return false
	}
	return n.groups[i].open.value // true for a group with no title, which SetGroupOpen leaves
}

func (n *NavBarWidget) build(c *ui.Context) ui.Element {
	acc := ui.AccordionBase()
	var first ui.Element // the first header, else the first item: what Focus and an access key focus
	n.takesFocusAt(acc.Root, func() ui.Element { return first })
	press, never := pressed(c), func() {}
	groups := read(&n.core, func() []*navGroup { return slices.Clone(n.groups) })
	acc.Root.Children(func() {
		ui.For(groups, func(g *navGroup) *navGroup { return g }, func(g *navGroup) {
			mu.Lock()
			i, title := slices.Index(n.groups, g), g.title // groups are only added: its index stays
			mu.Unlock()
			if title == "" {
				n.items(c, g, &first)
				return
			}
			open := g.open.signal(&n.core, "open"+strconv.Itoa(i))
			sec := acc.Item(open)
			// Its own name, as a LinkLabel's: in a row of Fields too.
			h := sec.Trigger.Label(title).OnChange(edited(&n.core, &g.open, open, &never)).OnPress(press)
			h.Style(style.Align(style.Center), style.Background(style.Palette.Surface),
				style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border), style.Dynamic(func() style.Attr {
					t := c.Theme()
					return style.Of(style.Gap(t.Space(2)), style.Padding(t.Space(2), t.Space(3)))
				}))
			if first == (ui.Element{}) {
				first = h
			}
			h.Children(func() {
				ui.Text(title).Style(style.Grow(1), style.MinWidth(0), style.FontWeight(600))
				ui.Icon(chevronDown).Style(style.TextColor(style.Palette.TextMuted), style.Dynamic(func() style.Attr {
					deg := 0
					if open.Get() {
						deg = 180
					}
					return style.Of(style.FontSize(c.Theme().Space(3)), style.Rotate(deg))
				}))
			})
			sec.Panel(func(ui.Element) { n.items(c, g, &first) })
		})
	})
	return acc.Root
}

// items makes the items of g; first, if unset, takes the first.
func (n *NavBarWidget) items(c *ui.Context, g *navGroup, first *ui.Element) {
	side := func() float32 { return 16 * c.Preferences().TextScale }
	rows := map[*navItem]ui.Element{} // the group's items made, which Up and Down move between
	// step moves the focus from it to the item by items after it in the group,
	// staying at its ends.
	step := func(it *navItem, by int) {
		mu.Lock()
		at := slices.Index(g.items, it) + by
		var to *navItem
		if at >= 0 && at < len(g.items) {
			to = g.items[at]
		}
		mu.Unlock()
		if e, ok := rows[to]; ok {
			e.Focus()
		}
	}
	ui.For(read(&n.core, func() []*navItem { return slices.Clone(g.items) }), func(it *navItem) *navItem { return it }, func(it *navItem) {
		e := ui.ButtonBase()
		rows[it] = e
		ui.OnCleanup(func() { delete(rows, it) })
		if *first == (ui.Element{}) {
			*first = e
		}
		chosen := read(&n.core, func() bool { return n.selected == it.key && n.selected != "" }) // "" is none, even for an item of key ""
		// ui's selected row: the accent, faded in a window not drawn as active,
		// or the skin's RowSelected.
		e.Selected(chosen)
		ui.Watch(chosen, func(on, _ bool) {
			if on {
				e.Current(ui.CurrentPage)
			} else {
				e.Current(ui.CurrentNone)
			}
		})
		e.Style(style.Justify(style.Start), style.Align(style.Center), style.Dynamic(func() style.Attr {
			t := c.Theme()
			hover := t.SurfaceHover
			a := []style.Attr{style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(3)), style.PaddingStart(t.Space(5))}
			if tk, _ := skinOf(c); tk != nil {
				h, chosen, text := skinRowColors(tk)
				hover = h
				a = append(a, style.Checked(style.Background(chosen), style.TextColor(text)))
			}
			return style.Of(append(a, style.Hover(style.Background(hover)))...)
		}))
		e.OnClick(func() { n.pick(it.key) })
		e.OnKey(func(k ui.KeyEvent) bool {
			switch {
			case k.Mods != 0:
				return false
			case k.Key == ui.KeyDown:
				step(it, 1)
			case k.Key == ui.KeyUp:
				step(it, -1)
			default:
				return false
			}
			return true
		})
		e.Children(func() {
			// Every item keeps the icon's room, so that the texts line up.
			if it.icon != nil {
				ui.Icon(it.icon).Style(style.FontSize(side), style.Width(side), style.Height(side))
			} else {
				ui.Box().Style(style.Width(side), style.Height(side), style.NoShrink(true))
			}
			ui.Text(it.text)
		})
	})
}
