package widget

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// NumericUpDownWidget edits a number between min and max.
type NumericUpDownWidget struct {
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
	s.control = true // as high as a TextBox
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

// remake makes the number anew as SideButtons changes its look.
func (s *NumericUpDownWidget) remake(c *ui.Context, place func()) {
	ui.DynamicOn(read(&s.core, func() bool { return s.side }), func(bool) { place() })
}

func (s *NumericUpDownWidget) build(c *ui.Context) ui.Element {
	v := s.value.signal(&s.core, "value")
	mu.Lock()
	lo, hi, step, side := s.min, s.max, s.step, s.side
	mu.Unlock()
	win := windowOf(c)
	return s.spinBox(c, v, lo, hi, step, !side, read(&s.core, func() string {
		if s.name == "" {
			return s.rowName()
		}
		return s.name
	}),
		edited(&s.core, &s.value, v, &s.onChange), func() { s.submitted(win) })
}

// submitted runs OnEnter, or clicks the form's accept button, as Enter does
// in a TextBox.
func (s *NumericUpDownWidget) submitted(win *window) {
	var h func()
	var accept *ButtonWidget
	locked(func() {
		h = s.onEnter
		if f := win.form; f != nil {
			accept = f.accept
		}
	})
	if h != nil {
		Post(h)
	} else if accept.canClick(win) {
		accept.onClicked()
	}
}

// spinFit is how a number of a spin box is held: between lo and hi, rounded
// to the decimals of the step, as ui's NumberInput holds one.
type spinFit struct {
	lo, hi, p, bottom, top float64
	decimals               int
}

func newSpinFit(lo, hi, step float64) spinFit {
	decimals := 0
	if s := strconv.FormatFloat(step, 'f', -1, 64); strings.Contains(s, ".") {
		decimals = len(s) - strings.IndexByte(s, '.') - 1
	}
	p := math.Pow(10, float64(decimals))
	bottom, top := math.Round(lo*p)/p, math.Round(hi*p)/p
	if bottom < lo {
		bottom = math.Ceil(lo*p) / p
	}
	if top > hi {
		top = math.Floor(hi*p) / p
	}
	return spinFit{lo, hi, p, bottom, top, decimals}
}

func (f spinFit) fit(v float64) float64 {
	v = math.Round(math.Max(f.lo, math.Min(f.hi, v))*f.p) / f.p
	return math.Max(f.bottom, math.Min(f.top, v))
}

func (f spinFit) format(v float64) string { return strconv.FormatFloat(v, 'f', f.decimals, 64) }

// spinBox makes a text input editing v as a number between lo and hi, which
// Up and Down and two buttons step by step: joined, a classic spin box, an
// up arrow over a down one at the end of its box, which take no Tab stop and
// leave the keyboard in the text, and step again as they are held; else −
// and + beside it. What is typed applies as soon as it is a number in range;
// beyond it, it is the nearest end once Enter confirms it or the field is
// left. commit takes each change the user makes; submit runs on Enter.
func (b *core) spinBox(c *ui.Context, v *ui.Signal[float64], lo, hi, step float64, joined bool, name func() string, commit, submit func()) ui.Element {
	f := newSpinFit(lo, hi, step)
	text := ui.NewSignal(f.format(v.Peek()))
	shown := v.Peek() // the value the text was last made from, or that typing set
	set := func(x float64) {
		if x = f.fit(x); x != v.Peek() {
			shown = x
			v.Set(x)
			commit()
		}
	}
	win := windowOf(c)
	stepBy := func(d float64) {
		win.catchUp() // a press, or an arrow held: from the value of now
		set(v.Peek() + d)
		shown = v.Peek()
		text.Set(f.format(shown))
	}
	// confirm makes what was typed beyond the range its nearest end.
	confirm := func() {
		win.catchUp()
		if x, err := strconv.ParseFloat(strings.TrimSpace(text.Peek()), 64); err == nil && !math.IsNaN(x) {
			set(x)
		}
		shown = v.Peek()
		text.Set(f.format(shown))
	}
	named := func(s string) func() string {
		return func() string {
			if n := name(); n != "" {
				return n + " " + s
			}
			return s
		}
	}
	var in *ui.TextInputElement
	input := func() {
		if joined {
			in = ui.TextInputBase(text)
		} else {
			in = ui.TextInput(text)
			fieldLook(c, in.Element, true)
		}
		b.takesFocus(in.Element)
		in.Label(name)
		in.Range(lo, hi, v).Step(step)
		in.Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			a := style.Of(style.Width(t.Space(20)), style.MinWidth(0), style.Shrink(1))
			if joined {
				a = style.Of(a, style.Grow(1), style.MarginEnd(t.Space(5)), style.Cursor(style.CursorText))
			}
			return a
		}))
		in.OnKey(func(k ui.KeyEvent) bool {
			switch {
			case k.Key == ui.KeyUp && k.Mods == 0:
				stepBy(step)
			case k.Key == ui.KeyDown && k.Mods == 0:
				stepBy(-step)
			default:
				return false
			}
			return true
		})
		in.OnSubmit(func() { confirm(); submit() })
		in.OnFocus(func(on bool) {
			if !on {
				confirm()
			}
		})
		in.OnChange(func() {
			if x, err := strconv.ParseFloat(strings.TrimSpace(text.Peek()), 64); err == nil && x >= lo && x <= hi {
				shown = f.fit(x)
				set(x)
			}
		})
		ui.Watch(v.Get, func(x, _ float64) {
			if x != shown {
				shown = x
				text.Set(f.format(x))
			}
		})
	}
	disabled := func(d float64) func() bool {
		return func() bool { x := v.Get(); return d < 0 && x <= f.bottom || d > 0 && x >= f.top }
	}
	label := map[bool]string{true: "Increase", false: "Decrease"}
	if !joined {
		row := ui.Row().Style(style.Dynamic(func() style.Attr {
			return style.Of(style.Gap(c.Theme().Space(1)), style.NoShrink(true), style.Align(style.Center))
		}))
		return row.Role(ui.RoleGroup).Label(name).Children(func() {
			input()
			high := style.Dynamic(func() style.Attr { return partHeight(c) })
			in.Style(high)
			for _, d := range []float64{-step, step} { // − then +, whatever the sign of step
				ui.Button([2]string{"−", "+"}[btoi(d > 0)]).Label(named(label[d > 0])).Disabled(disabled(d)).
					OnClick(func() { stepBy(d) }).
					Style(style.Dynamic(func() style.Attr { return style.Padding(c.Theme().Space(1), c.Theme().Space(2)) }), high)
			}
		})
	}
	row := ui.Row().Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Padding(t.Space(1.5), t.Space(1)), style.PaddingStart(t.Space(2.5)), style.NoShrink(true),
			style.Align(style.Center), style.Overflow(style.Clip), style.Radius(t.Radius), style.MinHeight(28),
			style.Background(t.Surface), style.BorderWidth(1), style.BorderColor(t.Border),
			style.FocusWithin(style.BorderColor(t.Accent)))
	}))
	fieldLook(c, row, true)
	return row.Children(func() {
		input()
		arrows := ui.Column().Style(style.Dynamic(func() style.Attr {
			line := style.BorderWidth(0, 0, 0, 1) // between the text and the arrows
			if c.Direction() == ui.RightToLeft {
				line = style.BorderWidth(0, 1, 0, 0)
			}
			t := c.Theme()
			return style.Of(style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.InsetEnd(0), style.Width(t.Space(5)),
				line, style.BorderColor(t.Border))
		}))
		fieldLook(c, arrows, false)
		arrows.Children(func() {
			for _, d := range []float64{step, -step} { // the up arrow over the down one
				spinArrow(c, d > 0, disabled(d), named(label[d > 0]), func() { stepBy(d) }, func() { in.Focus() })
			}
		})
	})
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// spinArrow makes an arrow of a spin box, up or down: a button to assistive
// technology but no stop of Tab. A press steps at once, and again and again
// as it is held with the pointer on it, starting anew when the pointer comes
// back, and gives the keyboard to the text; a click of assistive technology
// steps once.
func spinArrow(c *ui.Context, up bool, disabled func() bool, label func() string, step, focus func()) ui.Element {
	var (
		cancel  func()
		pressed bool // the press stepped: the click that ends it does not
		held    bool // the press has not ended
		over    bool // the pointer is on the arrow it holds
	)
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ui.OnCleanup(stop)
	var repeat func(time.Duration)
	repeat = func(d time.Duration) {
		cancel = c.After(d, func() {
			if disabled() {
				cancel = nil
				return
			}
			step()
			repeat(80 * time.Millisecond)
		})
	}
	hold := func() {
		step()
		repeat(400 * time.Millisecond)
	}
	arrow := ui.Box()
	arrow.Role(ui.RoleButton).Label(label).Disabled(disabled).KeepFocus().
		Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			return style.Of(style.Grow(1), style.Align(style.Center), style.Justify(style.Center),
				style.Pressed(style.Background(t.SurfacePressed)), style.Disabled(style.Opacity(1)))
		})).
		OnPress(func(down bool) {
			stop()
			if held, over = down, down; down {
				pressed = true
				hold()
				focus()
			} else { // after the click, if one ends the press
				c.Post(func() { pressed = false })
			}
		}).
		OnPointer(func(ev ui.PointerEvent) {
			b := arrow.Bounds()
			in := ev.X >= 0 && ev.Y >= 0 && ev.X < b.W && ev.Y < b.H
			if !held || in == over {
				return
			}
			if over = in; in {
				hold()
			} else {
				stop()
			}
		}).
		OnClick(func() {
			if pressed {
				pressed = false
				return
			}
			step()
		}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			// The fork's arrow: a chevron stroked in the text's color, or
			// disabled in the muted text's at half (not dimmed by ui).
			cx, cy, d := r.X+r.W/2, r.Y+r.H/2, min(r.H, r.W)*0.22
			var path ui.Path
			if up {
				path.MoveTo(cx-d, cy+d/2).LineTo(cx, cy-d/2).LineTo(cx+d, cy+d/2)
			} else {
				path.MoveTo(cx-d, cy-d/2).LineTo(cx, cy+d/2).LineTo(cx+d, cy-d/2)
			}
			ink := style.Palette.Text
			if !arrow.Available() {
				ink = style.Palette.TextMuted.Alpha(0.5)
			}
			p.StrokePath(&path, 1.5, ink)
		})
	return arrow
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
	return ui.Row().Style(style.Dynamic(func() style.Attr {
		return style.Of(style.Gap(c.Theme().Space(2)), style.Align(style.Center))
	})).Children(func() {
		render(r.lo, horizontal, nil)
		if r.between != "" {
			ui.Text(r.between)
		}
		render(r.hi, horizontal, nil)
		if r.suffix != "" {
			ui.Text(r.suffix)
		}
	})
}
