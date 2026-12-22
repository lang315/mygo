package widget

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LabelWidget shows a line of text.
type LabelWidget struct {
	common[LabelWidget]
	text        string
	spans       []ui.Span
	useMnemonic bool      // SetUseMnemonic(true)
	marked      int       // 1 + the index of the character the key of its row of Fields underlines, 0 for none
	role        *textRole // a role the widgets give their own labels, as a dialog's title
}

// Label makes a label showing s.
func Label(s string) *LabelWidget {
	l := &LabelWidget{text: s}
	l.init(l)
	l.still = true
	return l
}

// SetText changes the text.
func (l *LabelWidget) SetText(s string) *LabelWidget {
	l.change(func() { l.text, l.spans = s, nil })
	return l
}

// Rich shows spans of styled text instead of plain text, where gota used
// Pango markup: bold is style.FontWeight(700), color is style.TextColor, in
// the Style of a span. Text returns their
// text; SetText makes the label plain again.
func (l *LabelWidget) Rich(spans ...ui.Span) *LabelWidget {
	var b strings.Builder
	for _, s := range spans {
		b.WriteString(s.Text)
	}
	l.change(func() { l.spans, l.text = spans, b.String() })
	return l
}

// Text returns the text.
func (l *LabelWidget) Text() string { mu.Lock(); defer mu.Unlock(); return l.text }

func (l *LabelWidget) build(c *ui.Context) ui.Element {
	mu.Lock()
	rich, marks, marked := len(l.spans) > 0, l.useMnemonic, l.marked
	mu.Unlock()
	var e ui.Element
	switch {
	case rich:
		e = ui.Spans(read(&l.core, func() []ui.Span { return l.spans }))
	case marks:
		text := read(&l.core, func() string { return l.text })
		e = ui.Spans(func() []ui.Span {
			label, at := mnemonicFace(c, text())
			if at < 0 {
				return []ui.Span{{Text: label}}
			}
			return mnemonicSpans(label, at)
		})
		registerMnemonic(func() rune { _, key, _ := parseMnemonic(text()); return key }, e, true, nil)
	case marked > 0:
		text := read(&l.core, func() string { return l.text })
		e = ui.Spans(func() []ui.Span {
			s := text()
			if marked > utf8.RuneCountInString(s) || !windowOf(c).answersMnemonics() || c.Modifiers()&ui.Alt == 0 {
				return []ui.Span{{Text: s}}
			}
			return mnemonicSpans(s, marked-1)
		})
	default:
		e = ui.Text(read(&l.core, func() string { return l.text }))
	}
	if l.role != nil { // under the label's own style, which render applies
		e.Style(style.Dynamic(func() style.Attr { return l.role.attr(c) }))
	}
	return e
}

// remake makes a label of plain text one of spans, as one that underlines its
// key is too, and back.
func (l *LabelWidget) remake(c *ui.Context, place func()) {
	ui.DynamicOn(read(&l.core, func() [2]bool { return [2]bool{len(l.spans) > 0, l.useMnemonic} }), func([2]bool) { place() })
}

// SetUseMnemonic says whether an "&" in the text marks a key, as WinForms'
// UseMnemonic: Alt and the key then give the keyboard focus to the next
// control that takes it, and the "&" is not shown ("&&" is one). Unlike
// WinForms it is off by default: a label shows data (a URL "a=1&b=2", a name
// "Tom & Jerry") and would lose its ampersands. The labels of Fields rows
// have mnemonics without it.
func (l *LabelWidget) SetUseMnemonic(on bool) *LabelWidget {
	l.change(func() { l.useMnemonic = on })
	return l
}
