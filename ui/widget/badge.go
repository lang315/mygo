package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// BadgeWidget is a short text in a pill colored by its status, as "Live" or
// "Sai mật khẩu" in a list of accounts. A running badge has a dot before its
// text and may show its current step after the pill.
type BadgeWidget struct {
	common[BadgeWidget]
	text, detail string
}

// Badge returns a badge of text, of StatusNone.
//
//	widget.Badge("Live").SetStatus(widget.StatusSuccess)
func Badge(text string) *BadgeWidget {
	b := &BadgeWidget{text: text}
	b.init(b)
	return b
}

// SetText sets the text in the pill.
func (b *BadgeWidget) SetText(s string) *BadgeWidget {
	b.change(func() { b.text = s })
	return b
}

// Text returns the text in the pill.
func (b *BadgeWidget) Text() string { mu.Lock(); defer mu.Unlock(); return b.text }

// SetStatus sets the status, which colors the pill.
func (b *BadgeWidget) SetStatus(s Status) *BadgeWidget {
	b.change(func() { b.status = s })
	return b
}

// Status returns the status.
func (b *BadgeWidget) Status() Status { mu.Lock(); defer mu.Unlock(); return b.status }

// SetDetail sets the current step of a running badge, drawn after the pill
// in muted text and read after the text. It shows only for StatusRunning.
func (b *BadgeWidget) SetDetail(s string) *BadgeWidget {
	b.change(func() { b.detail = s })
	return b
}

// Detail returns the detail SetDetail set.
func (b *BadgeWidget) Detail() string { mu.Lock(); defer mu.Unlock(); return b.detail }

func (b *BadgeWidget) build(c *ui.Context) ui.Element {
	return badgePill(c, read(&b.core, func() badgeLook {
		l := badgeLook{status: b.status, text: b.text, disabled: b.disabled}
		if b.status == StatusRunning {
			l.detail = b.detail
		}
		return l
	}), nil)
}

// badgeLook is what a badge shows: its status and text, and the detail after
// the pill, "" for none.
type badgeLook struct {
	status       Status
	text, detail string
	disabled     bool
}

// name is what assistive technology reads: the text, then the detail.
func (b badgeLook) name() string {
	if b.detail != "" {
		return b.text + ", " + b.detail
	}
	return b.text
}

// badgePill makes the badge of what of returns: a pill of its text, with a dot
// before it when its status is StatusRunning, and its detail after it. A grid's
// badge cells make it too, with chosen, which reports whether the row is chosen:
// the detail then takes the selection's text, which reads where TextMuted may
// not. The status roles of the skin's Badge look resolve to the badge's status.
func badgePill(c *ui.Context, of func() badgeLook, chosen func() bool) ui.Element {
	t := c.Theme()
	win := windowOf(c)
	scale := func() float32 { return c.Preferences().TextScale } // ui makes an unset one 1
	running := func() bool { return of().status == StatusRunning }
	// The badge is read as one text, its name. It never grows: an HExpand widens
	// the row, not the pill.
	row := ui.Row().Style(style.Align(style.Center), style.Gap(t.Space(1.5)), style.Shrink(0)).Role(ui.RoleText)
	row.Label(func() string { return of().name() })
	return row.Children(func() {
		pill := ui.Row()
		pill.Style(style.Dynamic(func() style.Attr {
			win.skin.Get()
			t, b, scale := c.Theme(), of(), scale()
			fill, fg, _, _ := statusColorsOf(t, b.status)
			h := 20 * scale
			attrs := []style.Attr{style.Align(style.Center), style.Height(h), style.Padding(0, t.Space(2)), style.Radius(h / 2),
				style.Background(fill), style.TextColor(fg), style.FontSize(12 * scale), style.FontWeight(style.Semibold),
				style.Shrink(0), style.Gap(t.Space(1.5))}
			// The skin's Badge look styles the pill, not the row with the detail.
			if look := lookOf(skinhook.KindBadge); look != nil {
				hc := c.Preferences().HighContrast
				mu.Lock()
				defer mu.Unlock()
				outer := styling
				styling = b.status
				defer func() { styling = outer }()
				state := func(hover, pressed bool) []style.Attr {
					p := look.effective(t.Dark, hover, false, false, pressed, b.disabled)
					return p.attrs(t, hc, ownEdges{radius: [4]float32{h / 2, h / 2, h / 2, h / 2}})
				}
				attrs = append(attrs, state(false, false)...)
				attrs = append(attrs, style.Hover(state(true, false)...), style.Pressed(state(true, true)...))
			}
			return style.Of(attrs...)
		})).Children(func() {
			ui.Show(running, func() {
				ui.Box().Style(style.Shrink(0), style.Dynamic(func() style.Attr {
					win.skin.Get()
					_, _, _, base := statusColorsOf(c.Theme(), of().status)
					d := 6 * scale()
					return style.Of(style.Size(d), style.Radius(d/2), style.Background(base))
				}))
			})
			ui.Text(func() string { return of().text }).Style(style.SingleLine(true))
		})
		ui.Show(func() bool { return of().detail != "" }, func() {
			ui.Text(func() string { return of().detail }).Style(style.SingleLine(true), style.Dynamic(func() style.Attr {
				size := style.FontSize(12 * scale())
				if chosen != nil && chosen() {
					return size
				}
				return style.Of(size, style.TextColor(style.Palette.TextMuted))
			}))
		})
	})
}
