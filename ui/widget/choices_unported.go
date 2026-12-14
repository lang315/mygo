//go:build widget_unported

package widget

// TEMPORARY: goes back into choices.go as each of these is ported.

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
