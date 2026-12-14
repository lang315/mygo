package widget

import (
	"slices"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// SetClosable gives each tab an x that closes its page, as a middle click
// on the tab and Ctrl+F4 in the control (the page shown) do; Ctrl+Tab and
// Ctrl+Shift+Tab then show the next and the previous page. OnPageClosing
// may keep a page. SetClosable(false) takes them away.
func (n *TabControlWidget) SetClosable(on bool) *TabControlWidget {
	n.change(func() {
		switch {
		case !on:
			n.closable = nil
		case n.closable == nil:
			n.closable = newClosableTabs(n)
		}
	})
	return n
}

// OnPageClosing runs fn on the event goroutine when the user asks to close
// page, before it closes: fn returning false keeps it, as Form.OnClose's
// does. nil removes it, and pages close at once.
func (n *TabControlWidget) OnPageClosing(fn func(page Control) bool) *TabControlWidget {
	n.change(func() { n.onClosing = fn })
	return n
}

// askClose asks, on the event goroutine, to close the page of the tab k:
// OnPageClosing may keep it. It goes by k, not by index, so that pages
// added or removed meanwhile change nothing; a page gone by then is not
// asked about. When the page shown closes, OnSwitch runs.
func (n *TabControlWidget) askClose(k *pageKey) {
	Post(func() {
		mu.Lock()
		i, fn := slices.Index(n.keys, k), n.onClosing
		var page Control
		if i >= 0 {
			page = n.pages[i]
		}
		mu.Unlock()
		if i < 0 || fn != nil && !fn(page) {
			return
		}
		var switched func()
		n.change(func() {
			if i := slices.Index(n.keys, k); i >= 0 {
				if i == n.shownIndex() {
					switched = n.onSwitch
				}
				n.removePage(i)
			}
		})
		if switched != nil {
			switched()
		}
	})
}

// closableTabs is what SetClosable adds to a TabControl: functions, so that an
// app whose tabs do not close links none of it.
type closableTabs struct {
	// key takes the keys of the control.
	key func(k ui.KeyEvent) bool
	// tab fills the tab of the page k, which shows label, with its x, and looks
	// is its look.
	tab  func(c *ui.Context, k *pageKey, tab ui.Element, label func() string)
	look func(c *ui.Context, tab ui.Element, on, disabled func() bool)
}

func newClosableTabs(n *TabControlWidget) *closableTabs {
	step := func(d int) {
		var switched func()
		n.change(func() {
			if l := len(n.pages); l > 1 {
				n.page.set((n.shownIndex() + d + l) % l)
				switched = n.onSwitch
			}
		})
		if switched != nil {
			Post(switched)
		}
	}
	return &closableTabs{
		key: func(k ui.KeyEvent) bool {
			switch {
			case k.Mods == ui.Ctrl && k.Key == ui.KeyF4:
				mu.Lock()
				shown := n.shownKey()
				mu.Unlock()
				if shown != nil {
					n.askClose(shown)
				}
			case k.Mods == ui.Ctrl && k.Key == ui.KeyTab:
				step(1)
			case k.Mods == ui.Ctrl|ui.Shift && k.Key == ui.KeyTab:
				step(-1)
			default:
				return false
			}
			return true
		},
		tab: func(c *ui.Context, k *pageKey, tab ui.Element, label func() string) {
			tab.Style(style.Gap(func() float32 { return c.Theme().Space(1.5) })).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Button == 2 {
					n.askClose(k)
				}
			}).Children(func() {
				ui.Text(label).Style(style.SingleLine(true))
				// The tab is named by its label alone, as without the x, which
				// Ctrl+F4 stands for.
				ui.Box().Label(l10n.Close()).AccessHidden(true).TabStop(false).KeepFocus().OnClick(func() { n.askClose(k) }).
					Style(style.Dynamic(func() style.Attr {
						t := c.Theme()
						return style.Of(style.Padding(t.Space(0.5)), style.Radius(t.Radius), style.Hover(style.Background(t.Text.Alpha(0.12))))
					})).Children(func() {
					ui.Icon(closeIcon).Style(style.FontSize(func() float32 { return 12 * c.Preferences().TextScale }))
				})
			})
		},
		look: func(c *ui.Context, tab ui.Element, on, disabled func() bool) {
			skin := windowOf(c).skin
			ui.DynamicOn(func() bool { skin.Get(); return lookOf(skinhook.KindTabHeader) != nil }, func(look bool) {
				if look {
					headerTab(c, tab, on, disabled)
				} else {
					documentTab(c, tab, on)
				}
			})
		},
	}
}

// documentTab gives tab the look of a document's, on while open: the open one
// filled as the page under it, with a line on its top and sides, the others
// unfilled until hovered. It uses no accent, which a window that is not active
// fades.
func documentTab(c *ui.Context, tab ui.Element, on func() bool) {
	tab.Style(style.Direction(style.Horizontal), style.Align(style.Center), style.NoShrink(true), style.Dynamic(func() style.Attr {
		t := c.Theme()
		a := []style.Attr{style.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), style.Radius(t.Radius, t.Radius, 0, 0)}
		if tk, scale := skinOf(c); tk != nil && tk.TabHeight > 0 {
			a = append(a, style.MinHeight(style.Px(tk.TabHeight*scale)))
		}
		if on() {
			a = append(a, style.Background(t.Background), style.BorderWidth(1, 1, 0, 1), style.BorderColor(t.Border), style.TextColor(t.Text), style.FontWeight(style.Semibold))
		} else {
			a = append(a, style.TextColor(t.TextMuted), style.Hover(style.Background(t.SurfaceHover), style.TextColor(t.Text)))
		}
		return style.Of(a...)
	}))
}
