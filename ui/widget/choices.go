//go:build widget_unported

package widget

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// NumericUpDownWidget edits a number between min and max.
type NumericUpDownWidget struct {
	edit func() // editedOnce's
	common[NumericUpDownWidget]
	min, max, step float64
	value          mirror[float64]
	onChange       func()
	onEnter        func()
	name           string
	side           bool // SideButtons
}

// NumericUpDown makes a number input from min to max, stepping by step.
func NumericUpDown(min, max, step float64) *NumericUpDownWidget {
	s := &NumericUpDownWidget{min: min, max: max, step: math.Abs(step)}
	s.value.set(min)
	s.init(s)
	s.lookAs(skinhook.KindField)
	return s
}

func (s *NumericUpDownWidget) Value() float64 { mu.Lock(); defer mu.Unlock(); return s.value.value }
func (s *NumericUpDownWidget) Int() int       { return int(math.Round(s.Value())) }
func (s *NumericUpDownWidget) SetValue(v float64) *NumericUpDownWidget {
	s.change(func() { s.value.set(v) })
	return s
}

// SideButtons gives the number the look of ui.NumberInput: − and + buttons
// beside its box, which are then the controls apart from it that Apply does
// not style; Apply styles the row holding the box and the buttons. Without
// it, the number is a classic spin box, as WinForms' NumericUpDown: its
// arrows, an up one over a down one, are joined at the end of the box,
// and Apply (Style, tw) styles that box: background, border, radius,
// padding and size.
func (s *NumericUpDownWidget) SideButtons() *NumericUpDownWidget {
	s.change(func() { s.side = true })
	return s
}

// OnEnter runs fn when the user presses Enter in the number.
func (s *NumericUpDownWidget) OnEnter(fn func()) *NumericUpDownWidget {
	s.change(func() { s.onEnter = fn })
	return s
}

func (s *NumericUpDownWidget) OnChange(fn func()) *NumericUpDownWidget {
	s.change(func() { s.onChange = fn })
	return s
}

// SetAccessibleName names the number for assistive technology, which reads it
// before the buttons' "Increase" and "Decrease": "Copies Increase". The label of a
// Fields row names it too, when it has no name of its own.
func (s *NumericUpDownWidget) SetAccessibleName(name string) *NumericUpDownWidget {
	s.change(func() { s.name = name })
	return s
}

func (s *NumericUpDownWidget) build(c *ui.Context) ui.Element {
	p, changed := s.value.bind()
	if changed && s.onChange != nil {
		Post(s.onChange)
	}
	box := ui.SpinBox
	if s.side {
		box = ui.NumberInput
	}
	e := box(c, p, s.min, s.max, s.step).OnChange(editedOnce(&s.edit, &s.value, &s.bound, &s.onChange))
	if s.name != "" {
		e.Label(s.name)
	}
	if e.Submitted() {
		if h := s.onEnter; h != nil {
			Post(h)
		} else if h := formAccept; h != nil {
			h() // Enter clicks the form's accept button
		}
	}
	return e
}

// RangeSpinWidget edits a range: two numbers, with text between and after.
type RangeSpinWidget struct {
	common[RangeSpinWidget]
	lo, hi          *NumericUpDownWidget
	between, suffix string
}

// RangeSpin makes two number inputs, the low one from min1 to max1 and the
// high one from min2 to max2, with between and suffix shown around them.
func RangeSpin(min1, max1, min2, max2, step float64, between, suffix string) *RangeSpinWidget {
	r := &RangeSpinWidget{lo: NumericUpDown(min1, max1, step), hi: NumericUpDown(min2, max2, step), between: between, suffix: suffix}
	r.lo.name, r.hi.name = "minimum", "maximum"
	r.init(r)
	return r
}

func (r *RangeSpinWidget) Values() (lo, hi float64) { return r.lo.Value(), r.hi.Value() }
func (r *RangeSpinWidget) Ints() (lo, hi int)       { return r.lo.Int(), r.hi.Int() }
func (r *RangeSpinWidget) SetValues(lo, hi float64) *RangeSpinWidget {
	r.lo.SetValue(lo)
	r.hi.SetValue(hi)
	return r
}

// SideButtons gives both numbers NumericUpDown.SideButtons' look: − and +
// buttons beside each box, instead of the arrows joined at its end.
func (r *RangeSpinWidget) SideButtons() *RangeSpinWidget {
	r.lo.SideButtons()
	r.hi.SideButtons()
	return r
}

// SetAccessibleNames names the two numbers for assistive technology; without
// them they are "minimum" and "maximum", as a range slider's knobs are.
func (r *RangeSpinWidget) SetAccessibleNames(low, high string) *RangeSpinWidget {
	r.lo.SetAccessibleName(low)
	r.hi.SetAccessibleName(high)
	return r
}

func (r *RangeSpinWidget) OnChange(fn func()) *RangeSpinWidget {
	r.lo.OnChange(fn)
	r.hi.OnChange(fn)
	return r
}

func (r *RangeSpinWidget) build(c *ui.Context) ui.Element {
	return ui.Row(c).Gap(c.Theme().Space(2)).Children(func() {
		outer := axis
		axis = horizontal
		defer func() { axis = outer }()
		render(c, r.lo)
		if r.between != "" {
			ui.Text(c, r.between)
		}
		render(c, r.hi)
		if r.suffix != "" {
			ui.Text(c, r.suffix)
		}
	})
}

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
	// menuOpen says the popup of a combo with a submenu shows. Only the
	// drawing thread touches it. menuHides is the hides it saw: the combo
	// out of sight, or its form shown again, closes it, as ui closes the
	// popup of a select kept hidden.
	menuOpen  bool
	menuHides int
	// shows is Shows' *comboShows, nil until it is called: as an any, an
	// app that never calls it links none of its types.
	shows any
}

// comboShows is what Shows keeps of a combo: the controls, each with a
// value it shows for; the value chosen when they were last shown or
// hidden; and the trigger's OnChange, which applies them with the pick.
type comboShows struct {
	list     []comboShow
	shownFor string
	pick     func()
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

// chevronDown is Lucide's chevron-down (ISC license).
var chevronDown = lucide(`<path d="m6 9 6 6 6-6"/>`)

// ComboBox makes a drop-down of opts, none chosen.
func ComboBox(opts ...Option) *ComboBoxWidget {
	c := &ComboBoxWidget{sections: []comboSection{{opts: slices.Clone(opts)}}}
	c.init(c)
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
// them while none of the values they are shown for is.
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
		showsPick = func(c *ComboBoxWidget) func() { return c.shows.(*comboShows).pick }
		s, _ := c.shows.(*comboShows)
		if s == nil {
			// The pick, as edited takes it, with the shows applied under the
			// same lock, before OnChange runs.
			s = &comboShows{pick: func() {
				mu.Lock()
				c.pick(c.value.shown)
				mu.Unlock()
			}}
			c.shows = s
		}
		for _, w := range controls {
			if w != nil {
				s.list = append(s.list, comboShow{value, w})
			}
		}
		applyShows(c, true)
	})
	return c
}

// showChosen is applyShows, and showsPick returns the pick of a combo's
// shows, set by Shows: an app that calls none links none of it. Under mu.
var (
	showChosen func(c *ComboBoxWidget, always bool)
	showsPick  func(c *ComboBoxWidget) func()
)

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
		s.ctl.base().setVisible(on)
	}
}

func (c *ComboBoxWidget) build(ctx *ui.Context) ui.Element {
	if c.editable {
		return c.buildEditable(ctx)
	}
	p, changed := c.value.bind()
	if changed && c.onChange != nil {
		Post(c.onChange)
	}
	t, sections := ctx.Theme(), c.sections
	text := ""
	if o, ok := c.find(*p); ok {
		text = o.Text
	}
	if slices.ContainsFunc(sections, func(s comboSection) bool { return s.sub }) {
		return c.buildMenu(ctx, p, text)
	}
	sel := ui.SelectBase(ctx, p)
	picked := edited(&c.value, &c.bound, c.onChange)
	if c.shows != nil {
		picked = showsPick(c)
	}
	comboTrigger(ctx, sel.Trigger, text).OnChange(picked)
	sel.Popup(func(panel ui.Element) {
		comboPanel(ctx, panel)
		for i, s := range sections {
			if s.value != "" {
				comboOption(t, sel.Item(s.value), s.value == *p, func() { sectionTitle(ctx, s, false) })
			} else if s.title != "" {
				ui.Row(ctx.Key(sectionKey(i))).Gap(t.Space(1.5)).Padding(t.Space(1.5), t.Space(2.5)).
					AlignItems(ui.Center).Children(func() { sectionTitle(ctx, s, true) })
			}
			for _, o := range s.opts {
				comboOption(t, sel.Item(o.Value), o.Value == *p, func() { ui.Text(ctx, o.Text).SingleLine() })
			}
		}
	})
	return sel.Trigger
}

// comboTrigger gives e the look of ui.Select's trigger (ui/widgets.go
// coreSelect), from public API, showing text.
func comboTrigger(ctx *ui.Context, e ui.Element, text string) ui.Element {
	t := ctx.Theme()
	if h := t.Metrics.ControlHeight; h > 0 {
		e.MinHeight(h)
	}
	return e.Padding(t.Space(1.5), t.Space(3)).Radius(t.Radius).Border(1, t.Outline()).Background(t.Surface).
		Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(t.Space(2)).MinWidth(t.Space(35)).
		Children(func() {
			ui.Text(ctx, text).SingleLine()
			ui.Icon(ctx, chevronDown).FontSize(t.Space(3)).TextColor(t.TextMuted)
		})
}

// comboPanel gives a combo's popup, or a submenu of it, its look.
func comboPanel(ctx *ui.Context, panel ui.Element) {
	t, sh := ctx.Theme(), skinhook.Shadow{Y: 6, Blur: 20, Color: ui.RGBA(0, 0, 0, 0.18)}
	if tk, _ := skinOf(ctx); tk != nil {
		sh = tk.PopupShadow
	}
	panel.Margin(t.Space(1), 0, 0, 0).Padding(t.Space(1)).Radius(t.Radius+2).
		Background(t.Background).Border(1, t.Border).Shadow(0, sh.Y, sh.Blur, sh.Spread, sh.Color)
}

// comboOption gives item, an option of a combo's popup, its look, chosen
// or not, and the children fn builds.
func comboOption(t *ui.Theme, item ui.Element, chosen bool, fn func()) ui.Element {
	item.Padding(t.Space(1.5), t.Space(2.5)).Radius(t.Radius).Gap(t.Space(1.5)).AlignItems(ui.Center)
	if h := t.Metrics.RowHeight; h > 0 {
		item.MinHeight(h).PaddingY(0)
	}
	switch {
	case item.Highlighted():
		bg, fg := highlightOf(t)
		item.Background(bg).TextColor(fg)
	case chosen:
		item.Background(t.Surface)
	}
	return item.Children(fn)
}

// highlightOf returns the fill and the text of the option the keys or the
// pointer are on: the theme's RowSelected and RowSelectedText (Text when
// zero), or the accent where it sets none, as ui's options.
func highlightOf(t *ui.Theme) (bg, fg ui.Color) {
	if t.RowSelected.A == 0 {
		return t.Accent, t.AccentText
	}
	fg = t.RowSelectedText
	if fg.A == 0 {
		fg = t.Text
	}
	return t.RowSelected, fg
}

// sectionTitle shows a section's icon and title: muted when it is a header
// only.
func sectionTitle(ctx *ui.Context, s comboSection, header bool) {
	if s.icon != nil {
		side := iconSide(ctx)
		ui.Image(ctx, s.icon).Width(side).Height(side)
	}
	e := ui.Text(ctx, s.title).Bold()
	if header {
		e.TextColor(ctx.Theme().TextMuted)
	} else {
		e.SingleLine()
	}
}

// buildMenu builds a combo with a submenu: a menu button in the look of
// the drop-down, whose menu holds the options as radio items and the
// submenus' titles as items opening them. Under mu, while building.
func (c *ComboBoxWidget) buildMenu(ctx *ui.Context, p *string, text string) ui.Element {
	t, sections := ctx.Theme(), c.sections
	if c.menuHides != c.hides {
		c.menuOpen, c.menuHides = false, c.hides
	}
	m := ui.MenuBase(ctx, &c.menuOpen)
	comboTrigger(ctx, m.Trigger, text)
	if !c.menuOpen && m.Trigger.Shortcut(0, ui.KeyUp) {
		c.menuOpen = true // Up opens it too, as a plain combo's
	}
	chevron := float32(-90)
	if ctx.Direction() == ui.RightToLeft {
		chevron = 90
	}
	option := func(o Option, fn func()) {
		if item := m.RadioItem(o.Value == *p); comboOption(t, item, o.Value == *p, fn).Clicked() {
			c.pick(o.Value)
		}
	}
	options := func(s comboSection) {
		if s.value != "" {
			option(Option{s.value, s.title}, func() { sectionTitle(ctx, s, false) })
		}
		for _, o := range s.opts {
			option(o, func() { ui.Text(ctx, o.Text).SingleLine() })
		}
	}
	m.Popup(func(panel ui.Element) {
		comboPanel(ctx, panel)
		panel.MinWidth(m.Trigger.Bounds().W) // as wide as the combo, as its drop-down; not the submenus

		for i, s := range sections {
			switch {
			case s.sub:
				item := comboOption(t, m.SubmenuItem(), false, func() {
					sectionTitle(ctx, s, false)
					ui.Box(ctx).Grow(1)
					ui.Icon(ctx, chevronDown).FontSize(t.Space(3)).TextColor(t.TextMuted).Rotate(chevron)
				})
				m.Submenu(item, func(panel ui.Element) {
					comboPanel(ctx, panel)
					options(s)
				})
				continue
			case s.title != "" && s.value == "":
				ui.Row(ctx.Key(sectionKey(i))).Gap(t.Space(1.5)).Padding(t.Space(1.5), t.Space(2.5)).
					AlignItems(ui.Center).Children(func() { sectionTitle(ctx, s, true) })
			}
			options(s)
		}
	})
	return m.Trigger
}

// pick takes the option of value v the user chose in a combo's menu. Under
// mu, while building.
func (c *ComboBoxWidget) pick(v string) {
	if c.value.value == v {
		return
	}
	c.value.value, c.value.shown, c.value.dirty = v, v, false
	c.applyShows()
	h, write := c.onChange, c.bound.write
	Post(func() {
		if h != nil {
			h()
		}
		if write != nil {
			write(v)
		}
	})
}

// buildEditable builds an Editable combo: a text input with a chevron in
// the look of the drop-down, whose popup shows the options that match
// what the user typed. Under mu, while building.
func (c *ComboBoxWidget) buildEditable(ctx *ui.Context) ui.Element {
	p, _ := c.text.bind()
	t, sections := ctx.Theme(), c.sections
	frame := ui.Row(ctx).Radius(t.Radius).Border(1, t.Outline()).Background(t.FieldFill()).
		AlignItems(ui.Center).MinWidth(t.Space(35))
	if h := t.Metrics.ControlHeight; h > 0 {
		frame.MinHeight(h)
	}
	frame.Children(func() {
		cb := ui.ComboboxBase(ctx, p)
		cb.Input.Grow(1).Padding(t.Space(1.5), t.Space(3)).OnChange(c.typed())
		c.inner = cb.Input
		if h := formAccept; h != nil {
			cb.Input.OnSubmit(h) // Enter clicks the form's accept button
		}
		cb.Popup(func(panel ui.Element) {
			comboPanel(ctx, panel)
			typed := strings.ToLower(strings.TrimSpace(*p))
			for i, s := range sections {
				shown := s.opts
				if cb.Filtering() && typed != "" {
					shown = matchingOptions(s.opts, typed)
				}
				// A title of a value is an option, filtered as the others.
				title := s.value != "" && (!cb.Filtering() || typed == "" || len(matchingOptions([]Option{{s.value, s.title}}, typed)) > 0)
				if len(shown) == 0 && !title {
					continue
				}
				switch {
				case title:
					comboOption(t, cb.Item(s.value), false, func() { sectionTitle(ctx, s, false) })
				case s.title != "":
					ui.Row(ctx.Key(sectionKey(i))).Gap(t.Space(1.5)).Padding(t.Space(1.5), t.Space(2.5)).
						AlignItems(ui.Center).Children(func() { sectionTitle(ctx, s, true) })
				}
				for _, o := range shown {
					item := cb.Item(o.Value).Padding(t.Space(1.5), t.Space(2.5)).Radius(t.Radius)
					if h := t.Metrics.RowHeight; h > 0 {
						item.MinHeight(h).PaddingY(0).AlignItems(ui.Center)
					}
					if item.Highlighted() {
						bg, fg := highlightOf(t)
						item.Background(bg).TextColor(fg)
					}
					item.Children(func() { ui.Text(ctx, o.Text).SingleLine() })
				}
			}
		})
		if v, ok := cb.Chosen(); ok {
			if o, ok := c.find(v); ok {
				c.choose(o)
			}
		}
		ui.Icon(ctx, chevronDown).FontSize(t.Space(3)).TextColor(t.TextMuted).Margin(0, t.Space(3), 0, 0)
	})
	return frame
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

// typed is ui's OnChange for the text of an Editable combo: the user typed.
func (c *ComboBoxWidget) typed() func() {
	return func() {
		mu.Lock()
		changed := c.text.value != c.text.shown
		c.text.value, c.text.dirty = c.text.shown, false
		c.report(changed)
		mu.Unlock()
	}
}

// choose takes the option the user chose from the popup. Under mu.
func (c *ComboBoxWidget) choose(o Option) {
	changed := c.text.value != o.Text
	c.text.value, c.text.shown, c.text.dirty = o.Text, o.Text, false
	c.report(changed)
}

// report runs OnChange and the binding's write after an edit of the user,
// on the event goroutine. Under mu.
func (c *ComboBoxWidget) report(changed bool) {
	if !changed {
		return
	}
	c.applyShows()
	h, write := c.onChange, c.bound.write
	v := c.text.value
	if !c.bindsText {
		o, _ := c.byText(v)
		v = o.Value
	}
	Post(func() {
		if h != nil {
			h()
		}
		if write != nil {
			write(v)
		}
	})
}

// TagSelectWidget is a choice of several options shown as chips.
type TagSelectWidget struct {
	common[TagSelectWidget]
	opts     []Option
	on       []mirror[bool]
	onChange func()
	// ordered is SetOrdered's build, nil without it: reached from
	// SetOrdered alone, so an app that keeps option order does not link it.
	ordered func(*ui.Context) ui.Element
	picks   []int // the chosen options' indexes, in pick order, while ordered
}

func TagSelect(opts ...Option) *TagSelectWidget {
	g := &TagSelectWidget{opts: opts, on: make([]mirror[bool], len(opts))}
	g.init(g)
	return g
}

// Values returns the values of the chosen options, in option order, or in
// the order they were picked with SetOrdered.
func (g *TagSelectWidget) Values() []string {
	mu.Lock()
	defer mu.Unlock()
	var vs []string
	if g.ordered != nil {
		g.reorder()
		for _, i := range g.picks {
			vs = append(vs, g.opts[i].Value)
		}
		return vs
	}
	for i, o := range g.opts {
		if g.on[i].value {
			vs = append(vs, o.Value)
		}
	}
	return vs
}

// SetValues chooses the options of vs, in the order of vs with SetOrdered,
// dropping values that are no option's and repeats.
func (g *TagSelectWidget) SetValues(vs ...string) *TagSelectWidget {
	g.change(func() {
		for i, o := range g.opts {
			g.on[i].set(slices.Contains(vs, o.Value))
		}
		g.picks = g.picks[:0]
		for _, v := range vs {
			for i, o := range g.opts {
				if o.Value == v && !slices.Contains(g.picks, i) {
					g.picks = append(g.picks, i)
				}
			}
		}
	})
	return g
}

// SetOrdered makes Values return the chosen options in the order the user
// picked them, shown as chips in that order above the toggles.
func (g *TagSelectWidget) SetOrdered(on bool) *TagSelectWidget {
	g.change(func() {
		if !on {
			g.ordered = nil
			return
		}
		g.ordered = g.buildOrdered
	})
	return g
}

// reorder brings picks in step with the toggles, which a toggle's commit
// in a build without SetOrdered leaves behind: the picks still on keep
// their order, the other options on follow in option order. Under mu.
func (g *TagSelectWidget) reorder() {
	for i := range g.opts {
		g.repick(i)
	}
}

// repick keeps option i's place in picks in step with its toggle: turned
// on, it goes last; turned off, it goes. Under mu.
func (g *TagSelectWidget) repick(i int) {
	at := slices.Index(g.picks, i)
	switch on := g.on[i].value; {
	case on && at < 0:
		g.picks = append(g.picks, i)
	case !on && at >= 0:
		g.picks = slices.Delete(g.picks, at, at+1)
	}
}

// picked is ui's OnChange of toggle i while ordered: mirror.commit, with
// the pick under the same lock, so that a getter never sees one without
// the other. The user wins over a setter since the last build.
func (g *TagSelectWidget) picked(i int) func() {
	return func() {
		mu.Lock()
		m := &g.on[i]
		changed := m.value != m.shown
		m.value, m.dirty = m.shown, false
		g.repick(i)
		h := g.onChange
		mu.Unlock()
		if changed && h != nil {
			Post(h)
		}
	}
}

// buildOrdered is build while ordered: the chosen options as chips, in
// pick order, each with a remove button as ui's TokenField's, above the
// toggles; no row of chips while none is chosen. Under mu.
func (g *TagSelectWidget) buildOrdered(c *ui.Context) ui.Element {
	t := c.Theme()
	g.reorder()
	return ui.Column(c).Gap(t.Space(1.5)).Children(func() {
		removed := -1
		if len(g.picks) > 0 {
			ui.Row(c.Key("chips")).Wrap().Gap(t.Space(1)).Children(func() {
				for _, i := range g.picks {
					text := g.opts[i].Text
					ui.Row(c.Key(i)).AlignItems(ui.Center).Gap(t.Space(1)).Padding(t.Space(0.25), 0).PaddingStart(t.Space(2)).PaddingEnd(t.Space(1)).
						Radius(t.Radius).Background(t.SurfacePressed).Children(func() {
						ui.Text(c, text).SingleLine()
						x := ui.ButtonBase(c).Unfocusable().Role(ui.RoleButton).Size(t.Space(3.5), t.Space(3.5)).Radius(t.Space(1)).Label(l10n.RemoveToken(text))
						if x.Hovered() {
							x.Background(t.Text.Alpha(0.12))
						}
						x.Children(func() { ui.Icon(c, closeIcon).FontSize(t.Space(2.5)) })
						if x.Clicked() {
							removed = i
						}
					})
				}
			})
		}
		if removed >= 0 { // a user's edit, as a toggle's: before the toggles bind
			g.on[removed].set(false)
			g.repick(removed)
			if g.onChange != nil {
				Post(g.onChange)
			}
		}
		ui.Row(c.Key("toggles")).Wrap().Gap(t.Space(1.5)).Children(func() {
			for i, o := range g.opts {
				p, changed := g.on[i].bind()
				skinChecked(c, ui.Toggle(c.Key(i), p, o.Text).OnChange(g.picked(i)), *p)
				if changed {
					g.repick(i)
					if g.onChange != nil {
						Post(g.onChange)
					}
				}
			}
		})
	})
}

func (g *TagSelectWidget) OnChange(fn func()) *TagSelectWidget {
	g.change(func() { g.onChange = fn })
	return g
}

func (g *TagSelectWidget) build(c *ui.Context) ui.Element {
	if g.ordered != nil {
		return g.ordered(c)
	}
	return ui.Row(c).Wrap().Gap(c.Theme().Space(1.5)).Children(func() {
		for i, o := range g.opts {
			p, changed := g.on[i].bind()
			skinChecked(c, ui.Toggle(c.Key(i), p, o.Text).OnChange(onChange(&g.on[i], g.onChange)), *p)
			if changed && g.onChange != nil {
				Post(g.onChange)
			}
		}
	})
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
	return ui.Column(c).Gap(c.Theme().Space(1)).Children(func() {
		ui.Progress(c, p.fraction)
		if p.text != "" {
			ui.Text(c, p.text).TextColor(c.Theme().TextMuted)
		}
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
	return s
}

func (s *SpinnerWidget) Start() *SpinnerWidget { s.change(func() { s.running = true }); return s }
func (s *SpinnerWidget) Stop() *SpinnerWidget  { s.change(func() { s.running = false }); return s }

func (s *SpinnerWidget) build(c *ui.Context) ui.Element {
	if s.running {
		return ui.Spinner(c)
	}
	return ui.Box(c)
}
