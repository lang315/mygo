package widget

import (
	"github.com/egoist/mygo/style"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// CalcEditWidget is a number field with a calculator in its drop-down
// (DevExpress's CalcEdit). The field takes typed numbers as NumericUpDown
// does: what parses is the value at once, and leaving the field shows it
// with the decimals of SetDecimals. The button at its end, Alt+Down or
// Ctrl+Enter opens the calculator, which starts from the field's value and
// takes the keyboard while it shows: digits, the point, + - * /, %, =,
// Enter, Escape, Backspace and Delete (CE).
//
// The calculator chains left to right, as a desk calculator does: 12+3*2=
// is 30. Enter or = puts its result in the field and closes it; Escape, a
// click outside it or on the button closes it and keeps the value. A
// division by zero shows E, and changes nothing until C.
type CalcEditWidget struct {
	common[CalcEditWidget]
	value    float64
	decimals int
	onChange func()
	text     mirror[string] // the field's: made from value, or what the user typed
	open     mirror[bool]
	wasOpen  bool // open as the windows last saw it: the calculator starts as it opens
	calc     calcState
}

// CalcEdit makes a field of 0, with 2 decimals and the calculator closed.
func CalcEdit() *CalcEditWidget {
	e := &CalcEditWidget{decimals: 2}
	e.text.set(e.format(0))
	e.init(e)
	e.control = true
	e.lookAs(skinhook.KindField) // typed into, as a TextBox
	return e
}

// Value returns the number.
func (e *CalcEditWidget) Value() float64 { mu.Lock(); defer mu.Unlock(); return e.value }

// SetValue sets the number, without running OnChange.
func (e *CalcEditWidget) SetValue(v float64) *CalcEditWidget {
	e.change(func() { e.value = v; e.setText() })
	return e
}

// SetDecimals sets the decimals the field and the calculator show the
// number with, 2 by default; below 0 is 0. The value keeps all of its own.
func (e *CalcEditWidget) SetDecimals(n int) *CalcEditWidget {
	e.change(func() {
		e.decimals = max(n, 0)
		e.setText()
		e.calc.show(e.decimals)
	})
	return e
}

// OnChange runs fn, on the event goroutine, after each change of the user:
// a typed number, or the calculator's result. A setter does not run it.
func (e *CalcEditWidget) OnChange(fn func()) *CalcEditWidget {
	e.change(func() { e.onChange = fn })
	return e
}

// ShowPopup opens the calculator, ClosePopup closes it, keeping the value.
// Neither runs OnChange.
func (e *CalcEditWidget) ShowPopup() *CalcEditWidget {
	e.change(func() { e.open.set(true) })
	return e
}

func (e *CalcEditWidget) ClosePopup() *CalcEditWidget {
	e.change(func() { e.open.set(false) })
	return e
}

// format is v as the field shows it. Under mu.
func (e *CalcEditWidget) format(v float64) string {
	s := strconv.FormatFloat(v, 'f', e.decimals, 64)
	if s[0] == '-' && strings.Trim(s, "-0.") == "" {
		s = s[1:] // -0.001 rounds to 0.00, not -0.00
	}
	return s
}

// setText makes the field's text from the value. Under mu.
func (e *CalcEditWidget) setText() { e.text.set(e.format(e.value)) }

// commit takes v, the user's, as the value: OnChange runs, then the
// binding's write, on the event goroutine. Under mu.
func (e *CalcEditWidget) commit(v float64) {
	if v == e.value {
		return
	}
	e.value = v
	h, write := e.onChange, e.bound.write
	Post(func() {
		if h != nil {
			h()
		}
		if write != nil {
			write(v)
		}
	})
}

// typedIn is ui's OnChange of the field, edited in s: a text that parses as
// a number is the value at once, as in a NumericUpDown.
func (e *CalcEditWidget) typedIn(s *ui.Signal[string]) func() {
	return func() {
		locked(func() {
			e.text.commit(&e.core, s)
			if v, err := strconv.ParseFloat(strings.TrimSpace(e.text.value), 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
				e.commit(v)
			}
		})
	}
}

func (e *CalcEditWidget) build(c *ui.Context) ui.Element {
	text := e.text.signal(&e.core, "text")
	open, user := e.open.signalUser(&e.core, "open")
	win := windowOf(c)
	var in *ui.TextInputElement
	// press presses key k of the calculator; = closes it, and the field
	// takes the keyboard back.
	press := func(k byte) {
		win.catchUp()
		var closed bool
		locked(func() {
			if e.open.value {
				closed = e.press(k)
			}
		})
		if closed {
			// After the event: the focus goes back to the field as it closes,
			// and what was typed with = goes nowhere.
			c.Post(func() { open.Set(false); in.Focus() })
		}
	}
	frame := e.editFrame(c, func() {
		in = e.editText(c, e, text)
		in.OnChange(e.typedIn(text))
		in.OnSubmit(func() { acceptForm(win) }) // Enter in the line clicks the form's accept button
		in.OnTextKey(func(k ui.TextKey) bool {
			if k.Mods == ui.Alt && k.Key == ui.KeyDown || k.Mods == ui.Ctrl && k.Key == ui.KeyEnter {
				open.Set(true)
				return true
			}
			return false
		})
		// Left: the value, with its decimals, or the last one where the text
		// did not parse.
		in.OnFocus(func(on bool) {
			if !on {
				e.change(e.setText)
			}
		})
		b := editButtonBase(c).Label(l10n.Open()).Expanded(open.Get)
		b.OnPress(pressed(c)).OnClick(func() { open.Set(!open.Peek()) })
		b.Children(func() { editFace(c, EditButton{Kind: EditDropDown}) })
	})
	if win.measuring { // a fitted form's measure: the field alone
		return frame
	}
	// The user's open and close are the widget's, a setter's come back equal;
	// the calculator starts from the value as it opens.
	ui.Watch(open.Get, func(on, _ bool) {
		locked(func() {
			if user() {
				e.open.commit(&e.core, open)
			}
			was := e.wasOpen
			e.wasOpen = on
			if on && !was {
				e.calc.start(e.value, e.decimals)
				e.changed()
			}
		})
	})
	// A hide closes it as ClosePopup does, and so does disabling: the
	// drop-down is an overlay, out of the disabled frame.
	// A hide with the focus in the calculator has the field take it back as
	// it shows again, as the fork's: the window keeps it for what hides with
	// the focus, which the overlay is out of.
	var calc ui.Element
	off := read(&e.core, func() bool { return e.isHidden() || e.disabled })
	hidden := read(&e.core, e.isHidden)
	ui.Watch(func() bool { return off() && open.Get() }, func(close, _ bool) {
		if close {
			if hidden() && calc.FocusWithin() {
				f := &win.focus
				f.back, f.backTurn, f.backIn = in.Element, f.turn, nil
			}
			open.Set(false) // as the user's close: the watch above commits it
		}
	})
	ui.PopoverBase(frame, open, func(panel ui.Element) {
		calc = panel
		e.panel(c, panel, press)
	})
	return frame
}

// panel builds the calculator in the drop-down: it takes the keyboard while
// it shows.
func (e *CalcEditWidget) panel(c *ui.Context, panel ui.Element, press func(k byte)) {
	comboPanel(c, panel)
	panel.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Padding(t.Space(2)), style.Gap(t.Space(1)), style.Width(t.Space(56)))
	}))
	panel.Focusable().FocusRing(false).AutoFocus()
	panel.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case ui.KeyEnter:
			press('=')
		case ui.KeyBackspace:
			press('b')
		case ui.KeyDelete:
			press('E')
		default:
			return false
		}
		return true
	})
	// The text typed while it has the keyboard: its digits, point and
	// operators.
	panel.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind != ui.InputText {
			return
		}
		for _, r := range ev.Text {
			if k := calcRune(r); k != 0 {
				press(k)
			}
		}
	})
	shown := read(&e.core, func() calcState { return e.calc })
	ui.Text(func() string { return shown().display }).Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		a := style.Of(style.FontSize(t.Space(5)), style.TextAlign(style.End), style.AlignSelf(style.Stretch), style.Padding(t.Space(1), t.Space(1.5)))
		if shown().err {
			a = style.Of(a, style.TextColor(t.Danger))
		}
		return a
	}))
	for r := range calcRows {
		ui.Row().Style(style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(1)) })).Children(func() {
			for i := r * calcCols; i < min(r*calcCols+calcCols, len(calcPad)); i++ {
				k := ui.Box().Role(ui.RoleButton).KeepFocus().Label(calcPad[i].label)
				k.Style(style.Dynamic(func() style.Attr {
					t := c.Theme()
					return style.Of(style.Grow(1), style.Basis(0), style.Height(t.Space(8)), style.Radius(t.Radius),
						style.BorderWidth(1), style.BorderColor(t.Border), style.Align(style.Center), style.Justify(style.Center),
						style.Hover(style.Background(t.SurfaceHover)), style.Pressed(style.Background(t.SurfacePressed)))
				}))
				k.OnClick(func() { press(calcPad[i].key) }).Children(func() { ui.Text(calcPad[i].label) })
			}
		})
	}
}

// press presses key k of the calculator: = puts the result in the field, as
// the user's change, and closes it, which it reports. Under mu.
func (e *CalcEditWidget) press(k byte) (closed bool) {
	e.calc.key(k)
	if k == '=' && !e.calc.err {
		e.commit(e.calc.acc)
		e.setText()
		e.open.set(false)
		closed = true
	}
	e.calc.show(e.decimals)
	e.changed()
	return closed
}

// The calculator's keys, in rows of calcCols, = alone in the last.
const (
	calcCols = 4
	calcRows = (len(calcPad) + calcCols - 1) / calcCols
)

var calcPad = [...]struct {
	key   byte
	label string
}{
	{'%', "%"}, {'E', "CE"}, {'C', "C"}, {'b', "⌫"},
	{'7', "7"}, {'8', "8"}, {'9', "9"}, {'/', "÷"},
	{'4', "4"}, {'5', "5"}, {'6', "6"}, {'*', "×"},
	{'1', "1"}, {'2', "2"}, {'3', "3"}, {'-', "−"},
	{'n', "±"}, {'0', "0"}, {'.', "."}, {'+', "+"},
	{'=', "="},
}

// calcRune is the key a typed rune presses, 0 for none.
func calcRune(r rune) byte {
	switch r {
	case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '+', '%', '=', '.':
		return byte(r)
	case ',':
		return '.'
	case '-', '−':
		return '-'
	case '*', 'x', 'X', '×':
		return '*'
	case '/', '÷':
		return '/'
	}
	return 0
}

// calcState is a desk calculator: acc and op, the pending operation, and
// entry, the number being typed ("" for none, when acc shows).
type calcState struct {
	acc     float64
	op      byte
	entry   string
	err     bool
	display string
}

// start clears the calculator to v. dec is the decimals shown.
func (s *calcState) start(v float64, dec int) {
	*s = calcState{acc: v}
	s.show(dec)
}

// operand is the number typed, or acc where none is.
func (s *calcState) operand() float64 {
	if s.entry == "" {
		return s.acc
	}
	v, _ := strconv.ParseFloat(s.entry, 64)
	return v
}

// result sets acc to r, or the error where r is no number: a division by
// zero (±Inf, or NaN for 0/0), or an overflow.
func (s *calcState) result(r float64) {
	if math.IsInf(r, 0) || math.IsNaN(r) {
		s.err = true
		return
	}
	s.acc = r
}

// apply is acc op b.
func (s *calcState) apply(b float64) {
	switch s.op {
	case '+':
		s.result(s.acc + b)
	case '-':
		s.result(s.acc - b)
	case '*':
		s.result(s.acc * b)
	case '/':
		s.result(s.acc / b)
	}
}

// key presses key k: a digit, '.', an operator, '%', '=', 'n' (±), 'b'
// (Backspace), 'C' or 'E' (CE). Only C leaves the error: until then the
// display shows E and = puts nothing in the field.
func (s *calcState) key(k byte) {
	switch {
	case k >= '0' && k <= '9':
		switch {
		case len(s.entry) >= 16:
		case s.entry == "0":
			s.entry = string(k)
		case s.entry == "-0":
			s.entry = "-" + string(k)
		default:
			s.entry += string(k)
		}
	case k == '.':
		if s.entry == "" {
			s.entry = "0."
		} else if !strings.Contains(s.entry, ".") {
			s.entry += "."
		}
	case k == '+' || k == '-' || k == '*' || k == '/':
		if s.entry != "" {
			if s.op != 0 {
				s.apply(s.operand())
			} else {
				s.acc = s.operand()
			}
			s.entry = ""
		}
		s.op = k
	case k == '%':
		b := s.operand()
		switch s.op {
		case 0:
			s.result(b / 100)
		case '+':
			s.result(s.acc + s.acc*b/100)
		case '-':
			s.result(s.acc - s.acc*b/100)
		case '*':
			s.result(s.acc * b / 100)
		case '/':
			s.result(s.acc / b * 100)
		}
		s.op, s.entry = 0, ""
	case k == '=':
		if s.op != 0 {
			s.apply(s.operand())
		} else if s.entry != "" {
			s.acc = s.operand()
		}
		s.op, s.entry = 0, ""
	case k == 'n':
		switch {
		case s.entry != "" && s.entry[0] == '-':
			s.entry = s.entry[1:]
		case s.entry != "":
			s.entry = "-" + s.entry
		case s.op == 0:
			s.acc = -s.acc
		default:
			s.entry = strconv.FormatFloat(-s.acc, 'f', -1, 64)
		}
	case k == 'b':
		if s.entry != "" {
			s.entry = s.entry[:len(s.entry)-1]
			if s.entry == "" || s.entry == "-" {
				s.entry = "0"
			}
		}
	case k == 'C':
		*s = calcState{}
	case k == 'E':
		s.entry = "0"
	}
}

// show makes the display: E for the error, the number typed, or acc with
// dec decimals at most.
func (s *calcState) show(dec int) {
	switch {
	case s.err:
		s.display = "E"
	case s.entry != "":
		s.display = s.entry
	default:
		d := strconv.FormatFloat(s.acc, 'f', dec, 64)
		if strings.IndexByte(d, '.') >= 0 {
			d = strings.TrimSuffix(strings.TrimRight(d, "0"), ".")
		}
		if d == "-0" {
			d = "0"
		}
		s.display = d
	}
}

func (e *CalcEditWidget) shows() string { return e.calc.display }

func (e *CalcEditWidget) bindValue() float64  { return e.Value() }
func (e *CalcEditWidget) bindApply(v float64) { e.SetValue(v) }
