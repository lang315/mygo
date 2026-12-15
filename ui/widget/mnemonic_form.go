package widget

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
)

// mnemonic is a key a form's window answers with Alt, for a control that shows.
type mnemonic struct {
	key  rune
	el   ui.Element // the control's
	next bool       // the key goes to the control after it (a label's)
	act  func()     // on the window's thread; nil gives the focus to its target
}

// registerMnemonic makes Alt and the key that key returns (also with Shift)
// run act while el, the element of the control being built, shows in a form's
// window; with next it gives the focus to the first element after el that takes
// it, as the key of a label does. It follows key, which returns 0 for none. The
// window answers no such keys on macOS, whose menu bar owns them, nor in a view
// that is no form's (widget.View).
func registerMnemonic(key func() rune, el ui.Element, next bool, act func()) {
	win := windowOf(ui.Current())
	if !win.answersMnemonics() {
		return
	}
	ui.DynamicOn(key, func(r rune) {
		k, ok := mnemonicKey(r)
		if !ok {
			return
		}
		m := &mnemonic{r, el, next, act}
		win.mnemonics = append(win.mnemonics, m)
		ui.OnCleanup(func() {
			win.mnemonics = slices.DeleteFunc(win.mnemonics, func(o *mnemonic) bool { return o == m })
		})
		for _, mods := range []ui.Modifiers{ui.Alt, ui.Alt | ui.Shift} {
			ui.ShortcutWhen(mods, k, func() bool { return win.form.leavesMnemonic(r, k) }, func() { win.answerMnemonic(r) })
		}
	})
}

// answersMnemonics reports whether the window answers Alt and a key.
func (win *window) answersMnemonics() bool {
	mu.Lock()
	defer mu.Unlock()
	return win.form != nil && !macMenus
}

// mnemonicFace returns what text shows, a label with its "&", and the index of
// the character to underline, -1 for none: that of its key while Alt is held,
// as Windows and GTK show access keys, where the window answers it.
func mnemonicFace(c *ui.Context, text string) (label string, at int) {
	label, _, at = parseMnemonic(text)
	if at >= 0 && (!windowOf(c).answersMnemonics() || c.Modifiers()&ui.Alt == 0) {
		at = -1
	}
	return label, at
}

// leavesMnemonic reports whether the form leaves Alt and the key r, typed with
// k, to its controls: its own Shortcut comes first, and so does the menu bar's.
func (w *Form) leavesMnemonic(r rune, k ui.Key) bool {
	mu.Lock()
	defer mu.Unlock()
	return !w.ownsAlt(k) && !w.menuBarKeys()[r]
}

// takesAlt reports whether a Shortcut of the form takes Alt and k.
func (w *Form) takesAlt(k ui.Key) bool { mu.Lock(); defer mu.Unlock(); return w.ownsAlt(k) }

// ownsAlt is takesAlt, under mu.
func (w *Form) ownsAlt(k ui.Key) bool {
	return w.shortcut(ui.Alt, k) != nil || w.shortcut(ui.Alt|ui.Shift, k) != nil
}

// answerMnemonic runs what the enabled control that asked for the key does;
// with several for one key the focus moves among their targets (the control a
// label points to, a button itself), as in WinForms, and none acts.
func (win *window) answerMnemonic(key rune) {
	type hit struct {
		m  *mnemonic
		at int // of its target, in order
	}
	order := win.c.TabOrder()
	var hits []hit
	for _, m := range win.mnemonics {
		if m.key != key || !m.el.Available() {
			continue
		}
		takes := m.el.Contains // the element itself, or in a container the first in it
		if m.next {
			takes = m.el.Precedes
		}
		at := slices.IndexFunc(order, takes)
		if at >= 0 && !m.next {
			at = win.pastTabs(order, at)
		}
		if at >= 0 && !slices.ContainsFunc(hits, func(h hit) bool { return h.at == at }) {
			hits = append(hits, hit{m, at})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int { return cmp.Compare(a.at, b.at) })
	switch {
	case len(hits) == 0:
	case len(hits) > 1:
		now := slices.IndexFunc(hits, func(h hit) bool { return order[h.at].Focused() })
		order[hits[(now+1)%len(hits)].at].Focus()
	case hits[0].m.next || hits[0].m.act == nil:
		order[hits[0].at].Focus()
	default:
		hits[0].m.act()
	}
}

// pastTabs returns the index in order of what a key aimed at order[at]
// focuses: itself, unless it is a tab of a TabControl whose page holds what
// takes the focus, the first of which comes before the tabs.
func (win *window) pastTabs(order []ui.Element, at int) int {
	for _, s := range win.strips {
		if !s.strip.Contains(order[at]) {
			continue
		}
		if i := slices.IndexFunc(order[at:], func(e ui.Element) bool { return s.in.Contains(e) && !s.strip.Contains(e) }); i >= 0 {
			at += i
		}
	}
	return at
}

// menuBarKeys returns the access keys of the form's menu bars: the top items
// whose text marks one with "&", of the system's bar (Windows, Linux), and of
// the MenuBars it shows. Those keys open their menus: a control that asked for
// the same key does not answer it. Under mu.
func (w *Form) menuBarKeys() map[rune]bool {
	keys := map[rune]bool{}
	for _, it := range w.menu {
		if _, k, _ := parseMnemonic(it.Text); k != 0 {
			keys[k] = true
		}
	}
	if w.strip != nil && w.strip.menu != nil {
		for _, it := range w.strip.menu.Items() {
			if _, k, _ := parseMnemonic(it.Label); k != 0 {
				keys[k] = true
			}
		}
	}
	for _, v := range w.bars {
		// shortcut: the keys of a bar in a hidden container stay its own, so a control with the same key does not answer; ask v.el.Available() out of mu when an app swaps bars by hiding what holds them.
		if v.b.hidden || v.b.disabled {
			continue
		}
		for _, it := range v.b.menus {
			if k := barKey(it); k != 0 {
				keys[k] = true
			}
		}
	}
	return keys
}
