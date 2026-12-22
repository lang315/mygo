package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// keyTips answers F10 and Alt alone, which show the tabs' tips, where the form
// gives them to no menu bar, and while the tips show their keys: Escape goes
// back a level, a tip's letter acts, and any other letter or digit ends them,
// as does a press in the window or the window going inactive. The badges are
// painted over the ribbon, and told to assistive technology as the keys of
// their elements.
func (v *ribbonView) keyTips() {
	r, c, win := v.r, v.c, v.win
	if !win.answersMnemonics() {
		return
	}
	level := read(&r.core, func() int8 { return r.tips })
	win.ribbons = append(win.ribbons, v)
	ui.OnCleanup(func() { win.ribbons = slices.DeleteFunc(win.ribbons, func(o *ribbonView) bool { return o == v }) })
	first := func() bool { // the first ribbon of the form takes F10, as the fork's
		if !v.col.Available() || slices.ContainsFunc(win.ribbons, func(o *ribbonView) bool {
			return o != v && o.col.Available() && o.col.Precedes(v.col)
		}) {
			return false
		}
		mu.Lock()
		f := win.form
		system := f.menu != nil || f.strip != nil
		bars := slices.Clone(f.bars)
		mu.Unlock()
		return !system && !slices.ContainsFunc(bars, func(b *barView) bool { return b.el.Available() })
	}
	toggle := func() {
		if level() != tipsOff {
			v.leave(true, 0)
		} else {
			v.enter()
		}
	}
	ui.ShortcutWhen(0, ui.KeyF10, first, toggle)
	ui.ShortcutWhen(0, ui.KeyMenuBar, first, toggle) // Alt alone, on Windows
	ui.WatchFunc(read(&r.core, r.tipsShown), func(now, _ []ribbonTip) {
		for _, tp := range v.shown {
			if e := v.elementOf(tp); e != (ui.Element{}) {
				e.ClearKeyShortcuts()
			}
		}
		v.shown = now
		for _, tp := range now {
			v.badge(tp)
		}
		v.col.Repaint()
	}, slices.Equal)
	// The shown tab takes the focus as the tips show, and as they move to
	// another tab.
	type focusAt struct {
		level int8
		tab   *ribbonTab
	}
	ui.Watch(read(&r.core, func() focusAt { return focusAt{r.tips, r.shownTab()} }), func(now, _ focusAt) {
		if now.level != tipsOff {
			if e := v.tabs[now.tab]; e.Available() {
				e.Focus()
			}
		}
	})
	ui.Watch(func() bool { return level() != tipsOff && !v.col.Available() }, func(gone, _ bool) {
		if gone {
			v.leave(false, 0)
		}
	})
	ui.Watch(c.WindowActive().Get, func(on, _ bool) {
		if !on {
			v.leave(false, 0)
		}
	})
	v.col.OnPressInside(func() { v.leave(false, 0) }) // the press puts the focus where it goes
	v.col.OnPressOutside(func() { v.leave(false, 0) })
	v.col.Style(style.ZIndex(1)) // over what follows, as a tab's badge reaches below the ribbon
	drawOver(v.col, v.paint)
	v.col.OnKey(func(k ui.KeyEvent) bool {
		lv := level()
		if lv == tipsOff || k.Mods != 0 {
			return false
		}
		if k.Key == ui.KeyEscape {
			if lv == tipsCommands {
				r.change(func() { r.tips = tipsTabs })
			} else {
				v.leave(true, 0)
			}
			return true
		}
		s := tipSlot(k.Key)
		if s < 0 {
			return false
		}
		i := slices.IndexFunc(v.shown, func(tp ribbonTip) bool { return int(tp.slot) == s })
		switch {
		case i < 0:
			v.leave(true, k.Key)
		case v.shown[i].tab != nil: // a tab's
			v.showTab(v.shown[i].tab)
		default:
			v.run(v.shown[i], k.Key)
		}
		return true
	})
	v.col.OnKeyUp(func(k ui.KeyEvent) bool {
		if v.held != 0 && k.Key == v.held {
			v.held = 0
			v.giveBack()
		}
		return false
	})
}

// enter shows the tabs' tips; what has the focus has it back as they end.
func (v *ribbonView) enter() {
	r := v.r
	mu.Lock()
	off := r.tips == tipsOff
	mu.Unlock()
	if off {
		v.back, v.held = v.c.FocusedElement(), 0
	}
	r.change(func() { r.tips = tipsTabs })
}

// showTab shows tab tb, expanded, with its commands' tips.
func (v *ribbonView) showTab(tb *ribbonTab) {
	r := v.r
	r.change(func() {
		if i := slices.Index(r.tabs, tb); i >= 0 {
			r.tab.set(i)
			r.collapsed, r.tips = false, tipsCommands
		}
	})
}

// leave ends the tips, giving the focus back to what had it when restore is
// set, once held, the key that ended them, is let go (0 for none).
func (v *ribbonView) leave(restore bool, held ui.Key) {
	r := v.r
	r.change(func() { r.tips = tipsOff })
	if !restore {
		v.back, v.held = ui.Element{}, 0
		return
	}
	if v.held = held; held == 0 {
		v.giveBack()
	}
}

// giveBack gives the focus back to what had it before the tips. Where
// nothing had it, the tab the tips focused keeps it, as the fork's.
func (v *ribbonView) giveBack() {
	back := v.back
	v.back = ui.Element{}
	if back.Available() {
		back.Focus()
	}
}

// run acts on tp's command as its access key would, and ends the tips, the
// key held let go first: a tool button clicks, or toggles and runs
// OnChange; any other control, a drop-down button too, takes the focus; a
// gallery opens its drop-down (galleryTip); the File tab's opens the
// Backstage (fileTip). A disabled one does nothing.
func (v *ribbonView) run(tp ribbonTip, held ui.Key) {
	r := v.r
	mu.Lock()
	file, gallery := r.fileTip, r.galleryTip
	mu.Unlock()
	if file != nil && file(tp, v.elementOf(tp), v.back) || gallery != nil && gallery(tp, v.elementOf(tp), v.back) {
		v.leave(false, 0) // it takes the focus, and gives it back
		return
	}
	e := v.elementOf(tp)
	b, tool := tp.w.(*ToolButtonWidget)
	if !e.Available() || tool {
		v.leave(true, held)
	} else {
		v.leave(false, 0)
		locked(func() { tp.w.base().askFocus(); tp.w.base().changed() })
	}
	if !e.Available() || !tool {
		return
	}
	var fn func()
	locked(func() {
		switch {
		case b.toggle:
			b.on.set(!b.on.value)
			b.changed()
			fn = b.onChange
		default:
			fn = b.onClick
		}
	})
	if fn != nil {
		Post(fn)
	}
}

// elementOf returns the element tp is on, none if it does not show.
func (v *ribbonView) elementOf(tp ribbonTip) ui.Element {
	switch {
	case tp.key != nil:
		return v.others[tp.key]
	case tp.tab != nil:
		return v.tabs[tp.tab]
	}
	return v.cmds[tp.w]
}

// badge tells assistive technology tp's key on its element, which shows it.
func (v *ribbonView) badge(tp ribbonTip) {
	if e := v.elementOf(tp); e != (ui.Element{}) {
		e.KeyShortcuts(0, tipKey(int(tp.slot)))
	}
}

// tipsShown is the tips of the level shown: the tabs', each taking the first
// letter of its title that is free (the Quick Access Toolbar's digits taken),
// or the commands of the tab shown that show, each its letter among theirs.
// Under mu.
func (r *RibbonWidget) tipsShown() []ribbonTip {
	switch r.tips {
	case tipsTabs:
		return r.tabTips()
	case tipsCommands:
		tb := r.shownTab()
		if tb == nil || r.collapsed {
			return nil
		}
		var out []ribbonTip
		var taken uint64
		for _, g := range tb.groups {
			for _, it := range g.items {
				if it.w.base().isHidden() {
					continue
				}
				if s := keyTip(tipName(it.w), &taken); s >= 0 {
					out = append(out, ribbonTip{slot: int8(s), w: it.w})
				}
			}
		}
		return out
	}
	return nil
}

// tabTips is the tips of the tabs shown, which their access keys take with
// Alt whether the tips show or not. Under mu.
func (r *RibbonWidget) tabTips() []ribbonTip {
	taken := r.qatTaken
	var out []ribbonTip
	if r.fileName != nil { // the File tab's, first in the strip
		if s := keyTip(r.fileName(), &taken); s >= 0 {
			out = append(out, ribbonTip{slot: int8(s), key: fileKey{}})
		}
	}
	for i, tb := range r.tabs {
		if r.cats != nil && r.cats.hides(r.tabs, i) { // a hidden contextual tab has none
			continue
		}
		if s := keyTip(tb.title, &taken); s >= 0 {
			out = append(out, ribbonTip{slot: int8(s), tab: tb})
		}
	}
	if r.qatTips != nil {
		out = r.qatTips(out)
	}
	return out
}

// tabSlot is the slot of tb's access key, -1 for none. Under mu.
func (r *RibbonWidget) tabSlot(tb *ribbonTab) int {
	for _, tp := range r.tabTips() {
		if tp.tab == tb {
			return int(tp.slot)
		}
	}
	return -1
}

// tipKey is the key of slot s of tipLetters; s == len(tipLetters) is 0.
func tipKey(s int) ui.Key {
	switch {
	case s < 26:
		return ui.KeyA + ui.Key(s)
	case s < len(tipLetters):
		return ui.Key1 + ui.Key(s-26)
	}
	return ui.Key0
}

// tipSlot is the slot of key k, len(tipLetters) for 0, -1 for a key that is
// no letter or digit.
func tipSlot(k ui.Key) int {
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return int(k - ui.KeyA)
	case k >= ui.Key1 && k <= ui.Key9:
		return int(k-ui.Key1) + 26
	case k == ui.Key0:
		return len(tipLetters)
	}
	return -1
}

// keyTip gives name a tip among those taken, a set of slots of tipLetters:
// the first of its characters whose letter (foldKey) is free, else the first
// slot free. It reports -1 when all are taken.
func keyTip(name string, taken *uint64) int {
	for _, ch := range name {
		k := foldKey(ch)
		s := -1
		switch {
		case k >= 'a' && k <= 'z':
			s = int(k - 'a')
		case k >= '1' && k <= '9':
			s = int(k-'1') + 26
		}
		if s >= 0 && *taken&(1<<s) == 0 {
			*taken |= 1 << s
			return s
		}
	}
	for s := range len(tipLetters) {
		if *taken&(1<<s) == 0 {
			*taken |= 1 << s
			return s
		}
	}
	return -1
}

// tipName is what a command's tip is taken from: a tool button's text, or
// its tooltip with none; another control's accessible name, else its text.
// Under mu.
func tipName(w Control) string {
	switch b := w.(type) {
	case *ToolButtonWidget:
		if b.text != "" {
			return b.text
		}
		return b.tooltip
	case *MenuButtonWidget:
		if b.accName == "" {
			return b.text
		}
	case *CheckBoxWidget:
		if b.accName == "" {
			s, _, _ := parseMnemonic(b.text)
			return s
		}
	}
	return w.base().accName
}

// paint paints the badges over the ribbon, whose box is box: each a box
// filled with the text's color, holding its letter in the background's,
// lined with the background's, centred on its element's bottom edge. It
// reads the elements' bounds as the frame paints them.
func (v *ribbonView) paint(p *ui.Painter, box ui.Rect) {
	if len(v.shown) == 0 {
		return
	}
	t := v.c.Theme()
	fill, ink := t.Text, t.Background
	size := t.Rem(0.75)
	if size != v.size {
		v.size, v.tipFace = size, [len(tipLetters)]*ui.TextLayout{}
	}
	o := v.col.Bounds()
	for _, tp := range v.shown {
		e := v.elementOf(tp)
		if e == (ui.Element{}) {
			continue
		}
		l := v.tipFace[tp.slot]
		if l == nil {
			l = p.ShapeText(tipLetters[tp.slot:tp.slot+1], style.FontSize(size), 0)
			v.tipFace[tp.slot] = l
		}
		b := e.Bounds()
		h := l.Height + size*0.4
		w := max(h, l.Width+size*0.8)
		cx, cy := box.X+b.X-o.X+b.W/2, box.Y+b.Y-o.Y+b.H
		// A line of the background around it keeps it apart from the text it
		// covers, a tab's title.
		p.Fill(ui.Rect{X: cx - w/2 - 1, Y: cy - h/2 - 1, W: w + 2, H: h + 2}, ink, size*0.3+1)
		p.Fill(ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}, fill, size*0.3)
		p.Text(l, cx-l.Width/2, cy-l.Height/2, ink)
	}
}
