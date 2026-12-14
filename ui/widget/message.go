//go:build widget_unported

package widget

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// Kind is what a message dialog is about, shown by its icon.
type Kind uint8

const (
	Info Kind = iota
	Warning
	Question
	Error
)

// kindSuccess is an info bar's success icon, a check in a circle: no
// message dialog has it.
const kindSuccess = Error + 1

// kindShapes are the message dialogs' icons, filled, drawn in a 32 by 32
// box: %[1]s is the color of the shape, %[2]s that of the glyph on it.
var kindShapes = [...]string{
	Info:     `<circle cx="16" cy="16" r="15" fill="%[1]s"/><circle cx="16" cy="9.5" r="2.2" fill="%[2]s"/><path d="M16 14.5v9" stroke="%[2]s" stroke-width="3.4" stroke-linecap="round" fill="none"/>`,
	Warning:  `<path d="M16 3 30 28H2z" fill="%[1]s" stroke="%[1]s" stroke-width="3" stroke-linejoin="round"/><path d="M16 11.5v8" stroke="%[2]s" stroke-width="3" stroke-linecap="round" fill="none"/><circle cx="16" cy="24" r="1.9" fill="%[2]s"/>`,
	Question: `<circle cx="16" cy="16" r="15" fill="%[1]s"/><path d="M11.5 12.5a4.5 4.5 0 1 1 6.5 4c-1.6.9-2 1.9-2 3.3" stroke="%[2]s" stroke-width="3" stroke-linecap="round" fill="none"/><circle cx="16" cy="24.5" r="2" fill="%[2]s"/>`,
	Error:    `<circle cx="16" cy="16" r="15" fill="%[1]s"/><path d="m10.5 10.5 11 11m0-11-11 11" stroke="%[2]s" stroke-width="3.4" stroke-linecap="round" fill="none"/>`,

	// An info bar's alone.
	kindSuccess: `<circle cx="16" cy="16" r="15" fill="%[1]s"/><path d="m9.5 16.5 4.5 4.5 8.5-9" stroke="%[2]s" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round" fill="none"/>`,
}

// plainKindIcons are the icons without a skin: in their own colors, the
// same on every platform and theme.
var plainKindIcons = [...]*ui.SVG{
	Info:     kindIconOf(Info, "#1976d2", "#fff"),
	Warning:  kindIconOf(Warning, "#fbc02d", "#000"),
	Question: kindIconOf(Question, "#1976d2", "#fff"),
	Error:    kindIconOf(Error, "#d32f2f", "#fff"),
}

func kindIconOf(k Kind, base, glyph string) *ui.SVG {
	return filledIcon(fmt.Sprintf(kindShapes[k], base, glyph))
}

// skinKindIcons are the icons in a skin's colors, a *ui.SVG for each
// kindKey, parsed once.
var skinKindIcons sync.Map

type kindKey struct {
	kind        Kind
	base, glyph ui.Color
}

// kindSVG returns the icon of kind k in base, its glyph in glyph.
func kindSVG(k Kind, base, glyph ui.Color) *ui.SVG {
	key := kindKey{k, base, glyph}
	if s, ok := skinKindIcons.Load(key); ok {
		return s.(*ui.SVG)
	}
	css := func(c ui.Color) string { return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A) }
	s, _ := skinKindIcons.LoadOrStore(key, kindIconOf(k, css(base), css(glyph)))
	return s.(*ui.SVG)
}

// kindIconSVG returns the icon of kind k: in the skin's colors of the
// appearance, its kind's family (Question the accent's), or the plain icon
// without a skin.
func kindIconSVG(k Kind, dark bool) *ui.SVG {
	t := skinhook.Get(dark)
	switch {
	case t == nil:
		return plainKindIcons[k]
	case k == Info:
		return kindSVG(k, t.Info.Base, t.Info.On)
	case k == Warning:
		return kindSVG(k, t.Warning.Base, t.Warning.On)
	case k == Error:
		return kindSVG(k, t.Danger.Base, t.Danger.On)
	}
	return kindSVG(k, t.Accent.Base, t.Accent.On)
}

func filledIcon(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">` + shapes + `</svg>`))
}

// lucide wraps the shapes of a Lucide icon in its svg element.
func lucide(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

// IconWidget shows an SVG icon in the color of the text around it.
type IconWidget struct {
	common[IconWidget]
	svg  *ui.SVG
	size float32
}

// Icon makes an icon of svg, size DIPs high; 0 is the text's size. Color
// it with TextColor. There are no named icons: embed the SVGs you need.
func Icon(svg *ui.SVG, size float32) *IconWidget {
	i := &IconWidget{svg: svg, size: size}
	i.init(i)
	return i
}

func (i *IconWidget) build(c *ui.Context) ui.Element {
	e := ui.Icon(c, i.svg)
	if i.size > 0 {
		e.FontSize(i.size)
	}
	return e
}

// kindIconWidget is a message dialog's icon, in its kind's own colors.
type kindIconWidget struct {
	common[kindIconWidget]
	kind Kind
}

func kindIcon(k Kind) *kindIconWidget {
	i := &kindIconWidget{kind: k}
	i.init(i)
	return i
}

func (i *kindIconWidget) build(c *ui.Context) ui.Element {
	return ui.Image(c, kindIconSVG(i.kind, c.Theme().Dark)).Size(32, 32)
}

// message runs a dialog over parent showing text, input under it if any,
// and buttons at the bottom, the last the default. It returns the index of
// the button chosen, -1 when the dialog closed otherwise. wire, if any,
// gets the default button and a function choosing it.
func message(parent *Form, kind Kind, minHeight int, title, text string, input Control, wire func(ok *ButtonWidget, choose func()), buttons ...string) int {
	d, chosen := messageDialog(parent, kind, minHeight, title, text, input, wire, buttons...)
	d.Run()
	return chosen()
}

// captionShowsTitle is whether the window of a dialog has a caption that
// shows its title: a dialog with a parent is a sheet on macOS, which has
// none, and a browser sets only the page's title.
func captionShowsTitle(goos string, hasParent bool) bool {
	return goos != "js" && !(goos == "darwin" && hasParent)
}

// messageDialog makes message's dialog, and the function that tells which
// button was chosen once it closed.
func messageDialog(parent *Form, kind Kind, minHeight int, title, text string, input Control, wire func(ok *ButtonWidget, choose func()), buttons ...string) (*Dialog, func() int) {
	chosen := -1
	// The first answer wins: a second, queued while the first ran, must
	// not change what Run's caller reads.
	answer := func(i int) {
		if chosen < 0 {
			chosen = i
		}
	}
	var d *Dialog
	bar := ButtonBox()
	var ok *ButtonWidget
	for i, s := range buttons {
		ok = Button(s).OnClick(func() { answer(i); d.Close() })
		bar.Add(ok)
	}
	ok.Suggested()
	// The text keeps the icon's height at least, centred in it: one line sits
	// beside the icon's middle, more lines leave the icon at the top.
	body := VBox(8)
	if input != nil {
		body.VAlign(Start) // the label and the input start at the icon's top
	}
	if text != "" {
		body.Pack(Label(text).Align(Start), input == nil, false)
	}
	if input != nil {
		body.Add(input)
	} else {
		ok.Focus() // Enter or Space answers with the default
	}
	content := VBox(12).
		Pack(HBox(12).Add(kindIcon(kind).VAlign(Start)).Pack(body, true, true), true, true).
		Add(bar)
	d = NewDialog(parent, title, "", 420, 0, content)
	if minHeight > 0 {
		d.SetMinimumSize(0, minHeight)
	}
	d.title.SetVisible(!captionShowsTitle(runtime.GOOS, parent != nil))
	d.change(func() { d.fixedFrame = true })
	d.SetResizable(false)
	if wire != nil {
		last := len(buttons) - 1
		wire(ok, func() { answer(last); d.Close() })
	}
	return d, func() int { return chosen }
}

// Alert shows text in a dialog over parent (nil for none) and returns when
// the user dismisses it. It blocks as Dialog.Run does.
func Alert(parent *Form, kind Kind, title, text string) {
	message(parent, kind, 0, title, text, nil, nil, l10n.Ok())
}

// Confirm asks a question in a dialog over parent and reports whether the
// user chose Yes; No, which is the default, and closing the dialog say no.
func Confirm(parent *Form, kind Kind, title, text string) bool {
	return message(parent, kind, 0, title, text, nil, nil, l10n.Yes(), l10n.No()) == 0
}

// InputString asks for a line of text, label above an entry holding value,
// and returns it with ok true for OK or Enter.
func InputString(parent *Form, kind Kind, title, label, value string) (s string, ok bool) {
	e := TextBox().SetText(value).Focus()
	n := message(parent, kind, 0, title, label, e, func(_ *ButtonWidget, choose func()) { e.OnEnter(choose) }, l10n.Cancel(), l10n.Ok())
	return e.Text(), n == 1
}

// InputInt asks for a whole number from min to max, stepping by step,
// starting at value.
func InputInt(parent *Form, kind Kind, title, label string, min, max, step, value int) (n int, ok bool) {
	s := NumericUpDown(float64(min), float64(max), float64(step)).SetValue(float64(value)).Focus()
	i := message(parent, kind, 0, title, label, s, func(_ *ButtonWidget, choose func()) { s.OnEnter(choose) }, l10n.Cancel(), l10n.Ok())
	return s.Int(), i == 1
}

// InputSelect asks to choose one of opts and returns its Value. OK stays
// disabled until a choice is made. Its dialog fits its content, no lower
// than 240 DIPs: the open list is drawn inside the window.
func InputSelect(parent *Form, kind Kind, title, label string, opts ...Option) (value string, ok bool) {
	c := ComboBox(opts...)
	n := message(parent, kind, 240, title, label, c, func(okButton *ButtonWidget, _ func()) {
		okButton.SetDisabled(true)
		c.OnChange(func() { okButton.SetDisabled(c.Value() == "") })
	}, l10n.Cancel(), l10n.Ok())
	return c.Value(), n == 1
}
