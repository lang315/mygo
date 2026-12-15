package widget

import (
	"slices"

	"github.com/egoist/mygo/style"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// EditButtonKind is what a button of a ButtonEdit shows.
type EditButtonKind int

const (
	EditEllipsis EditButtonKind = iota // …, to browse or open a dialog
	EditClear                          // ×: clears the text; shows while there is any
	EditSearch                         // a magnifying glass
	EditPlus                           // +
	EditMinus                          // −
	EditDropDown                       // a chevron down
	EditGlyph                          // the button's Image
)

// EditButton is a button inside a ButtonEdit's frame. Image is drawn only
// by an EditGlyph. Tooltip shows while the pointer rests on it, and names
// it for assistive technology. OnClick is posted to the event goroutine,
// as Button's OnClick is.
type EditButton struct {
	Kind    EditButtonKind
	Image   *ui.Bitmap
	Tooltip string
	OnClick func()
}

// ButtonEditWidget is a one-line text field with buttons at its end,
// inside its frame (DevExpress's ButtonEdit). The buttons are no stops of
// Tab and leave the keyboard in the text, as DevExpress's do; Ctrl+Enter
// clicks the first Ellipsis or DropDown button shown.
type ButtonEditWidget struct {
	common[ButtonEditWidget]
	text        mirror[string]
	placeholder string
	readOnly    bool
	onChange    func()
	buttons     []EditButton
	hidden      []bool // SetButtonVisible's
}

// ButtonEdit makes an empty field with buttons at its end, in order.
func ButtonEdit(buttons ...EditButton) *ButtonEditWidget {
	b := &ButtonEditWidget{buttons: slices.Clone(buttons), hidden: make([]bool, len(buttons))}
	b.init(b)
	b.lookAs(skinhook.KindField) // typed into, as a TextBox
	b.control = true             // as high as a TextBox
	return b
}

// Text returns the text.
func (b *ButtonEditWidget) Text() string { mu.Lock(); defer mu.Unlock(); return b.text.value }

// SetText sets the text, without running OnChange.
func (b *ButtonEditWidget) SetText(s string) *ButtonEditWidget {
	b.change(func() { b.text.set(s) })
	return b
}

// SetPlaceholder sets the text shown while the field is empty.
func (b *ButtonEditWidget) SetPlaceholder(s string) *ButtonEditWidget {
	b.change(func() { b.placeholder = s })
	return b
}

// SetReadOnly keeps the user from typing in the field, or lets them again.
// The buttons still work, Clear included.
func (b *ButtonEditWidget) SetReadOnly(on bool) *ButtonEditWidget {
	b.change(func() { b.readOnly = on })
	return b
}

// OnChange runs fn, on the event goroutine, after each edit of the user,
// Clear included. A setter does not run it.
func (b *ButtonEditWidget) OnChange(fn func()) *ButtonEditWidget {
	b.change(func() { b.onChange = fn })
	return b
}

// SetButtonVisible shows or hides the button of index i; a hidden one
// takes no room. An index out of range is ignored.
func (b *ButtonEditWidget) SetButtonVisible(i int, on bool) *ButtonEditWidget {
	b.change(func() {
		if i >= 0 && i < len(b.hidden) {
			b.hidden[i] = !on
		}
	})
	return b
}

// editShapes are the Lucide icons of the kinds (ISC license); DropDown's
// is chevronDown, Glyph has none.
var editShapes = [...]string{
	EditEllipsis: `<circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/>`,
	EditClear:    `<path d="M18 6 6 18"/><path d="m6 6 12 12"/>`,
	EditSearch:   `<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>`,
	EditPlus:     `<path d="M5 12h14"/><path d="M12 5v14"/>`,
	EditMinus:    `<path d="M5 12h14"/>`,
	EditDropDown: "",
}

// editIcons are the kinds' icons, parsed when a ButtonEdit first shows
// one: parsed at the start of the program, they would cost every app.
// Under mu.
var editIcons [len(editShapes)]*ui.SVG

// editIcon returns the icon of kind k, nil for none. Under mu.
func editIcon(k EditButtonKind) *ui.SVG {
	switch {
	case k == EditDropDown:
		return chevronDown
	case k < 0 || int(k) >= len(editShapes):
		return nil
	case editIcons[k] == nil:
		editIcons[k] = lucide(editShapes[k])
	}
	return editIcons[k]
}

// name is what names button i: its tooltip, or its kind's name.
func (b *ButtonEditWidget) name(i int) string {
	k := &b.buttons[i]
	if k.Tooltip != "" {
		return k.Tooltip
	}
	switch k.Kind {
	case EditEllipsis:
		return l10n.More()
	case EditClear:
		return l10n.Clear()
	case EditSearch:
		return l10n.Search()
	case EditDropDown:
		return l10n.Open()
	case EditPlus:
		return "+"
	case EditMinus:
		return "−"
	}
	return ""
}

// press clicks button i: Clear empties the text, as an edit of the user,
// then its OnClick runs. Under mu.
func (b *ButtonEditWidget) press(i int) {
	k := b.buttons[i]
	if k.Kind != EditClear || b.text.value == "" {
		if k.OnClick != nil {
			Post(k.OnClick)
		}
		return
	}
	b.text.set("")
	b.changed()
	h, write, click := b.onChange, b.bound.write, k.OnClick
	Post(func() {
		if h != nil {
			h()
		}
		if write != nil {
			write("")
		}
		if click != nil {
			click()
		}
	})
}

// dropButton is the index of the first Ellipsis or DropDown button shown,
// -1 for none. Under mu.
func (b *ButtonEditWidget) dropButton() int {
	for i, k := range b.buttons {
		if !b.hidden[i] && (k.Kind == EditEllipsis || k.Kind == EditDropDown) {
			return i
		}
	}
	return -1
}

func (b *ButtonEditWidget) build(c *ui.Context) ui.Element {
	s := b.text.signal(&b.core, "text")
	win := windowOf(c)
	var in *ui.TextInputElement
	frame := b.editFrame(c, func() {
		in = b.editText(c, b, s)
		in.Placeholder(read(&b.core, func() string { return b.placeholder }))
		placeholderColor(c, in.Element)
		in.ReadOnly(read(&b.core, func() bool { return b.readOnly }))
		in.OnChange(edited(&b.core, &b.text, s, &b.onChange))
		in.OnSubmit(func() { acceptForm(win) }) // Enter in the line clicks the form's accept button
		in.OnKey(func(k ui.KeyEvent) bool {
			if k.Key != ui.KeyEnter || k.Mods != ui.Ctrl {
				return false
			}
			win.catchUp()
			pressed := false
			locked(func() {
				if i := b.dropButton(); i >= 0 {
					b.press(i)
					pressed = true
				}
			})
			return pressed
		})
		for i := range b.buttons {
			k := b.buttons[i]
			e := editButtonBase(c).Label(read(&b.core, func() string { return b.name(i) }))
			e.Hidden(read(&b.core, func() bool { return b.hidden[i] || k.Kind == EditClear && s.Get() == "" }))
			if k.Tooltip != "" {
				e.Tooltip(k.Tooltip)
			}
			e.OnClick(func() {
				win.catchUp()
				locked(func() { b.press(i) })
			})
			e.Children(func() { editFace(c, k) })
		}
	})
	return frame
}

// editText is the text input of an editFrame, which takes the widget's focus
// and keeps its caret.
func (b *core) editText(c *ui.Context, w Control, s *ui.Signal[string]) *ui.TextInputElement {
	in := ui.TextInputBase(s)
	in.ContentWidth(inputWidth) // a TextBox's width, in a row too
	in.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Grow(1), style.MinWidth(0), style.Padding(t.Space(1.5), t.Space(2.5)))
	}))
	b.takesFocus(in.Element)
	keepCaret(w, in.TextSelection, in.SetTextSelection)
	return in
}

// acceptForm clicks the accept button of the form of win, if it can be.
func acceptForm(win *window) {
	if win.takenKey(ui.KeyEnter, true) {
		return
	}
	var accept *ButtonWidget
	locked(func() {
		if f := win.form; f != nil {
			accept = f.accept
		}
	})
	if accept.canClick(win) {
		accept.onClicked()
	}
}

// editFrame is the frame of a field with buttons inside it, ButtonEdit's
// and TimeSpanEdit's, with a text input's look and edge: the accent while
// the text has the focus. children makes the text and the buttons, which
// stop before an ErrorProvider's mark at the end.
func (b *core) editFrame(c *ui.Context, children func()) ui.Element {
	frame := ui.Row().Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Radius(t.Radius), style.BorderWidth(1), style.Align(style.Stretch), style.MinWidth(t.Space(35)), style.MinHeight(28))
	}))
	// Under a skin, ui's TextInput's edge and fill, which the fork's frame
	// had and fieldLook leaves to the skin: the text input inside draws none.
	frame.Style(style.Dynamic(func() style.Attr {
		if tk, _ := skinOf(c); tk == nil {
			return style.Attr{}
		}
		t := c.Theme()
		return style.Of(style.Background(t.Surface), style.BorderColor(t.Border), style.Hover(style.BorderColor(t.BorderStrong)),
			style.FocusWithin(style.BorderColor(t.Accent)), style.Invalid(style.BorderColor(t.Danger)))
	}))
	fieldLook(c, frame, true)
	marked := read(b, func() bool { return b.errMsg != "" })
	frame.Style(style.Dynamic(func() style.Attr {
		if !marked() {
			return style.Attr{}
		}
		return style.PaddingEnd(errorMarkSize + errorMarkInset + 2)
	}))
	frame.Children(children)
	return frame
}

// editButtonBase is a button inside an editFrame: no stop of Tab, and a
// click leaves the focus in the text.
func editButtonBase(c *ui.Context) ui.Element {
	e := ui.Box().Role(ui.RoleButton).KeepFocus()
	e.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Width(t.Space(6)), style.NoShrink(true), style.Margin(t.Space(0.5)), style.Radius(t.Radius),
			style.Align(style.Center), style.Justify(style.Center),
			style.Hover(style.Background(t.SurfaceHover)), style.Pressed(style.Background(t.SurfacePressed)))
	}))
	return e
}

// editFace draws the icon of a button of kind k, or its Image.
func editFace(c *ui.Context, k EditButton) {
	if k.Kind == EditGlyph {
		ui.Image(k.Image).Style(style.Dynamic(func() style.Attr { side := iconSide(c); return style.Of(style.Width(side), style.Height(side)) }))
		return
	}
	mu.Lock()
	svg := editIcon(k.Kind)
	mu.Unlock()
	if svg != nil {
		ui.Icon(svg).Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			return style.Of(style.FontSize(t.Space(3.5)), style.TextColor(t.TextMuted))
		}))
	}
}

func (b *ButtonEditWidget) bindValue() string  { return b.Text() }
func (b *ButtonEditWidget) bindApply(v string) { b.SetText(v) }
