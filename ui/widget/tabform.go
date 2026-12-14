package widget

import (
	"slices"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// headerTabs makes a form's title tabs (Form.titleTabs) in its header bar, in
// place of the title. The first SetTitleTabs sets it, under mu, so that an app
// without title tabs links none of it.
var headerTabs func(c *ui.Context, h *HeaderBarWidget, n *TabControlWidget)

// SetTitleTabs draws t's tabs in the form's title bar, as a browser does,
// and t's pages fill the form: t becomes its content (SetContent). The
// title bar is the header bar's (UseHeaderBar, made when the form has
// none): its start and end widgets stay on either side of the tabs, which
// take the place of the title. The window buttons keep their place and the
// tabs stop before them, cut where more than fit (Ctrl+Tab still reaches
// them); the empty part of the strip moves the window. Call it before Show.
//
// Ctrl+Tab and Ctrl+Shift+Tab show the next and the previous page, from
// wherever the focus is; Ctrl+W closes the page shown when the tabs close
// (SetClosable, OnPageClosing), and Ctrl+T clicks the "+"
// (SetNewPageButton). nil puts the title back and leaves the content.
func (w *Form) SetTitleTabs(t *TabControlWidget) *Form {
	if t != nil && w.HeaderBar() == nil {
		w.UseHeaderBar("")
	}
	w.change(func() {
		w.titleTabs = t
		if t != nil {
			w.root = t
			headerTabs = headerBarTabs
		}
	})
	return w
}

// SetNewPageButton puts a "+" after the last tab, which runs fn on the
// event goroutine for the app to add a page (AddPage), as a browser's
// does: the last page fn adds shows, and OnSwitch runs. Ctrl+T clicks it
// while the focus is in the control, or anywhere in a form whose title bar
// shows the tabs (Form.SetTitleTabs). nil takes it away.
func (n *TabControlWidget) SetNewPageButton(fn func()) *TabControlWidget {
	n.change(func() {
		n.newPage = fn
		switch {
		case fn == nil:
			n.plus = nil
		case n.plus == nil:
			n.plus = newPlusTabs(n)
		}
	})
	return n
}

// plusTabs is what SetNewPageButton adds to a TabControl: functions, so that an
// app without the button links none of it.
type plusTabs struct {
	// key takes the keys of the control.
	key func(k ui.KeyEvent) bool
	// row makes the tabs, which fn makes, cut where they would push the "+"
	// out, then the "+".
	row func(c *ui.Context, fn func())
}

func newPlusTabs(n *TabControlWidget) *plusTabs {
	return &plusTabs{
		key: func(k ui.KeyEvent) bool {
			if k.Mods != ui.Ctrl || k.Key != ui.KeyT {
				return false
			}
			Post(n.addNewPage)
			return true
		},
		row: func(c *ui.Context, fn func()) {
			ui.Row().Style(style.Align(style.Center), style.Gap(func() float32 { return c.Theme().Space(1) })).Children(func() {
				cutTabs(fn)
				n.plusButton(c)
			})
		},
	}
}

// cutTabs makes the strip of tabs fn makes, cut where it has no room.
func cutTabs(fn func()) {
	ui.Row().Style(style.Shrink(1), style.MinWidth(0), style.Overflow(style.ClipX)).Children(fn)
}

var plusIcon = lucide(`<path d="M5 12h14"/><path d="M12 5v14"/>`)

// plusButton makes the "+", named New.
func (n *TabControlWidget) plusButton(c *ui.Context) {
	ui.ButtonBase().Label(l10n.MenuNew()).OnClick(func() { Post(n.addNewPage) }).Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Padding(t.Space(1)), style.Radius(t.Radius), style.Hover(style.Background(t.Text.Alpha(0.12))))
	})).Children(func() {
		ui.Icon(plusIcon).Style(style.FontSize(func() float32 { return 16 * c.Preferences().TextScale }))
	})
}

// addNewPage runs the "+"'s function, on the event goroutine, then shows
// the last page it added, if any, and runs OnSwitch.
func (n *TabControlWidget) addNewPage() {
	mu.Lock()
	fn, before := n.newPage, slices.Clone(n.keys)
	mu.Unlock()
	if fn == nil {
		return
	}
	fn()
	var switched func()
	n.change(func() {
		for i := len(n.keys) - 1; i >= 0; i-- {
			if !slices.Contains(before, n.keys[i]) {
				n.page.set(i)
				switched = n.onSwitch
				return
			}
		}
	})
	if switched != nil {
		switched()
	}
}

// headerBarTabs is headerTabs: in the header bar's row, its start widgets, the
// tabs of n, cut before the "+", the "+", room that moves the window, and its
// end widgets. The tabs' keys act from wherever the focus is.
func headerBarTabs(c *ui.Context, h *HeaderBarWidget, n *TabControlWidget) {
	win := windowOf(c)
	strip := &titleStrip{n: n}
	h.items(func() []*Control { return boxedAll(h.start) })
	plus := read(&n.core, func() bool { return n.plus != nil })
	cutTabs(func() {
		page := n.page.signal(&n.core, "page")
		ui.DynamicOn(read(&n.core, func() tabKeys { return tabKeys{n.closable, n.plus} }), func(x tabKeys) {
			strip.at = n.tabs(c, page, x)
		})
	})
	ui.Show(plus, func() { n.plusButton(c) })
	ui.Spacer()
	h.items(func() []*Control {
		end := boxedAll(h.end)
		slices.Reverse(end)
		return end
	})

	// In the title bar while the bar shows; a hidden one leaves the tabs to the
	// control.
	shows := read(&h.core, func() bool { return !h.isHidden() })
	ui.Watch(shows, func(on, _ bool) {
		if on {
			win.titled.Set(strip)
		} else {
			win.titled.Set(nil)
		}
	})
	ui.OnCleanup(func() {
		if win.titled.Peek() == strip {
			win.titled.Set(nil)
		}
	})
	if win.measuring {
		return
	}
	several := read(&n.core, func() bool { return len(n.pages) > 1 })
	ui.ShortcutWhen(ui.Ctrl, ui.KeyTab, several, func() { n.step(1) })
	ui.ShortcutWhen(ui.Ctrl|ui.Shift, ui.KeyTab, several, func() { n.step(-1) })
	ui.ShortcutWhen(ui.Ctrl, ui.KeyW, read(&n.core, func() bool { return n.closable != nil && len(n.keys) > 0 }), func() {
		mu.Lock()
		k := n.shownKey()
		mu.Unlock()
		if k != nil {
			n.askClose(k)
		}
	})
	ui.ShortcutWhen(ui.Ctrl, ui.KeyT, plus, func() { Post(n.addNewPage) }) // else the key is the form's (Form.Shortcut)
}
