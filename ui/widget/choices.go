package widget

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// ComboBoxWidget is a drop-down choice of one option, optionally grouped in
// titled sections with icons, as gota's ComboBox. Values must be unique;
// texts need not be.
type ComboBoxWidget struct {
	common[ComboBoxWidget]
	sections []comboSection // [0]: the options outside any section
	value    mirror[string] // the chosen option's Value, "" for none
	onChange func()
	// editable lets the user type any text, held in text; Value is then
	// the Value of the option with that text. bindsText says Bind takes
	// the text, not the Value, of an editable combo (Editable, then Bind).
	editable, bindsText bool
	text                mirror[string]
	// sets counts the edits of the sections, which the popup shown follows.
	sets int
	// shows is Shows' *comboShows, nil until it is called: as an any, an
	// app that never calls it links none of its types.
	shows any
}

// comboShows is what Shows keeps of a combo: the controls, each with a
// value it shows for, and the value chosen when they were last shown or
// hidden. The user's pick applies them under the lock it commits under
// (committed), before OnChange runs.
type comboShows struct {
	list     []comboShow
	shownFor string
}

// comboShow is a control Shows shows while the option of value is chosen.
type comboShow struct {
	value string
	ctl   Control
}

// comboSection is a titled group of options. value makes its title an
// option of that value (SetSectionValue); sub shows its options in a
// submenu that the title opens (AddSubmenu).
type comboSection struct {
	title string
	icon  *ui.Bitmap
	opts  []Option
	value string
	sub   bool
}

// sectionKey keys a section's header row in the popup.
type sectionKey int

// ComboBox makes a drop-down of opts, none chosen.
func ComboBox(opts ...Option) *ComboBoxWidget {
	c := &ComboBoxWidget{sections: []comboSection{{opts: slices.Clone(opts)}}}
	c.init(c)
	c.control = true // as high as a TextBox
	c.lookAs(skinhook.KindComboBox)
	return c
}

// find returns the option of value v. Under mu.
func (c *ComboBoxWidget) find(v string) (Option, bool) {
	if v == "" {
		return Option{}, false
	}
	for _, s := range c.sections {
		if s.value == v {
			return Option{s.value, s.title}, true
		}
		for _, o := range s.opts {
			if o.Value == v {
				return o, true
			}
		}
	}
	return Option{}, false
}

// edit applies fn to the sections, then unchooses a choice whose option is
// gone. Under mu.
func (c *ComboBoxWidget) edit(fn func(s []comboSection) []comboSection) {
	c.sections = fn(c.sections)
	c.sets++
	if _, ok := c.find(c.value.value); !c.editable && !ok && c.value.value != "" {
		c.value.set("")
	}
	c.applyShows() // an Editable combo's text too may have become an option's, or stopped being one
}

// Editable lets the user type a text that is not one of the options, in
// the box itself, as a ComboBox with DropDownStyle DropDown does in
// WinForms; the options show below it, those that match what is typed.
// Text and SetText give and set the text; Value is the Value of the first
// option whose Text is the text, "" when it matches none, and SetValue puts
// the text of the option in the box. OnChange runs on typing and on
// choosing. Bind binds the text of a combo made Editable before it is
// bound, and the Value of one bound before.
func (c *ComboBoxWidget) Editable() *ComboBoxWidget {
	c.change(func() {
		if c.editable {
			return
		}
		c.editable, c.bindsText = true, c.bound.write == nil
		c.lookAs(skinhook.KindField) // typed into, as a TextBox
		if o, ok := c.find(c.value.value); ok {
			c.text.set(o.Text)
		}
		c.applyShows()
	})
	return c
}

// byText returns the option whose text is s. Under mu.
func (c *ComboBoxWidget) byText(s string) (Option, bool) {
	for _, sec := range c.sections {
		if sec.value != "" && sec.title == s {
			return Option{sec.value, sec.title}, true
		}
		for _, o := range sec.opts {
			if o.Text == s {
				return o, true
			}
		}
	}
	return Option{}, false
}

// chosen returns the option the combo shows as chosen. Under mu.
func (c *ComboBoxWidget) chosen() (Option, bool) {
	if c.editable {
		if c.text.value == "" {
			return Option{}, false
		}
		return c.byText(c.text.value)
	}
	return c.find(c.value.value)
}

// Value returns the chosen option's value, "" for none.
func (c *ComboBoxWidget) Value() string {
	mu.Lock()
	defer mu.Unlock()
	o, _ := c.chosen()
	return o.Value
}

// Text returns the text shown: the chosen option's, or, in an Editable
// combo, what the user typed or SetText set.
func (c *ComboBoxWidget) Text() string {
	mu.Lock()
	defer mu.Unlock()
	return c.textOf()
}

// textOf is Text. Under mu.
func (c *ComboBoxWidget) textOf() string {
	if c.editable {
		return c.text.value
	}
	o, _ := c.find(c.value.value)
	return o.Text
}

// SetText sets the text of an Editable combo, which need not be an
// option's; of a plain one it chooses the option with that text, or none.
func (c *ComboBoxWidget) SetText(s string) *ComboBoxWidget {
	c.change(func() {
		if c.editable {
			c.text.set(s)
		} else {
			o, _ := c.byText(s)
			c.value.set(o.Value)
		}
		c.applyShows()
	})
	return c
}

// Selected returns the chosen option.
func (c *ComboBoxWidget) Selected() (Option, bool) {
	mu.Lock()
	defer mu.Unlock()
	return c.chosen()
}

// SetValue chooses the option of value v; an unknown v chooses none.
func (c *ComboBoxWidget) SetValue(v string) *ComboBoxWidget {
	c.change(func() {
		o, ok := c.find(v)
		if !ok {
			v = ""
		}
		if c.editable {
			c.text.set(o.Text)
		} else {
			c.value.set(v)
		}
		c.applyShows()
	})
	return c
}

func (c *ComboBoxWidget) Unselect() *ComboBoxWidget {
	c.change(func() {
		if c.editable {
			c.text.set("")
		} else {
			c.value.set("")
		}
		c.applyShows()
	})
	return c
}

// SetOptions replaces the options outside any section.
func (c *ComboBoxWidget) SetOptions(opts ...Option) *ComboBoxWidget {
	opts = slices.Clone(opts) // the caller's slice may back opts
	c.change(func() {
		c.edit(func(s []comboSection) []comboSection { s[0].opts = opts; return s })
	})
	return c
}

// AddOption appends opts to the options outside any section, after the
// last, as WinForms' Items.Add; the sections and the chosen option stay.
// As with SetOptions, their values must differ from the combo's.
func (c *ComboBoxWidget) AddOption(opts ...Option) *ComboBoxWidget {
	opts = slices.Clone(opts) // the caller's slice may back opts
	c.change(func() {
		c.edit(func(s []comboSection) []comboSection { s[0].opts = append(s[0].opts, opts...); return s })
	})
	return c
}

// Options returns a copy of the options outside any section, in order:
// those SetOptions and AddOption give, not the sections'.
func (c *ComboBoxWidget) Options() []Option {
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(c.sections[0].opts)
}

// AddSection adds a section titled title, with the icon in the bytes of
// a PNG (nil for none), holding opts. A section of that title the combo
// has already gets opts after its own, and the icon, unless nil: a title
// names one section. An option of a value the combo has, or that opts has
// before it, is left out: the first option of a value stays.
func (c *ComboBoxWidget) AddSection(title string, icon []byte, opts ...Option) *ComboBoxWidget {
	return c.addSection(title, icon, false, opts)
}

// AddSubmenu adds a section, as AddSection, that shows as an option
// opening a nested list of opts, as a menu's submenu: the pointer moving
// onto it, a click, Right, Enter or Space open it. A section of that title
// the combo has becomes a submenu, with opts after its own. The combo is
// then a menu button to assistive technology, its options radio items. An
// Editable combo shows the options of a submenu as a section's, which
// typing filters.
func (c *ComboBoxWidget) AddSubmenu(title string, icon []byte, opts ...Option) *ComboBoxWidget {
	return c.addSection(title, icon, true, opts)
}

func (c *ComboBoxWidget) addSection(title string, icon []byte, sub bool, opts []Option) *ComboBoxWidget {
	bmp, opts := decodeImage(icon), slices.Clone(opts) // outside mu
	c.change(func() {
		// An option of a value the combo has is left out: values name one option.
		kept := opts[:0]
		for _, o := range opts {
			if _, ok := c.find(o.Value); !ok && !slices.ContainsFunc(kept, func(k Option) bool { return k.Value == o.Value }) {
				kept = append(kept, o)
			}
		}
		opts := kept
		c.edit(func(s []comboSection) []comboSection {
			i := slices.IndexFunc(s, func(x comboSection) bool { return x.title != "" && x.title == title })
			if i < 0 {
				return append(s, comboSection{title: title, icon: bmp, opts: opts, sub: sub})
			}
			s[i].opts, s[i].sub = append(s[i].opts, opts...), s[i].sub || sub
			if bmp != nil {
				s[i].icon = bmp
			}
			return s
		})
	})
	return c
}

// SetSectionValue makes the title of the section titled title an option
// of value v, which the user can choose as the others, and Value, Text and
// SetValue give and take; "" makes it a title again, which chooses nothing.
// v must differ from the other values. A submenu's chosen title is the
// first option of its list.
func (c *ComboBoxWidget) SetSectionValue(title, v string) *ComboBoxWidget {
	c.change(func() {
		c.edit(func(s []comboSection) []comboSection {
			for i := range s {
				if s[i].title != "" && s[i].title == title {
					s[i].value = v
				}
			}
			return s
		})
	})
	return c
}

// RemoveSection removes the section titled title and its options.
func (c *ComboBoxWidget) RemoveSection(title string) *ComboBoxWidget {
	c.change(func() {
		c.edit(func(s []comboSection) []comboSection {
			return slices.DeleteFunc(s, func(x comboSection) bool { return x.title != "" && x.title == title })
		})
	})
	return c
}

// RemoveOption removes the option of value v; a section title of value v
// becomes a title again.
func (c *ComboBoxWidget) RemoveOption(v string) *ComboBoxWidget {
	c.change(func() {
		c.edit(func(s []comboSection) []comboSection {
			for i := range s {
				s[i].opts = slices.DeleteFunc(s[i].opts, func(o Option) bool { return o.Value == v })
				if s[i].value == v {
					s[i].value = ""
				}
			}
			return s
		})
	})
	return c
}

// SetOptionText changes the text of the option of value v.
func (c *ComboBoxWidget) SetOptionText(v, text string) *ComboBoxWidget {
	c.change(func() {
		c.edit(func(s []comboSection) []comboSection {
			for i := range s {
				for j := range s[i].opts {
					if s[i].opts[j].Value == v {
						s[i].opts[j].Text = text
					}
				}
			}
			return s
		})
	})
	return c
}

// SectionLen returns how many options the section titled title holds.
func (c *ComboBoxWidget) SectionLen(title string) int {
	mu.Lock()
	defer mu.Unlock()
	for _, s := range c.sections {
		if s.title == title {
			return len(s.opts)
		}
	}
	return 0
}

func (c *ComboBoxWidget) OnChange(fn func()) *ComboBoxWidget {
	c.change(func() { c.onChange = fn })
	return c
}

// Shows shows controls while the option of value v is chosen, and hides
// them while none of the values they are shown for is. Shows of a value and
// a control it has already adds nothing.
//
// Every change of the choice applies at once: the user's, a setter's, a
// binding's, an option removed. A SetVisible of one of the controls lasts
// until the choice next changes. A nil control is left out.
//
//	mode := widget.ComboBox(widget.Option{Value: "none", Text: "None"}, widget.Option{Value: "http", Text: "HTTP"}).
//		Shows("http", hostBox, authBox)
func (c *ComboBoxWidget) Shows(value string, controls ...Control) *ComboBoxWidget {
	c.change(func() {
		showChosen = applyShows
		s, _ := c.shows.(*comboShows)
		if s == nil {
			s = &comboShows{}
			c.shows = s
		}
		for _, w := range controls {
			// A pair it holds already is left out: applyShows walks the list.
			if p := (comboShow{value, w}); w != nil && !slices.Contains(s.list, p) {
				s.list = append(s.list, p)
			}
		}
		applyShows(c, true)
	})
	return c
}

// showChosen is applyShows, set by Shows: an app that calls none links none
// of it. Under mu.
var showChosen func(c *ComboBoxWidget, always bool)

// applyShows shows and hides the controls of c's Shows, if any, when the
// choice changed since they were last. Each change of the choice calls it.
// Under mu.
func (c *ComboBoxWidget) applyShows() {
	if c.shows != nil {
		showChosen(c, false)
	}
}

// applyShows shows the controls of c's Shows for the option chosen, and
// hides the others, as SetVisible does: when the choice changed since they
// were last, or always. Under mu.
func applyShows(c *ComboBoxWidget, always bool) {
	cs := c.shows.(*comboShows)
	o, ok := c.chosen()
	if !always && o.Value == cs.shownFor {
		return
	}
	cs.shownFor = o.Value
	for i, s := range cs.list {
		if slices.ContainsFunc(cs.list[:i], func(p comboShow) bool { return p.ctl == s.ctl }) {
			continue // applied with its first
		}
		on := false
		for _, p := range cs.list[i:] {
			on = on || ok && p.ctl == s.ctl && p.value == o.Value
		}
		if b := s.ctl.base(); b.hidden == on {
			b.setHidden(!on) // SetVisible's, under the lock held
			b.changed()
		}
	}
}

// comboKind is how a combo is built: a drop-down, a menu with submenus, or a
// field typed into.
type comboKind uint8

const (
	comboPlain comboKind = iota
	comboMenu
	comboEditable
)

// kind returns how c is built. Under mu.
func (c *ComboBoxWidget) kind() comboKind {
	switch {
	case c.editable:
		return comboEditable
	case slices.ContainsFunc(c.sections, func(s comboSection) bool { return s.sub }):
		return comboMenu
	}
	return comboPlain
}

// remake makes the combo anew as it changes kind.
func (c *ComboBoxWidget) remake(ctx *ui.Context, place func()) {
	ui.DynamicOn(read(&c.core, c.kind), func(comboKind) { place() })
}

func (c *ComboBoxWidget) build(ctx *ui.Context) ui.Element {
	mu.Lock()
	k := c.kind()
	mu.Unlock()
	switch k {
	case comboEditable:
		return c.buildEditable(ctx)
	case comboMenu:
		return c.buildMenu(ctx)
	}
	s := c.value.signal(&c.core, "value")
	sel := ui.SelectBase(s).TabKeepsOpen()
	sel.Trigger.OnChange(c.committed(&c.value, s))
	comboTrigger(ctx, sel.Trigger, read(&c.core, c.textOf)).Value(read(&c.core, c.boundValue))
	press := pressed(ctx)
	sel.Popup(func(panel ui.Element) {
		comboPanel(ctx, panel)
		c.options(ctx, func(s comboSection, i int) {
			if s.value != "" {
				comboOption(ctx, sel.Item(s.value).Label(s.title).OnPress(press), func() { sectionTitle(ctx, s, false) })
			} else if s.title != "" {
				sectionHeader(ctx, s)
			}
			for _, o := range s.opts {
				comboOption(ctx, sel.Item(o.Value).Label(o.Text).OnPress(press), func() { ui.Text(o.Text).Style(style.SingleLine(true)) })
			}
		})
	}, comboPlace)
	return sel.Trigger
}

// options makes the sections of a popup with fn, each with its index, again
// as they change while it shows.
func (c *ComboBoxWidget) options(ctx *ui.Context, fn func(s comboSection, i int)) {
	ui.DynamicOn(read(&c.core, func() int { return c.sets }), func(int) {
		mu.Lock()
		sections := slices.Clone(c.sections)
		mu.Unlock()
		for i, s := range sections {
			fn(s, i)
		}
	})
}

// committed returns ui's OnChange of m, the combo's choice or text, edited in
// s: edited's, with the Shows applied under the lock it commits under, before
// OnChange runs, and the binding given the Value, or the text it binds.
func (c *ComboBoxWidget) committed(m *mirror[string], s *ui.Signal[string]) func() {
	return func() {
		var (
			v       string
			fn      func()
			write   func(any)
			changed bool
		)
		locked(func() {
			if changed = m.commit(&c.core, s); changed {
				c.applyShows()
				v, fn, write = c.boundValue(), c.onChange, c.bound.write
			}
		})
		if changed && (fn != nil || write != nil) {
			Post(func() {
				if fn != nil {
					fn()
				}
				if write != nil {
					write(v)
				}
			})
		}
	}
}

// boundValue is what Bind's set gets of c: its text when it binds the text,
// else the chosen option's Value. Under mu.
func (c *ComboBoxWidget) boundValue() string {
	if c.editable && c.bindsText {
		return c.text.value
	}
	o, _ := c.chosen()
	return o.Value
}

// comboTrigger gives e the look of ui.Select's trigger, from public API,
// showing text.
func comboTrigger(ctx *ui.Context, e ui.Element, text func() string) ui.Element {
	e.Style(style.Dynamic(func() style.Attr {
		t := ctx.Theme()
		return style.Of(style.Direction(style.Horizontal), style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius),
			style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Surface),
			style.Justify(style.SpaceBetween), style.Align(style.Center), style.Gap(t.Space(2)), style.MinWidth(t.Space(35)))
	}))
	fieldLook(ctx, e, false)
	return e.Children(func() {
		ui.Text(text).Style(style.SingleLine(true))
		chevron(ctx, false)
	})
}

// chevron shows the drop-down's arrow, down, or toward where a submenu opens.
func chevron(ctx *ui.Context, sub bool) {
	ui.Icon(chevronDown).Style(style.Dynamic(func() style.Attr {
		t := ctx.Theme()
		var deg float32
		if sub {
			deg = -90
			if ctx.Direction() == ui.RightToLeft {
				deg = 90
			}
		}
		return style.Of(style.FontSize(t.Space(3)), style.TextColor(t.TextMuted), style.Rotate(deg))
	}))
}

// comboPlace places a combo's popup below it, as wide as it even where the
// combo reaches the window's edges.
var comboPlace = ui.Placement{Offset: 4, EdgeMargin: -1}

// comboPanel gives a combo's popup, or a submenu of it, its look.
func comboPanel(ctx *ui.Context, panel ui.Element) {
	panel.Style(style.Dynamic(func() style.Attr {
		t, sh := ctx.Theme(), skinhook.Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.18)}
		if tk, _ := skinOf(ctx); tk != nil {
			sh = tk.PopupShadow
		}
		return style.Of(style.MarginTop(t.Space(1)), style.Padding(t.Space(1)), style.Radius(t.Radius+2), style.Overflow(style.Scroll),
			style.Background(t.Background), style.BorderWidth(1), style.BorderColor(t.Border),
			style.Shadow(style.BoxShadow{Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread, Color: sh.Color}))
	}))
}

// comboOption gives item, an option of a combo's popup, its look: the
// option chosen on the surface, the one the keys or the pointer are on in
// the highlight; and the children fn makes.
func comboOption(ctx *ui.Context, item ui.Element, fn func()) ui.Element {
	item.Style(style.Dynamic(func() style.Attr {
		t := ctx.Theme()
		bg, fg := highlightOf(t)
		return style.Of(style.Direction(style.Horizontal), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius),
			style.Gap(t.Space(1.5)), style.Align(style.Center),
			style.Checked(style.Background(t.Surface)), style.Focused(style.Background(bg), style.TextColor(fg)))
	}))
	return item.Children(fn)
}

// typedOption gives an option of an editable combo the look of comboOption: ui
// marks the one the keys or the pointer are on as checked, and the text is the
// value, so none is chosen.
func typedOption(ctx *ui.Context, item ui.Element, fn func()) ui.Element {
	return comboOption(ctx, item, fn).Style(style.Dynamic(func() style.Attr {
		bg, fg := highlightOf(ctx.Theme())
		return style.Checked(style.Background(bg), style.TextColor(fg))
	}))
}

// highlightOf returns the fill and the text of the option the keys or the
// pointer are on: the skin's RowSelected and the text of a selected row
// (Text when zero), or the accent where it sets none, as ui's options. The
// fork's theme held the row colors; ui 1.0's has none, so they are the skin's
// tokens in t's appearance.
func highlightOf(t *ui.Theme) (bg, fg style.Color) {
	tk := skinhook.Get(t.Dark)
	if tk == nil || tk.RowSelected.A == 0 {
		return t.Accent, t.AccentText
	}
	if fg = skinhook.RowText(tk); fg.A == 0 {
		fg = t.Text
	}
	return tk.RowSelected, fg
}

// sectionHeader shows the title of a section that is no option. A press on
// it leaves the keys on the option they were on.
func sectionHeader(ctx *ui.Context, s comboSection) {
	ui.Row().KeepFocus().Style(style.Dynamic(func() style.Attr {
		t := ctx.Theme()
		return style.Of(style.Gap(t.Space(1.5)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Align(style.Center))
	})).Children(func() { sectionTitle(ctx, s, true) })
}

// sectionTitle shows a section's icon and title: muted when it is a header
// only.
func sectionTitle(ctx *ui.Context, s comboSection, header bool) {
	if s.icon != nil {
		side := func() float32 { return iconSide(ctx) }
		ui.Image(s.icon).Style(style.Width(side), style.Height(side))
	}
	e := ui.Text(s.title).Style(style.FontWeight(style.Bold))
	if header {
		e.Style(style.Dynamic(func() style.Attr { return style.TextColor(ctx.Theme().TextMuted) }))
	} else {
		e.Style(style.SingleLine(true))
	}
}

// buildMenu builds a combo with a submenu: a menu button in the look of
// the drop-down, whose menu holds the options as radio items and the
// submenus' titles as items opening them.
func (c *ComboBoxWidget) buildMenu(ctx *ui.Context) ui.Element {
	s := c.value.signal(&c.core, "value")
	pick := c.committed(&c.value, s)
	m := ui.MenuBase(ui.NewSignal(false))
	comboTrigger(ctx, m.Trigger, read(&c.core, c.textOf)).Value(read(&c.core, c.boundValue))
	option := func(m *ui.MenuParts, o Option, fn func()) {
		comboOption(ctx, m.RadioItem(s, o.Value).Label(o.Text).OnClick(func() { s.Set(o.Value); pick() }), fn)
	}
	options := func(m *ui.MenuParts, s comboSection) {
		if s.value != "" {
			option(m, Option{s.value, s.title}, func() { sectionTitle(ctx, s, false) })
		}
		for _, o := range s.opts {
			option(m, o, func() { ui.Text(o.Text).Style(style.SingleLine(true)) })
		}
	}
	m.Popup(func(panel ui.Element) {
		comboPanel(ctx, panel)
		panel.Style(style.MinWidth(m.Trigger.Bounds().W)) // as wide as the combo, as its drop-down; not the submenus
		c.options(ctx, func(s comboSection, i int) {
			switch {
			case s.sub:
				sub := m.Submenu()
				comboOption(ctx, sub.Trigger.Label(s.title), func() {
					sectionTitle(ctx, s, false)
					ui.Box().Style(style.Grow(1))
					chevron(ctx, true)
				})
				sub.Popup(func(panel ui.Element) {
					comboPanel(ctx, panel)
					options(sub, s)
				})
				return
			case s.title != "" && s.value == "":
				sectionHeader(ctx, s)
			}
			options(m, s)
		})
	}, comboPlace)
	return m.Trigger
}

// buildEditable builds an Editable combo: a text input with a chevron in
// the look of the drop-down, whose popup shows the options that match
// what the user typed.
func (c *ComboBoxWidget) buildEditable(ctx *ui.Context) ui.Element {
	s := c.text.signal(&c.core, "text")
	typed := c.committed(&c.text, s)
	frame := ui.Row().Style(style.Dynamic(func() style.Attr {
		t := ctx.Theme()
		return style.Of(style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Surface),
			style.Align(style.Center), style.MinWidth(t.Space(35)))
	}))
	fieldLook(ctx, frame, true)
	return frame.Children(func() {
		cb := ui.ComboboxBase(s)
		c.takesFocus(cb.Input.Element)
		cb.Input.Style(style.Dynamic(func() style.Attr {
			t := ctx.Theme()
			return style.Of(style.Grow(1), style.Padding(t.Space(1.5), t.Space(3)), style.BorderWidth(0), style.Background(style.Color{}))
		}))
		cb.Input.ContentWidth(inputWidth)
		cb.Input.OnChange(typed)
		win := windowOf(ctx)
		cb.Input.OnSubmit(func() { acceptForm(win) }) // Enter clicks the form's accept button
		cb.Popup(func(panel ui.Element) {
			comboPanel(ctx, panel)
			c.options(ctx, func(sec comboSection, i int) {
				ui.DynamicOn(func() string {
					if !cb.Filtering() {
						return ""
					}
					return strings.ToLower(strings.TrimSpace(s.Get()))
				}, func(q string) {
					shown := sec.opts
					if q != "" {
						shown = matchingOptions(sec.opts, q)
					}
					// A title of a value is an option, filtered as the others.
					title := sec.value != "" && (q == "" || len(matchingOptions([]Option{{sec.value, sec.title}}, q)) > 0)
					if len(shown) == 0 && !title {
						return
					}
					switch {
					case title:
						typedOption(ctx, cb.Item(sec.title).Label(sec.title), func() { sectionTitle(ctx, sec, false) }).OnClick(typed)
					case sec.title != "":
						sectionHeader(ctx, sec)
					}
					for _, o := range shown {
						typedOption(ctx, cb.Item(o.Text).Label(o.Text), func() { ui.Text(o.Text).Style(style.SingleLine(true)) }).OnClick(typed)
					}
				})
			})
		})
		chevron(ctx, false)
	})
}

// matchingOptions returns the options whose text holds query (lower case),
// those that start with it first.
func matchingOptions(opts []Option, query string) []Option {
	var starts, holds []Option
	for _, o := range opts {
		switch l := strings.ToLower(o.Text); {
		case strings.HasPrefix(l, query):
			starts = append(starts, o)
		case strings.Contains(l, query):
			holds = append(holds, o)
		}
	}
	return append(starts, holds...)
}

// ProgressBarWidget shows how far a task is.
type ProgressBarWidget struct {
	common[ProgressBarWidget]
	fraction float64
	text     string
}

func ProgressBar() *ProgressBarWidget {
	p := &ProgressBarWidget{}
	p.init(p)
	p.still, p.names = true, true
	return p
}

// SetFraction sets how far the task is, 0 to 1; a negative fraction shows
// a task of unknown length.
func (p *ProgressBarWidget) SetFraction(f float64) *ProgressBarWidget {
	p.change(func() { p.fraction = f })
	return p
}

// SetText sets the text shown under the bar.
func (p *ProgressBarWidget) SetText(s string) *ProgressBarWidget {
	p.change(func() { p.text = s })
	return p
}

func (p *ProgressBarWidget) build(c *ui.Context) ui.Element {
	fraction, text := read(&p.core, func() float64 { return p.fraction }), read(&p.core, func() string { return p.text })
	return ui.Column().Style(style.Gap(func() float32 { return c.Theme().Space(1) })).Children(func() {
		ui.ProgressBar(fraction).Label(read(&p.core, func() string { return p.accName }))
		ui.Show(func() bool { return text() != "" }, func() {
			ui.Text(text).Style(style.Dynamic(func() style.Attr { return style.TextColor(c.Theme().TextMuted) }))
		})
	})
}

// SpinnerWidget shows that something is busy while started.
type SpinnerWidget struct {
	common[SpinnerWidget]
	running bool
}

func Spinner() *SpinnerWidget {
	s := &SpinnerWidget{}
	s.init(s)
	s.still = true
	return s
}

func (s *SpinnerWidget) Start() *SpinnerWidget { s.change(func() { s.running = true }); return s }
func (s *SpinnerWidget) Stop() *SpinnerWidget  { s.change(func() { s.running = false }); return s }

func (s *SpinnerWidget) build(c *ui.Context) ui.Element {
	return ui.Box().Children(func() {
		ui.Show(read(&s.core, func() bool { return s.running }), func() { ui.Spinner() })
	})
}
