package widget

import (
	"slices"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// TextBoxWidget is a one-line text input.
type TextBoxWidget struct {
	common[TextBoxWidget]
	text        mirror[string]
	placeholder string
	password    bool
	readOnly    bool
	maxLen      int // runes, 0 for no limit
	icon        *ui.Bitmap
	onChange    func()
	onEnter     func()
	selectAll   bool // SelectAll asked, not yet carried out

	suggestions []string // SetSuggestions's, then what Enter remembered
	mru         int      // SetMRU's
}

// autocomplete is ui.Autocomplete, set by SetSuggestions and SetMRU: an app
// that calls neither does not link it. Under mu.
var autocomplete func(value *ui.Signal[string], suggestions func() []string) *ui.TextInputElement

// suggest makes a text input suggesting what suggestions returns below it.
func suggest(value *ui.Signal[string], suggestions func() []string) *ui.TextInputElement {
	return ui.Autocomplete(value, suggestions, ui.AutocompleteOptions{MatchWidth: true})
}

// SetSuggestions suggests items below the box, those containing what was
// typed, those starting with it first, as ui.Autocomplete does: Up and Down
// move among them and Enter takes one, as does a click. While there are
// none, the box is a plain one. A Password box ignores them.
func (e *TextBoxWidget) SetSuggestions(items ...string) *TextBoxWidget {
	items = slices.Clone(items) // ui reads the slice while it draws
	e.change(func() { e.suggestions, autocomplete = items, suggest })
	return e
}

// SetMRU makes the box remember what the user entered, as DevExpress's
// MRUEdit: after Enter, the text moves to the front of the suggestions,
// without duplicates, keeping at most max of them. 0 turns it off. A
// Password box ignores it.
func (e *TextBoxWidget) SetMRU(n int) *TextBoxWidget {
	e.change(func() {
		e.mru = max(n, 0)
		if e.mru > 0 {
			autocomplete = suggest
		}
	})
	return e
}

// submitted is ui's OnSubmit callback: an MRU box puts the text, s holds it,
// in front of the suggestions; then OnEnter runs, or the form's accept button
// is clicked, as Enter does in a box that takes no Enter.
func (e *TextBoxWidget) submitted(win *window, s *ui.Signal[string]) {
	text := s.Peek()
	var h func()
	var accept *ButtonWidget
	e.change(func() {
		if text != "" && e.mru > 0 && !e.password {
			next := make([]string, 0, min(len(e.suggestions)+1, e.mru))
			next = append(next, text)
			for _, x := range e.suggestions {
				if len(next) == e.mru {
					break
				}
				if x != text {
					next = append(next, x)
				}
			}
			e.suggestions = next // a new slice: ui may still read the old one
		}
		h = e.onEnter
		if f := win.form; f != nil {
			accept = f.accept
		}
	})
	if h != nil {
		Post(h)
	} else if !win.takenKey(ui.KeyEnter, true) && accept.canClick(win) {
		accept.onClicked()
	}
}

// TextBox makes an empty one-line text input.
func TextBox() *TextBoxWidget {
	e := &TextBoxWidget{}
	e.init(e)
	e.lookAs(skinhook.KindField)
	e.control = true
	e.after = e.iconRoom
	return e
}

func (e *TextBoxWidget) Text() string { mu.Lock(); defer mu.Unlock(); return e.text.value }
func (e *TextBoxWidget) SetText(s string) *TextBoxWidget {
	e.change(func() { e.text.set(e.cut(s)) })
	return e
}

// cut returns s cut to the runes MaxLength allows. Under mu.
func (e *TextBoxWidget) cut(s string) string {
	if e.maxLen > 0 && utf8.RuneCountInString(s) > e.maxLen {
		return string([]rune(s)[:e.maxLen])
	}
	return s
}

// Icon shows img, 16 DIPs square, before the text inside the box, as gota's
// entry icon does, at its left; nil removes it.
func (e *TextBoxWidget) Icon(img *ui.Bitmap) *TextBoxWidget {
	e.change(func() { e.icon = img })
	return e
}

// MaxLength limits the text to n runes, as WinForms' MaxLength does:
// what the user types or pastes past it is cut at it, and so is a text set
// by SetText, and the text the box holds when n is lowered. 0 means no
// limit.
func (e *TextBoxWidget) MaxLength(n int) *TextBoxWidget {
	e.change(func() {
		e.maxLen = max(n, 0)
		if s := e.cut(e.text.value); s != e.text.value {
			e.text.set(s)
		}
	})
	return e
}

// SetPlaceholder sets the text shown while the input is empty.
func (e *TextBoxWidget) SetPlaceholder(s string) *TextBoxWidget {
	e.change(func() { e.placeholder = s })
	return e
}

// Password hides what is typed.
func (e *TextBoxWidget) Password() *TextBoxWidget { e.change(func() { e.password = true }); return e }

// SetEditable lets the user edit the text, or not.
func (e *TextBoxWidget) SetEditable(on bool) *TextBoxWidget {
	e.change(func() { e.readOnly = !on })
	return e
}

// OnChange runs fn after each edit of the user.
func (e *TextBoxWidget) OnChange(fn func()) *TextBoxWidget {
	e.change(func() { e.onChange = fn })
	return e
}

// SelectAll selects all the text, as a rename dialog that opens with the
// name selected does: call it with Focus. It does not give the keyboard
// focus, and it selects once, in the next frame the box is shown in.
func (e *TextBoxWidget) SelectAll() *TextBoxWidget {
	e.change(func() { e.selectAll = true })
	return e
}

// OnEnter runs fn when the user presses Enter.
func (e *TextBoxWidget) OnEnter(fn func()) *TextBoxWidget {
	e.change(func() { e.onEnter = fn })
	return e
}

// suggests reports whether the box suggests items below it, a Password box
// never. Under mu.
func (e *TextBoxWidget) suggests() bool {
	return autocomplete != nil && !e.password && (len(e.suggestions) > 0 || e.mru > 0)
}

// remake makes the box anew as it starts or stops suggesting, which ui makes
// another element of.
func (e *TextBoxWidget) remake(c *ui.Context, place func()) {
	ui.DynamicOn(read(&e.core, e.suggests), func(bool) { place() })
}

func (e *TextBoxWidget) build(c *ui.Context) ui.Element {
	s := e.text.signal(&e.core, "text")
	mu.Lock()
	ac := autocomplete
	suggests := e.suggests()
	mu.Unlock()
	var el *ui.TextInputElement
	if suggests {
		el = ac(s, read(&e.core, func() []string {
			if e.password {
				return nil
			}
			return e.suggestions
		}))
	} else {
		el = ui.TextInput(s)
	}
	el.ContentWidth(inputWidth).Style(style.MinWidth(0))
	el.Placeholder(read(&e.core, func() string { return e.placeholder }))
	el.Password(read(&e.core, func() bool { return e.password }))
	el.ReadOnly(read(&e.core, func() bool { return e.readOnly }))
	ui.Watch(read(&e.core, func() int { return e.maxLen }), func(n, _ int) { el.MaxRunes(n) })
	placeholderColor(c, el.Element)
	fieldLook(c, el.Element, true)
	selectAllOnce(&e.core, &e.selectAll, s, el.SetTextSelection)
	keepCaret(e, el.TextSelection, el.SetTextSelection)
	win := windowOf(c)
	ui.Watch(read(&e.core, func() bool { return e.errMsg != "" }), func(failed, _ bool) {
		var room float32
		if failed { // the error mark sits at the end: the text stops before it
			room = errorMarkSize + errorMarkInset + 2
		}
		el.TextInsetEnd(room)
	})
	el.OnSubmit(func() { e.submitted(win, s) })
	el.OnChange(edited(&e.core, &e.text, s, &e.onChange))
	return el.Element
}

// iconRoom draws the box's icon, while it has one, in the start padding, which
// it widens. The room is added to the padding a style of the
// widget's sets, or to the input's own.
func (e *TextBoxWidget) iconRoom(c *ui.Context, el ui.Element) {
	type room struct {
		start float32
		icon  *ui.Bitmap
	}
	at := read(&e.core, func() room {
		t, rtl := c.Theme(), c.Direction() == ui.RightToLeft
		start := 3 // the side of props.pad: left, or right right to left
		if rtl {
			start = 1
		}
		r := room{inputPad, e.icon}
		for _, s := range [...]*Style{e.lookStyle(), &e.style} { // the widget's own last
			if s == nil {
				continue
			}
			if s.padSet&(1<<start) != 0 {
				r.start = t.Space(s.pad[start])
			}
		}
		return r
	})
	el.Style(style.Dynamic(func() style.Attr {
		r := at()
		var a []style.Attr
		if r.icon != nil {
			a = append(a, style.PaddingStart(r.start+iconSide(c)+c.Theme().Space(1.5)))
		}
		return style.Of(a...)
	}))
	drawOver(el, func(p *ui.Painter, rect ui.Rect) {
		r := at()
		if r.icon == nil {
			return
		}
		side := iconSide(c)
		x := rect.X + r.start
		if c.Direction() == ui.RightToLeft {
			x = rect.X + rect.W - r.start - side
		}
		p.Image(r.icon, ui.Rect{X: x, Y: rect.Y + (rect.H-side)/2, W: side, H: side}, ui.Contain)
	})
}

// inputWidth is the width a text input asks for, besides its padding and line,
// where its container gives it none.
const inputWidth = 200

// inputPad is the padding of the sides of ui's text inputs.
const inputPad = 10

// placeholderColor gives el the skin's color of placeholders, under a skin.
func placeholderColor(c *ui.Context, el ui.Element) {
	el.Style(style.Dynamic(func() style.Attr {
		if tk, _ := skinOf(c); tk != nil {
			return style.PlaceholderColor(tk.TextPlaceholder)
		}
		return style.Attr{}
	}))
}

// fieldLook gives el, a field, the fork's look of an input: without a skin,
// the controls' outline (controlBorder's, or plainOutline), darker under the
// pointer, the accent with the focus in it, Danger while invalid, and, if
// fill, the fill of what is typed into (plainField). Under a skin it gives the
// outline SetControlBorder set, if any.
func fieldLook(c *ui.Context, el ui.Element, fill bool) {
	el.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		if tk, _ := skinOf(c); tk != nil { // SetControlBorder tells the windows as a skin does
			if cb := controlBorder(t.Dark); cb.IsSet() {
				return style.BorderColor(cb)
			}
			return style.Attr{}
		}
		line := skinRole(roleControlBorder, t)
		a := style.Of(style.BorderColor(line), style.Hover(style.BorderColor(line.Mix(t.Resolve(t.Text), 0.25))),
			style.FocusWithin(style.BorderColor(t.Resolve(t.Accent))), style.Invalid(style.BorderColor(t.Resolve(t.Danger))))
		if fill {
			f := plainField
			if t.Dark {
				f = plainFieldDark
			}
			a = style.Of(a, style.Background(f))
		}
		return a
	}))
}

// selectAllOnce selects all of s with sel, in the window being built, when *on
// says SelectAll asked for it, and takes the request back: once, in the next
// frame the control shows in.
func selectAllOnce[E any](b *core, on *bool, s *ui.Signal[string], sel func(start, end int) E) {
	c := ui.Current()
	if windowOf(c).measuring {
		return
	}
	all := func() { sel(0, utf8.RuneCountInString(s.Peek())) }
	made := false
	ui.Watch(read(b, func() bool { return *on }), func(v, _ bool) {
		if v {
			if all(); !made {
				c.Post(all) // the caret the window kept of the one before comes after the build
			}
			mu.Lock()
			*on = false
			mu.Unlock()
		}
	})
	made = true
}

// keepCaret hands the caret and the selection of a text input over to the one
// made in its place (keep): the core hands them over with the focus, and this
// for an input without it.
func keepCaret[E any](w Control, get func() (int, int), set func(start, end int) E) {
	keep(w, "caret", func() any {
		a, b := get()
		return [2]int{a, b}
	}, func(v any) {
		s := v.([2]int)
		set(s[0], s[1])
	})
}

// MultilineTextBoxWidget is a text input of several lines.
type MultilineTextBoxWidget struct {
	common[MultilineTextBoxWidget]
	text        mirror[string]
	placeholder string
	readOnly    bool
	onChange    func()
	selectAll   bool // SelectAll asked, not yet carried out
}

// MultilineTextBox makes an empty text input of several lines.
func MultilineTextBox() *MultilineTextBoxWidget {
	v := &MultilineTextBoxWidget{}
	v.init(v)
	v.lookAs(skinhook.KindField)
	mu.Lock()
	v.setFills(true)
	mu.Unlock()
	return v
}

func (v *MultilineTextBoxWidget) Text() string { mu.Lock(); defer mu.Unlock(); return v.text.value }
func (v *MultilineTextBoxWidget) SetText(s string) *MultilineTextBoxWidget {
	v.change(func() { v.text.set(s) })
	return v
}
func (v *MultilineTextBoxWidget) SetPlaceholder(s string) *MultilineTextBoxWidget {
	v.change(func() { v.placeholder = s })
	return v
}

// SelectAll selects all the text (see TextBoxWidget.SelectAll).
func (v *MultilineTextBoxWidget) SelectAll() *MultilineTextBoxWidget {
	v.change(func() { v.selectAll = true })
	return v
}
func (v *MultilineTextBoxWidget) SetEditable(on bool) *MultilineTextBoxWidget {
	v.change(func() { v.readOnly = !on })
	return v
}
func (v *MultilineTextBoxWidget) OnChange(fn func()) *MultilineTextBoxWidget {
	v.change(func() { v.onChange = fn })
	return v
}

func (v *MultilineTextBoxWidget) build(c *ui.Context) ui.Element {
	s := v.text.signal(&v.core, "text")
	el := ui.TextArea(s)
	el.ContentWidth(inputWidth).Style(style.MinWidth(0))
	el.Style(style.Grow(1)) // as a table or a list does: it takes the room a box or a page gives
	el.Placeholder(read(&v.core, func() string { return v.placeholder }))
	el.ReadOnly(read(&v.core, func() bool { return v.readOnly }))
	placeholderColor(c, el.Element)
	fieldLook(c, el.Element, true)
	if windowOf(c).measuring {
		el.Lines(1, 8) // a window fitted to its content counts a few lines
	}
	selectAllOnce(&v.core, &v.selectAll, s, el.SetTextSelection)
	keepCaret(v, el.TextSelection, el.SetTextSelection)
	el.OnChange(edited(&v.core, &v.text, s, &v.onChange))
	return el.Element
}
