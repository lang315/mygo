package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// PopupEditWidget is a field showing a text, whose drop-down holds any
// controls, as DevExpress's PopupContainerEdit: a click on it, Enter, Space
// or Alt+Down opens the drop-down; Escape, a click outside it or on the field
// closes it. The app reads the controls in OnClosed and sets the field's
// text. It is ui.Popover underneath, below a field with a ComboBox's look.
type PopupEditWidget struct {
	common[PopupEditWidget]
	text     string
	controls []Control
	open     mirror[bool]
	onClosed func()
}

// PopupEdit makes a closed PopupEdit whose drop-down holds controls, in a
// column.
func PopupEdit(controls ...Control) *PopupEditWidget {
	p := &PopupEditWidget{controls: controls}
	p.init(p)
	p.lookAs(skinhook.KindComboBox)
	p.control = true
	for _, w := range controls {
		adopt(&p.core, w)
	}
	return p
}

// SetText sets the text the field shows.
func (p *PopupEditWidget) SetText(s string) *PopupEditWidget {
	p.change(func() { p.text = s })
	return p
}

// Text returns the text the field shows.
func (p *PopupEditWidget) Text() string { mu.Lock(); defer mu.Unlock(); return p.text }

// ShowPopup opens the drop-down, ClosePopup closes it. Neither runs
// OnClosed, as a setter runs no handler.
func (p *PopupEditWidget) ShowPopup() *PopupEditWidget {
	p.change(func() { p.open.set(true) })
	return p
}

func (p *PopupEditWidget) ClosePopup() *PopupEditWidget {
	p.change(func() { p.open.set(false) })
	return p
}

// IsOpen reports whether the drop-down shows.
func (p *PopupEditWidget) IsOpen() bool { mu.Lock(); defer mu.Unlock(); return p.open.value }

// OnClosed runs fn, on the event goroutine, after the user closed the
// drop-down: with Escape, a click outside it or a click on the field.
func (p *PopupEditWidget) OnClosed(fn func()) *PopupEditWidget {
	p.change(func() { p.onClosed = fn })
	return p
}

func (p *PopupEditWidget) build(c *ui.Context) ui.Element {
	open, user := p.open.signalUser(&p.core, "open")
	field := ui.ButtonBase().Role(ui.RolePopUpButton).Value(read(&p.core, func() string { return p.text }))
	comboTrigger(c, field, read(&p.core, func() string { return p.text }))
	// A press on the field is not outside the drop-down: it toggles what a
	// setter left.
	field.OnPress(pressed(c)).OnClick(func() { open.Set(!open.Peek()) })
	field.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == ui.Alt && k.Key == ui.KeyDown {
			open.Set(true)
			return true
		}
		return false
	})
	// The user's open and close are the widget's; a setter's come back
	// equal, and a close by the user runs OnClosed.
	ui.Watch(open.Get, func(on, _ bool) {
		var fn func()
		closed := false
		locked(func() {
			if user() && p.open.commit(&p.core, open) && !on {
				fn, closed = p.onClosed, true
			}
		})
		// A press outside that closed it on nothing that takes the focus
		// leaves the focus in the field, as on the fork: after the press,
		// which takes it off the field.
		if closed {
			c.Post(func() {
				if c.FocusedElement() == (ui.Element{}) && field.Available() {
					field.Focus()
				}
			})
		}
		if fn != nil {
			Post(fn)
		}
	})
	// A hide closes it as ClosePopup does, a ShowPopup while hidden too: the
	// widget's value first, so that the signal's close is no user's.
	hidden := read(&p.core, p.isHidden)
	ui.Watch(func() bool { return hidden() && open.Get() }, func(close, _ bool) {
		if close {
			locked(func() { p.open.set(false); p.changed() })
			open.Set(false)
		}
	})
	ui.PopoverBase(field, open, func(panel ui.Element) {
		comboPanel(c, panel)
		panel.Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			return style.Of(style.Padding(t.Space(2)), style.Gap(t.Space(2)))
		}))
		for _, w := range p.controls {
			render(w, vertical, nil)
		}
	}, comboPlace)
	return field
}

func (p *PopupEditWidget) children() []Control { return p.controls }
