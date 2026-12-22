package widget

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SuperTip is a rich tooltip, as DevExpress's SuperToolTip: a bold title,
// a body with an image at its start, and a footer under a separator. Each
// part may be left empty.
type SuperTip struct {
	Title  string
	Body   string
	Image  *ui.Bitmap
	Footer string
}

// superTipWidth is how wide a SuperTip grows, in DIPs, before its text
// wraps.
const superTipWidth = 320

// superTipState is a control's SuperTip, with what assistive technology
// reads of it. Under mu.
type superTipState struct {
	SuperTip
	said string // Title, Body and Footer joined, the control's description
}

// SetSuperTip shows t while the pointer rests on the widget, in place of
// SetTooltip's text; a zero SuperTip removes it, and the text comes back.
// Assistive technology reads its title, body and footer as the widget's
// description.
func (c *common[W]) SetSuperTip(t SuperTip) *W { c.change(func() { c.setSuperTip(t) }); return c.self }

// setSuperTip is SetSuperTip, out of the generic methods so that each
// widget type does not carry it. Under mu.
func (b *core) setSuperTip(t SuperTip) {
	if t == (SuperTip{}) {
		b.superTip, b.buildTip = nil, nil
		return
	}
	b.superTip = &superTipState{SuperTip: t, said: joinSaid(t.Title, t.Body, t.Footer)}
	b.buildTip = buildSuperTip
}

// buildSuperTip gives e, the element of b, the look of its SuperTip: the tip
// shows where a text tooltip shows (ui.TooltipBase), with the text of the
// widget's tooltip (tip) as its description. While the widget has an error,
// the tip shows the error alone, in a text tooltip's look; once the SuperTip
// is removed, the text tooltip's. The tip follows the widget as it shows.
func buildSuperTip(c *ui.Context, b *core, e ui.Element) {
	ui.TooltipBase(e, read(b, func() string {
		if s := b.tip(); s != "" || b.superTip == nil || b.superTip.Image == nil {
			return s
		}
		// shortcut: ui shows no tip without text, so an image alone is
		// described by a zero-width space; give ui a tip of content alone to
		// drop it.
		return "\u200b"
	}), func(tip ui.Element) {
		type view struct {
			s      SuperTip
			on     bool
			errMsg string
			text   string
		}
		get := read(b, func() view {
			v := view{on: b.superTip != nil, errMsg: b.errMsg, text: b.tip()}
			if v.on {
				v.s = b.superTip.SuperTip
			}
			return v
		})
		if !get().on {
			return // the theme's tip of the text
		}
		tip.Style(style.Dynamic(func() style.Attr {
			t, v := c.Theme(), get()
			if !v.on || v.errMsg != "" {
				// As ui draws a text tip.
				return style.Of(style.MaxWidth(320), style.Padding(4, 8), style.Radius(5),
					style.Background(style.Palette.Inverse), style.TextColor(style.Palette.InverseText),
					style.FontSize(t.FontSize-1), style.Shadow(style.BoxShadow{Y: 2, Blur: 8, Color: style.RGBA(0, 0, 0, 0.2)}))
			}
			return style.Of(style.MaxWidth(superTipWidth), style.Padding(t.Space(2)), style.Radius(t.Space(1.25)),
				style.Background(RoleInverse.resolve(t)), style.TextColor(RoleInverseText.resolve(t)), style.FontSize(t.FontSize-1),
				style.Shadow(style.BoxShadow{Y: 2, Blur: 8, Color: style.RGBA(0, 0, 0, 0.2)}))
		}))
		ui.Dynamic(func() {
			v := get()
			switch {
			case !v.on:
				ui.Text(v.text)
			case v.errMsg != "":
				ui.Text(v.errMsg)
			default:
				tipParts(c, v.s)
			}
		})
	})
}

// tipParts builds the parts of a SuperTip, as DevExpress draws a
// SuperToolTip: a bold title, the body with the image at its start, and a
// separator over the footer.
func tipParts(c *ui.Context, s SuperTip) {
	ui.Column().Style(style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(1.5)) })).Children(func() {
		if s.Title != "" {
			ui.Text(s.Title).Style(style.FontWeight(style.Bold))
		}
		if s.Body != "" || s.Image != nil {
			ui.Row().Style(style.Align(style.Start), style.Dynamic(func() style.Attr { return style.Gap(c.Theme().Space(2)) })).Children(func() {
				if s.Image != nil {
					ui.Image(s.Image)
				}
				if s.Body != "" {
					ui.Text(s.Body).Style(style.Shrink(1))
				}
			})
		}
		if s.Footer != "" {
			if s.Title != "" || s.Body != "" || s.Image != nil {
				ui.Box().Style(style.Height(1), style.AlignSelf(style.Stretch), style.Dynamic(func() style.Attr {
					t := c.Theme()
					return style.Background(RoleInverseText.resolve(t).Mix(RoleInverse.resolve(t), 0.6))
				}))
			}
			ui.Text(s.Footer)
		}
	})
}

// joinSaid joins the parts that are not empty into one description: a part
// that ends a sentence takes a space after it, others ". ", as a Fields
// row's description joins its tooltip.
func joinSaid(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if s := b.String(); s != "" {
			if last, _ := utf8.DecodeLastRuneInString(s); strings.ContainsRune(".!?…:", last) {
				b.WriteString(" ")
			} else {
				b.WriteString(". ")
			}
		}
		b.WriteString(p)
	}
	return b.String()
}
