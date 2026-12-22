package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// StatusStripWidget is a bar of status items, for the bottom of a form
// (Form.StatusStrip): StatusLabels, Springs, StatusProgress bars and
// Separators, in a row.
type StatusStripWidget struct {
	common[StatusStripWidget]
	items []Control
}

// StatusStrip makes a status bar of items.
func StatusStrip(items ...Control) *StatusStripWidget {
	s := &StatusStripWidget{items: items}
	s.init(s)
	s.lookAs(skinhook.KindStatusStrip)
	return s
}

// Add adds items after the others.
func (s *StatusStripWidget) Add(items ...Control) *StatusStripWidget {
	s.change(func() { s.items = append(s.items, items...) })
	return s
}

func (s *StatusStripWidget) build(c *ui.Context) ui.Element {
	row := ui.Row().Style(style.Align(style.Center), style.BorderWidth(1, 0, 0, 0), style.BorderColor(style.Palette.Border),
		style.Dynamic(func() style.Attr {
			t := c.Theme()
			a := style.Of(style.Gap(t.Space(3)), style.Padding(t.Space(1), t.Space(3)))
			if tk, _ := skinOf(c); tk != nil {
				a = style.Of(a, style.Background(tk.Chrome))
			}
			return a
		}))
	items := read(&s.core, func() []Control { return slices.Clone(s.items) })
	return row.Children(func() {
		ui.For(items, func(w Control) Control { return w }, func(w Control) { render(w, horizontal, nil) })
	})
}

// StatusLabelWidget is text with an optional icon before it, for a status
// strip. Its setters change it while the app runs.
type StatusLabelWidget struct {
	common[StatusLabelWidget]
	text string
	icon *ui.SVG
}

// StatusLabel makes a status item showing text.
func StatusLabel(text string) *StatusLabelWidget {
	l := &StatusLabelWidget{text: text}
	l.init(l)
	return l
}

// SetText changes the text.
func (l *StatusLabelWidget) SetText(s string) *StatusLabelWidget {
	l.change(func() { l.text = s })
	return l
}

// SetIcon shows an icon before the text, in the color of the text; nil
// removes it.
func (l *StatusLabelWidget) SetIcon(icon *ui.SVG) *StatusLabelWidget {
	l.change(func() { l.icon = icon })
	return l
}

func (l *StatusLabelWidget) build(c *ui.Context) ui.Element {
	row := ui.Row().Style(style.Align(style.Center), style.Dynamic(func() style.Attr {
		return style.Of(style.Gap(c.Theme().Space(1.5)), skinType(c, captionRole)) // the text's size
	}))
	type shown struct {
		text string
		icon *ui.SVG
	}
	return row.Children(func() {
		ui.DynamicOn(read(&l.core, func() shown { return shown{l.text, l.icon} }), func(s shown) {
			if s.icon != nil {
				ui.Icon(s.icon).Style(style.Dynamic(func() style.Attr {
					if tk, scale := skinOf(c); tk != nil { // the skin's icon side, not the caption's size
						return style.Of(style.Width(tk.Icon*scale), style.Height(tk.Icon*scale), style.FontSize(tk.Icon*scale))
					}
					return style.Attr{}
				}))
			}
			ui.Text(s.text)
		})
	})
}

// StatusProgress makes a small progress bar for a status strip: SetFraction
// sets how far the task is, 0 to 1, and a negative fraction shows a task of
// unknown length.
func StatusProgress() *ProgressBarWidget { return ProgressBar().SetSize(96, 0) }

// SpringWidget takes the free width of its row, pushing the items after it
// to the end.
type SpringWidget struct{ common[SpringWidget] }

// Spring makes an empty item that takes the free room of a status strip or
// a tool strip.
func Spring() *SpringWidget {
	s := &SpringWidget{}
	s.init(s)
	s.still = true
	return s
}

func (s *SpringWidget) build(*ui.Context) ui.Element { return ui.Spacer() }

// StatusStrip docks s at the bottom of the form, below its content; nil
// removes it.
func (w *Form) StatusStrip(s *StatusStripWidget) *Form {
	w.change(func() { w.status = s })
	return w
}

func (s *StatusStripWidget) children() []Control { return s.items }
