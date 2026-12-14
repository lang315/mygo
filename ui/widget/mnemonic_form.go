//go:build widget_unported

package widget

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// mnemonic is a key the form being built answers with Alt. Its element is
// valid until the build ends, where formKeys asks whether it is enabled.
type mnemonic struct {
	key  rune
	el   ui.Element
	ctrl Control
	next bool   // the key goes to the control after ctrl (a label's)
	act  func() // under mu
}

// registerMnemonic makes Alt+key (also with Shift) run act while the form
// being built has the control, unless mnemonics are off (macOS, whose menu bar
// owns the key) or no form is building (widget.View). It reports whether it
// did, which is when the label is underlined. Under mu, from a build.
func registerMnemonic(key rune, el ui.Element, ctrl Control, act func()) bool {
	if key == 0 || macMenus || buildingForm == nil {
		return false
	}
	buildingForm.mnemonics = append(buildingForm.mnemonics, mnemonic{key: key, el: el, ctrl: ctrl, act: act})
	return true
}

// registerLabelMnemonic is registerMnemonic for a label, whose key focuses the
// next control that takes the focus.
func registerLabelMnemonic(key rune, el ui.Element, l Control) bool {
	if key == 0 {
		return false // the closure below would be allocated for nothing
	}
	if !registerMnemonic(key, el, l, func() { buildingForm.focusNextAfter(l) }) {
		return false
	}
	buildingForm.mnemonics[len(buildingForm.mnemonics)-1].next = true
	return true
}

// answerMnemonics runs, for each key pressed, the enabled control that asked
// for it; with several for one key the focus moves among their targets (the
// control a label points to, a button itself), as in WinForms, and none acts. Keys a Form.Shortcut of the form takes are its.
// Under mu, at the end of a build.
func (w *Form) answerMnemonics(c *ui.Context) {
	ms := w.mnemonics
	defer func() {
		w.built = w.built[:0]
		clear(ms)
		w.mnemonics = ms[:0] // kept for the next build, which appends again
	}()
	done := map[rune]bool{}
	menuKeys := w.menuBarKeys() // the menu bar's access keys beat the controls'
	w.menuBarMode(c)
	for _, b := range w.barKeys {
		if done[b.key] {
			continue // two titles of one key: the first opens
		}
		done[b.key] = true
		k, _ := mnemonicKey(b.key)
		if w.hasShortcut(ui.Alt, k) || w.hasShortcut(ui.Alt|ui.Shift, k) {
			continue
		}
		pressed := c.Shortcut(ui.Alt, k)
		if c.Shortcut(ui.Alt|ui.Shift, k) {
			pressed = true
		}
		if pressed {
			b.open()
		}
	}
	for _, m := range ms {
		if done[m.key] {
			continue
		}
		done[m.key] = true
		k, ok := mnemonicKey(m.key)
		if !ok || menuKeys[m.key] || w.hasShortcut(ui.Alt, k) || w.hasShortcut(ui.Alt|ui.Shift, k) {
			continue
		}
		pressed := c.Shortcut(ui.Alt, k)
		if c.Shortcut(ui.Alt|ui.Shift, k) {
			pressed = true
		}
		if !pressed {
			continue
		}
		var hit []mnemonic
		var targets []builtEl
		for _, o := range ms {
			if o.key != m.key || o.el.IsDisabled() {
				continue
			}
			tc := w.focusTarget(o.ctrl)
			if o.next {
				tc = w.nextAfter(o.ctrl)
			}
			if tc == nil {
				continue
			}
			tb := w.builtOf(tc)
			if tb.ctrl == nil {
				tb = builtEl{ctrl: tc, el: o.el}
			}
			if !slices.ContainsFunc(targets, func(b builtEl) bool { return b.ctrl == tc }) {
				hit, targets = append(hit, o), append(targets, tb)
			}
		}
		switch len(hit) {
		case 0:
		case 1:
			hit[0].act()
		default:
			next := 0
			for i, b := range targets {
				if b.el.Focused() {
					next = (i + 1) % len(targets)
				}
			}
			focusLater(targets[next].ctrl)
		}
	}
}

// menuBarMode answers F10, and Alt alone (KeyMenuBar), which take the
// keyboard to the form's MenuBar and back, and ends the bar's keyboard mode
// when the bar is gone, the window inactive or the focus elsewhere. The
// keys are asked for only with a MenuBar and no bar of the system's, so
// that without one the system has them. Under mu, at the end of a build.
func (w *Form) menuBarMode(c *ui.Context) {
	if b := w.modeBar; b != nil {
		if slices.Contains(b.open, true) || b.first >= 0 {
			b.inMenu = true // opened in this build: the keys of the menu button, its letter
		}
		switch {
		case b != w.menuBar:
			b.leaveMode(true) // the bar is gone
		case b.inMenu || b.focus:
		case !c.WindowActive():
			b.leaveMode(true)
		case w.focusedControl() != b:
			b.leaveMode(false) // a click or Tab took the focus elsewhere: it stays there
		}
	}
	tips := keyTipsHook
	keyTipsHook = nil
	b := w.menuBar
	if b == nil || w.menu != nil || w.strip != nil {
		if tips != nil && b == nil && w.menu == nil && w.strip == nil {
			tips(c) // a ribbon's key tips have the keys no bar takes
		}
		return
	}
	pressed := c.Shortcut(0, ui.KeyF10)
	if c.Shortcut(0, ui.KeyMenuBar) {
		pressed = true
	}
	switch {
	case !pressed:
	case b.mode >= 0 || slices.Contains(b.open, true):
		// Out of the mode, and out of a menu that shows, which the system
		// would otherwise start its window menu's loop over.
		for j := range b.open {
			b.open[j] = false
		}
		b.first = -1
		b.leaveMode(true)
	default:
		b.enterMode(w, w.focusedControl())
	}
}

// hasShortcut reports whether the form has a Shortcut with mods and key.
func (w *Form) hasShortcut(mods ui.Modifiers, key ui.Key) bool {
	for _, s := range w.shortcuts {
		if s.mods == mods && s.key == key {
			return true
		}
	}
	return false
}

// focusLater asks for the keyboard focus for c, on the event goroutine.
func focusLater(c Control) {
	b := c.base()
	Post(func() { b.change(func() { b.wantFocus = true }) })
}

// menuBarKeys returns the access keys of the form's menu bar: the top items
// whose text marks one with "&". Where the bar is the system's (Windows,
// Linux) those keys open its menus, and a control that asked for the same key
// does not answer it; so do those of the MenuBars the last build drew.
// Under mu.
func (w *Form) menuBarKeys() map[rune]bool {
	keys := map[rune]bool{}
	for _, b := range w.barKeys {
		keys[b.key] = true
	}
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
	return keys
}

// focusedControl returns the control the form built that has the focus, or
// holds the element that has it, the innermost; nil for none. Under mu, at
// the end of a build.
func (w *Form) focusedControl() Control {
	for _, b := range w.built {
		if b.el.FocusWithin() {
			return b.ctrl
		}
	}
	return nil
}

// builtEl is a control a form built, and its element, valid until the build
// ends.
type builtEl struct {
	ctrl Control
	el   ui.Element
	from int // where in Form.built its build began: the controls inside it are [from, its own index)
}

// builtOf returns what the form built for c, or the zero builtEl.
func (w *Form) builtOf(c Control) builtEl {
	for _, b := range w.built {
		if b.ctrl == c {
			return b
		}
	}
	return builtEl{}
}

// nextAfter returns the first control built after c that can take the focus
// (or holds one that can), as WinForms' label mnemonic goes to; nil for none.
// Under mu, at the end of a build.
func (w *Form) nextAfter(c Control) Control {
	after := false
	for _, b := range w.built {
		if after && b.el.CanFocus() {
			return b.ctrl
		}
		if b.ctrl == c {
			after = true
		}
	}
	return nil
}

// isContainer reports whether c holds other controls, as a box does. A control
// that takes the focus itself (a ListBox, whose empty state may hold a button)
// is not one, whatever its build rendered.
func isContainer(c Control) bool {
	_, ok := c.(interface{ children() []Control })
	return ok
}

// focusTarget returns the control a key aimed at c focuses: c itself, unless c
// is a container, where it is the first control in it, in Tab order, that can
// take the focus, as WinForms; else c when c's own element can (a TabControl's
// headers), else nil. What lies inside a control that takes the focus itself
// belongs to it. Under mu, at the end of a build.
func (w *Form) focusTarget(c Control) Control {
	if !isContainer(c) {
		return c
	}
	for i, b := range w.built {
		if b.ctrl != c {
			continue
		}
		// A control comes after what it built: j is inside a later k that takes
		// the focus itself when k's build began at or before j.
		inside := func(j int) bool {
			for k := j + 1; k < i; k++ {
				if o := w.built[k]; o.from <= j && !isContainer(o.ctrl) && o.el.CanFocus() {
					return true
				}
			}
			return false
		}
		for j := b.from; j < i; j++ {
			if in := w.built[j]; in.el.CanFocus() && !inside(j) {
				return in.ctrl // a container here takes the focus through a part of its own
			}
		}
		if b.el.CanFocus() {
			return c // as a TabControl's headers do, with no leaf in it that can
		}
		return nil
	}
	return c
}

// focusRow focuses what the access key of a Fields row aims at, the row's
// control c or, when it is a container, the first control in it. Its act runs
// only for a row whose target answerMnemonics found. A disabled c is not
// focused.
func (w *Form) focusRow(c Control) {
	if !c.base().disabled {
		focusLater(w.focusTarget(c))
	}
}

// focusNextAfter focuses the control nextAfter finds.
func (w *Form) focusNextAfter(c Control) {
	if n := w.nextAfter(c); n != nil {
		focusLater(n)
	}
}
