package widget

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// LinkLabelWidget opens a web address when clicked, or runs its OnClick.
type LinkLabelWidget struct {
	common[LinkLabelWidget]
	text, url string
	onClick   func()
}

// LinkLabel makes a link showing text that opens url.
func LinkLabel(text, url string) *LinkLabelWidget {
	l := &LinkLabelWidget{text: text, url: url}
	l.init(l)
	return l
}

// OnClick runs fn on the event goroutine when the link is clicked, or
// activated with Enter or Space while it has the focus or by assistive
// technology, in place of opening its address (as WinForms' LinkClicked: fn
// decides what the link does). A nil fn gives back the opening. A disabled
// link does neither.
func (l *LinkLabelWidget) OnClick(fn func()) *LinkLabelWidget {
	l.change(func() { l.onClick = fn })
	return l
}

func (l *LinkLabelWidget) onClicked() {
	mu.Lock()
	h := l.onClick
	mu.Unlock()
	if h != nil {
		Post(h)
	}
}

func (l *LinkLabelWidget) build(c *ui.Context) ui.Element {
	e := ui.Link(l.text, l.url).Label(l.text) // its own name, in a row of Fields too
	// ui's Link opens its address; the widget's click decides, as the
	// OnClick of the moment does.
	e.OnClick(func() {
		mu.Lock()
		h := l.onClick
		mu.Unlock()
		if h != nil {
			Post(h)
		} else {
			c.OpenURL(l.url)
		}
	})
	// ui's Link takes Enter alone (a web page's link); WinForms' LinkLabel
	// takes Space too.
	return e.OnShortcut(0, ui.KeySpace, l.onClicked)
}

// ToggleWidget is a button that stays pressed.
type ToggleWidget struct {
	common[ToggleWidget]
	text     string
	on       mirror[bool]
	onChange func()
}

func Toggle(text string) *ToggleWidget {
	t := &ToggleWidget{text: text}
	t.init(t)
	t.control = true
	t.selected = func() bool { return t.on.value }
	return t
}

func (t *ToggleWidget) Active() bool                   { mu.Lock(); defer mu.Unlock(); return t.on.value }
func (t *ToggleWidget) SetActive(v bool) *ToggleWidget { t.change(func() { t.on.set(v) }); return t }
func (t *ToggleWidget) OnChange(fn func()) *ToggleWidget {
	t.change(func() { t.onChange = fn })
	return t
}

func (t *ToggleWidget) build(c *ui.Context) ui.Element {
	s := t.on.signal(&t.core, "on")
	e := ui.ToggleFace(s, t.text).OnChange(toggled(&t.core, &t.on, s, &t.onChange))
	return e.Style(style.Dynamic(func() style.Attr { return checkedLook(c, s.Get()) }))
}

// CheckBoxWidget is a check box with a label.
type CheckBoxWidget struct {
	common[CheckBoxWidget]
	text     string
	on       mirror[bool]
	onChange func()
}

func CheckBox(text string) *CheckBoxWidget {
	b := &CheckBoxWidget{text: text}
	b.init(b)
	b.lookAs(skinhook.KindCheckBox)
	b.selected = func() bool { return b.on.value }
	return b
}

func (b *CheckBoxWidget) Checked() bool { mu.Lock(); defer mu.Unlock(); return b.on.value }
func (b *CheckBoxWidget) SetChecked(v bool) *CheckBoxWidget {
	b.change(func() { b.on.set(v) })
	return b
}
func (b *CheckBoxWidget) OnChange(fn func()) *CheckBoxWidget {
	b.change(func() { b.onChange = fn })
	return b
}

func (b *CheckBoxWidget) build(c *ui.Context) ui.Element {
	s := b.on.signal(&b.core, "on")
	label, key, _ := parseMnemonic(b.text)
	e := checkSized(c, ui.Checkbox(s, label), s.Get).OnChange(toggled(&b.core, &b.on, s, &b.onChange))
	if key != 0 {
		registerMnemonic(func() rune { return key }, e, false, func() {
			e.Focus()
			s.Set(!s.Peek())
			e.SetChanged()
		})
	}
	return e
}

// SwitchWidget is an on/off switch.
type SwitchWidget struct {
	common[SwitchWidget]
	on       mirror[bool]
	onChange func()
}

func Switch() *SwitchWidget {
	s := &SwitchWidget{}
	s.init(s)
	return s
}

func (s *SwitchWidget) On() bool                   { mu.Lock(); defer mu.Unlock(); return s.on.value }
func (s *SwitchWidget) SetOn(v bool) *SwitchWidget { s.change(func() { s.on.set(v) }); return s }
func (s *SwitchWidget) OnChange(fn func()) *SwitchWidget {
	s.change(func() { s.onChange = fn })
	return s
}

func (s *SwitchWidget) build(c *ui.Context) ui.Element {
	on := s.on.signal(&s.core, "on")
	e := ui.Switch(on, "").OnChange(toggled(&s.core, &s.on, on, &s.onChange))
	e.FaceStyle(style.Width(style.Percent(100)), style.Height(style.Percent(100)), style.Dynamic(func() style.Attr {
		if tk, _ := skinOf(c); tk != nil {
			return style.Attr{}
		}
		// Off, the track is in the controls' outline, as the fork's.
		return style.BorderColor(skinRole(roleControlBorder, c.Theme()))
	}))
	return e.Style(style.Dynamic(func() style.Attr {
		tk, scale := skinOf(c)
		if tk == nil || tk.SwitchWidth <= 0 || tk.SwitchHeight <= 0 {
			return style.Attr{}
		}
		return style.Of(style.Width(tk.SwitchWidth*scale), style.Height(tk.SwitchHeight*scale))
	}))
}

// CheckBoxGroupWidget is a check box per option.
type CheckBoxGroupWidget struct {
	common[CheckBoxGroupWidget]
	dir      direction
	opts     []Option
	on       []mirror[bool]
	onChange func()
}

// CheckBoxGroup makes a check box per option, in a row or a column.
func CheckBoxGroup(row bool, opts ...Option) *CheckBoxGroupWidget {
	g := &CheckBoxGroupWidget{opts: opts, on: make([]mirror[bool], len(opts))}
	if row {
		g.dir = horizontal
	}
	g.init(g)
	return g
}

// Values returns the values of the checked options, in option order.
func (g *CheckBoxGroupWidget) Values() []string {
	mu.Lock()
	defer mu.Unlock()
	return g.values()
}

// values is Values, under mu.
func (g *CheckBoxGroupWidget) values() []string {
	var vs []string
	for i, o := range g.opts {
		if g.on[i].value {
			vs = append(vs, o.Value)
		}
	}
	return vs
}

// SetValues checks the options of vs and unchecks the others.
func (g *CheckBoxGroupWidget) SetValues(vs ...string) *CheckBoxGroupWidget {
	g.change(func() {
		for i, o := range g.opts {
			g.on[i].set(slices.Contains(vs, o.Value))
		}
	})
	return g
}

func (g *CheckBoxGroupWidget) OnChange(fn func()) *CheckBoxGroupWidget {
	g.change(func() { g.onChange = fn })
	return g
}

func (g *CheckBoxGroupWidget) build(c *ui.Context) ui.Element {
	line := ui.Column
	if g.dir == horizontal {
		line = ui.Row
	}
	return line().Style(style.Gap(func() float32 { return c.Theme().Space(3) })).Children(func() {
		for i, o := range g.opts {
			s := g.on[i].signal(&g.core, "on"+strconv.Itoa(i))
			checkSized(c, ui.Checkbox(s, o.Text), s.Get).OnChange(toggled(&g.core, &g.on[i], s, &g.onChange))
		}
	})
}

// RadioGroupWidget is a choice of one option.
type RadioGroupWidget struct {
	common[RadioGroupWidget]
	dir      direction
	opts     []Option
	value    mirror[string]
	onChange func()
}

// RadioGroup makes a radio button per option, in a row or a column, the
// first chosen.
func RadioGroup(row bool, opts ...Option) *RadioGroupWidget {
	g := &RadioGroupWidget{opts: opts}
	if row {
		g.dir = horizontal
	}
	if len(opts) > 0 {
		g.value.set(opts[0].Value)
	}
	g.init(g)
	return g
}

func (g *RadioGroupWidget) Value() string { mu.Lock(); defer mu.Unlock(); return g.value.value }
func (g *RadioGroupWidget) SetValue(v string) *RadioGroupWidget {
	g.change(func() { g.value.set(v) })
	return g
}
func (g *RadioGroupWidget) OnChange(fn func()) *RadioGroupWidget {
	g.change(func() { g.onChange = fn })
	return g
}

func (g *RadioGroupWidget) build(c *ui.Context) ui.Element {
	s := g.value.signal(&g.core, "value")
	cb, press := edited(&g.core, &g.value, s, &g.onChange), pressed(c)
	e := ui.RadioGroup(func() {
		for _, o := range g.opts {
			checkSized(c, ui.Radio(s, o.Value, o.Text), func() bool { return s.Get() == o.Value }).OnChange(cb).OnPress(press)
		}
	})
	if g.dir == horizontal {
		e.Style(style.Direction(style.Horizontal), style.Gap(func() float32 { return c.Theme().Space(3) }))
	}
	return e
}

// RadioButtonWidget is a radio button of its own. As in WinForms, the radio
// buttons added to the same container (a box, a group box, fields, a flow
// panel) are one group: checking one, by the user or by SetChecked,
// unchecks the others. One outside a container stands alone.
type RadioButtonWidget struct {
	common[RadioButtonWidget]
	text     string
	on       mirror[string] // radioOn when checked
	onChange func()
	group    *radioGroup // of the container it is in
}

// radioOn is the value of a checked radio button's ui state.
const radioOn = "on"

// radioGroup is the radio buttons of a container. Under mu.
type radioGroup struct{ members []*RadioButtonWidget }

// RadioButton makes an unchecked radio button showing text.
func RadioButton(text string) *RadioButtonWidget {
	r := &RadioButtonWidget{text: text}
	r.init(r)
	r.lookAs(skinhook.KindRadioButton)
	r.selected = func() bool { return r.on.value == radioOn }
	return r
}

// joined makes the radio button one of parent's group; left takes it out.
// Under mu.
func (r *RadioButtonWidget) joined(parent *core) {
	r.left()
	if parent.group == nil {
		parent.group = &radioGroup{}
	}
	r.group = parent.group
	r.group.members = append(r.group.members, r)
	if r.on.value == radioOn {
		r.uncheckOthers() // the last one added checked wins
	}
}

func (r *RadioButtonWidget) left() {
	if r.group != nil {
		r.group.members = slices.DeleteFunc(r.group.members, func(m *RadioButtonWidget) bool { return m == r })
		r.group = nil
	}
}

// Checked reports whether the radio button is checked.
func (r *RadioButtonWidget) Checked() bool {
	mu.Lock()
	defer mu.Unlock()
	return r.on.value == radioOn
}

// SetChecked checks the radio button, which unchecks the others of its
// group, or unchecks it. It does not run OnChange.
func (r *RadioButtonWidget) SetChecked(v bool) *RadioButtonWidget {
	r.change(func() {
		if v {
			r.uncheckOthers()
			r.on.set(radioOn)
		} else {
			r.on.set("")
		}
	})
	return r
}

// uncheckOthers unchecks the other radio buttons of the group, and returns
// those that were checked. Under mu.
func (r *RadioButtonWidget) uncheckOthers() (was []*RadioButtonWidget) {
	if r.group == nil {
		return nil
	}
	for _, m := range r.group.members {
		if m != r && m.on.value == radioOn {
			m.on.set("")
			m.changed()
			was = append(was, m)
		}
	}
	return was
}

// OnChange runs fn after the user checks the radio button, or another of
// its group unchecks it.
func (r *RadioButtonWidget) OnChange(fn func()) *RadioButtonWidget {
	r.change(func() { r.onChange = fn })
	return r
}

func (r *RadioButtonWidget) build(c *ui.Context) ui.Element {
	s := r.on.signal(&r.core, "on")
	label, key, _ := parseMnemonic(r.text)
	e := checkSized(c, ui.Radio(s, radioOn, label), func() bool { return s.Get() == radioOn }).OnChange(r.edited(s)).OnPress(pressed(c))
	if key != 0 {
		registerMnemonic(func() rune { return key }, e, false, func() {
			e.Focus()
			s.Set(radioOn)
			e.SetChanged()
		})
	}
	return e
}

// edited returns ui's OnChange for s: the user checked the radio button, which
// unchecks the others, and both sides hear of it.
func (r *RadioButtonWidget) edited(s *ui.Signal[string]) func() {
	return func() {
		var hear []func()
		locked(func() {
			if !r.on.commit(&r.core, s) {
				return
			}
			if r.onChange != nil {
				hear = append(hear, r.onChange)
			}
			if r.on.value == radioOn {
				for _, m := range r.uncheckOthers() {
					if m.onChange != nil {
						hear = append(hear, m.onChange)
					}
				}
			}
		})
		for _, h := range hear {
			Post(h)
		}
	}
}
