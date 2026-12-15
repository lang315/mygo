package widget

import (
	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// InfoBarWidget is a message inline in a page, as WinUI's InfoBar: an icon
// of its status, a title and a message that wraps, and at the end an action
// and a close button, each if set. It spans its box. Assistive technology
// announces it as it shows: an alert for StatusWarning and StatusDanger, a
// status for the rest.
type InfoBarWidget struct {
	common[InfoBarWidget]
	title, message string
	action         *ButtonWidget // nil for none
	close          *ButtonWidget // shown while closable
	closable       bool
	onClose        func()
}

// InfoBar returns an info bar of status s, with a title and a message.
//
//	widget.InfoBar(widget.StatusWarning, "Cần xác minh", "Mở email để xác minh.").
//		SetAction("Xác minh", verify)
func InfoBar(s Status, title, message string) *InfoBarWidget {
	i := &InfoBarWidget{title: title, message: message}
	i.init(i)
	i.status = s
	i.lookAs(skinhook.KindInfoBar)
	i.still = true
	i.close = Button("").SetIcon(closeIcon).OnClick(i.closed)
	return i
}

// SetStatus sets the status, which colors the bar and picks its icon.
func (i *InfoBarWidget) SetStatus(s Status) *InfoBarWidget {
	i.change(func() { i.status = s })
	return i
}

// Status returns the status.
func (i *InfoBarWidget) Status() Status { mu.Lock(); defer mu.Unlock(); return i.status }

// SetTitle sets the title, in semibold before the message.
func (i *InfoBarWidget) SetTitle(s string) *InfoBarWidget { i.change(func() { i.title = s }); return i }

// Title returns the title.
func (i *InfoBarWidget) Title() string { mu.Lock(); defer mu.Unlock(); return i.title }

// SetMessage sets the message, which wraps at the bar's width.
func (i *InfoBarWidget) SetMessage(s string) *InfoBarWidget {
	i.change(func() { i.message = s })
	return i
}

// Message returns the message.
func (i *InfoBarWidget) Message() string { mu.Lock(); defer mu.Unlock(); return i.message }

// SetAction shows a button of text at the end, which runs do on the event
// goroutine when clicked; "" removes it.
func (i *InfoBarWidget) SetAction(text string, do func()) *InfoBarWidget {
	var b *ButtonWidget
	if text != "" {
		b = Button(text).OnClick(do) // outside mu: a button's setters take it
	}
	i.change(func() { i.action = b })
	return i
}

// SetClosable shows a close button at the end, or takes it away. Clicking
// it hides the bar, then runs OnClose's function.
func (i *InfoBarWidget) SetClosable(on bool) *InfoBarWidget {
	i.change(func() { i.closable = on })
	return i
}

// OnClose runs f on the event goroutine after the close button hid the bar.
// Hiding it with SetVisible(false) does not run it.
func (i *InfoBarWidget) OnClose(f func()) *InfoBarWidget {
	i.change(func() { i.onClose = f })
	return i
}

// closed is the close button's OnClick, on the event goroutine.
func (i *InfoBarWidget) closed() {
	i.SetVisible(false)
	mu.Lock()
	f := i.onClose
	mu.Unlock()
	if f != nil {
		f()
	}
}

// statusIcon returns the icon of status s in base, its glyph in glyph,
// parsed once for each (kindSVG): an info bar's and a toast's.
func statusIcon(s Status, base, glyph style.Color) *ui.SVG {
	k := Info
	switch s {
	case StatusSuccess:
		k = kindSuccess
	case StatusWarning:
		k = Warning
	case StatusDanger:
		k = Error
	}
	return kindSVG(k, base, glyph)
}

// glyphOn is the color of an icon's glyph on base: the family's On under a
// skin, else white, or black where white is under 3:1 (an amber).
func glyphOn(c *ui.Context, s Status, base style.Color) style.Color {
	if tk, _ := skinOf(c); tk != nil {
		switch s {
		case StatusInfo, StatusRunning:
			return tk.Info.On
		case StatusSuccess:
			return tk.Success.On
		case StatusWarning:
			return tk.Warning.On
		case StatusDanger:
			return tk.Danger.On
		}
	}
	return plainGlyphOn(base)
}

// plainGlyphOn is the glyph's color on base without a skin: white, or black
// where white is under 3:1.
func plainGlyphOn(base style.Color) style.Color {
	if contrastOf(style.RGB(255, 255, 255), base) < 3 {
		return style.RGB(0, 0, 0)
	}
	return style.RGB(255, 255, 255)
}

// alert reports whether s is announced as an alert.
func (s Status) alert() bool { return s == StatusWarning || s == StatusDanger }

// remake makes the bar anew as it becomes an alert, or a status again: ui tells
// assistive technology of an element once what it is.
func (i *InfoBarWidget) remake(_ *ui.Context, place func()) {
	ui.DynamicOn(read(&i.core, func() bool { return i.status.alert() }), func(bool) { place() })
}

func (i *InfoBarWidget) build(c *ui.Context) ui.Element {
	status := read(&i.core, func() Status { return i.status })
	role := ui.RoleStatus
	if ui.Untrack(status).alert() {
		role = ui.RoleAlert
	}
	bar := ui.Row().Role(role).Style(style.Dynamic(func() style.Attr {
		fill, _, _, _ := statusColors(c, status())
		return style.Background(fill)
	}))
	return bar.Children(func() {
		statusFace(c, bar, status, read(&i.core, func() string { return i.title }), read(&i.core, func() string { return i.message }))
		slot(&i.core, horizontal, false, func() Control {
			if i.action == nil {
				return nil
			}
			return i.action
		})
		ui.Show(read(&i.core, func() bool { return i.closable }), func() {
			name := l10n.Close() // the icon-only button's, in the language of the moment
			locked(func() { i.close.tooltip = name })
			render(i.close, horizontal, nil)
		})
	})
}

func (i *InfoBarWidget) children() []Control {
	if i.action == nil {
		return nil
	}
	return []Control{i.action}
}

// statusFace gives box, a row, what an info bar and a toast have in common but
// for their fill: the shape and the colors of the status, its icon, and the
// title over the message, each while it is not empty.
func statusFace(c *ui.Context, box ui.Element, status func() Status, title, message func() string) {
	follow := windowOf(c).skin
	box.Style(style.Align(style.Start), style.Dynamic(func() style.Attr {
		follow.Get()
		t := c.Theme() // a skin's has its RadiusControl
		_, text, border, _ := statusColors(c, status())
		a := []style.Attr{style.Gap(t.Space(3)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.TextColor(text)}
		if border.A != 0 {
			a = append(a, style.BorderWidth(1), style.BorderColor(border))
		}
		return style.Of(a...)
	}))
	ui.Image(func() ui.ImageSource {
		follow.Get()
		s := status()
		_, _, _, base := statusColors(c, s)
		return statusIcon(s, base, glyphOn(c, s, base))
	}).Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
		side := 20 * c.Preferences().TextScale
		return style.Of(style.Width(side), style.Height(side))
	}))
	ui.Column().Style(style.Grow(1), style.Gap(func() float32 { return c.Theme().Space(0.5) })).Children(func() {
		ui.Show(func() bool { return title() != "" }, func() { ui.Text(title).Style(style.FontWeight(style.Semibold)) })
		ui.Show(func() bool { return message() != "" }, func() { ui.Text(message) })
	})
}
