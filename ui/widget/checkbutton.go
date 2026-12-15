package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckButtonWidget is a button that stays pressed while it is checked, as
// Bold in an editor's toolbar: a click presses it or lets it go, as does
// Space while it has the keyboard focus. It is ui.Toggle underneath, as
// DevExpress's CheckButton.
type CheckButtonWidget struct {
	common[CheckButtonWidget]
	text     string
	icon     *ui.SVG
	on       mirror[bool]
	onChange func()
}

// CheckButton makes a check button showing text, not checked.
func CheckButton(text string) *CheckButtonWidget {
	b := &CheckButtonWidget{text: text}
	b.init(b)
	b.control = true // as high as a Button
	b.selected = func() bool { return b.on.value }
	return b
}

// Checked reports whether the button is pressed.
func (b *CheckButtonWidget) Checked() bool { mu.Lock(); defer mu.Unlock(); return b.on.value }

// SetChecked presses the button or lets it go, without running OnChange.
func (b *CheckButtonWidget) SetChecked(on bool) *CheckButtonWidget {
	b.change(func() { b.on.set(on) })
	return b
}

// SetIcon shows an icon before the text, in the color of the text, as
// ButtonWidget's; nil removes it. A button with no text is named by its
// tooltip.
func (b *CheckButtonWidget) SetIcon(s *ui.SVG) *CheckButtonWidget {
	b.change(func() { b.icon = s })
	return b
}

// OnChange runs fn, on the event goroutine, after the user pressed the
// button or let it go. A setter does not run it.
func (b *CheckButtonWidget) OnChange(fn func()) *CheckButtonWidget {
	b.change(func() { b.onChange = fn })
	return b
}

func (b *CheckButtonWidget) build(c *ui.Context) ui.Element {
	s := b.on.signal(&b.core, "on")
	e := ui.ToggleFace(s, "").OnChange(toggled(&b.core, &b.on, s, &b.onChange))
	e.Label(read(&b.core, func() string { return b.nameOf(b.text) }))
	e.Children(func() {
		ui.DynamicOn(read(&b.core, func() face {
			if b.icon != nil {
				return face{at: -1, svg: b.icon} // named by its text, or its tooltip
			}
			return face{label: b.text, at: -1}
		}), func(f face) { b.drawFace(c, f, false, nil) })
	})
	return e.Style(style.Dynamic(func() style.Attr { return checkedLook(c, s.Get()) }))
}

func (b *CheckButtonWidget) bindValue() bool  { return b.Checked() }
func (b *CheckButtonWidget) bindApply(v bool) { b.SetChecked(v) }
