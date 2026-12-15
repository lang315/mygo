package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Align places a widget across its box: horizontally in a VBox,
// vertically in an HBox. The zero value keeps the box's default.
type Align uint8

const (
	Start Align = iota + 1
	Center
	End
	Fill
)

func (a Align) ui() style.Alignment {
	switch a {
	case Center:
		return style.Center
	case End:
		return style.End
	case Fill:
		return style.Stretch
	}
	return style.Start
}

// Size is a text size, relative to the theme's: gota's text-xs to text-3xl.
type Size uint8

const (
	Base Size = iota
	XS
	SM
	LG
	XL
	XXL
	XXXL
)

var sizeScale = [...]float32{Base: 1, XS: 0.75, SM: 0.875, LG: 1.125, XL: 1.25, XXL: 1.5, XXXL: 1.875}

// layout places a control in its box: across the box, and growing along
// it. A Style sets it (Style.Align…); its base style's counts, as the box's
// axis decides what applies.
type layout struct {
	align, valign    Align
	hexpand, vexpand bool
}

// attrs returns the attributes placing a control in a box laid out along d.
func (l *layout) attrs(d direction) []style.Attr {
	across, grow := l.align, l.vexpand
	if d == horizontal {
		across, grow = l.valign, l.hexpand
	}
	var out []style.Attr
	if across != 0 {
		out = append(out, style.AlignSelf(across.ui()))
	}
	if grow {
		out = append(out, style.Grow(1))
	}
	return out
}

// borderColorFor returns the border color p sets and whether it sets one:
// fillBorder is the background p sets, and nothing under High Contrast.
func (p *props) borderColorFor(t *ui.Theme, highContrast bool) (style.Color, bool) {
	if p.set&pBorderColor == 0 {
		return style.Color{}, false
	}
	if p.borderColor.role != roleFill {
		return p.borderColor.resolve(t), true
	}
	if p.set&pBackground == 0 || highContrast {
		return style.Color{}, false
	}
	return p.background.resolve(t), true
}

// ownEdges are the border widths and the corner radii a control's element has of
// its own, which a style that sets one side or corner keeps for the others:
// style.BorderWidth and style.Radius set all four.
type ownEdges struct{ border, radius [4]float32 }

// attrs returns what p sets as style attributes, for the theme t, over an
// element whose own edges are own.
func (p *props) attrs(t *ui.Theme, highContrast bool, own ownEdges) []style.Attr {
	var out []style.Attr
	add := func(a ...style.Attr) { out = append(out, a...) }
	space := func(v float32) float32 { return t.Space(v) }
	if p.padSet != 0 {
		pads := [4]func(float32) style.Attr{
			func(v float32) style.Attr { return style.PaddingTop(v) },
			func(v float32) style.Attr { return style.PaddingRight(v) },
			func(v float32) style.Attr { return style.PaddingBottom(v) },
			func(v float32) style.Attr { return style.PaddingLeft(v) },
		}
		for i := range 4 {
			if p.padSet&(1<<i) != 0 {
				add(pads[i](space(p.pad[i])))
			}
		}
	}
	if p.marginSet != 0 {
		margins := [4]func(float32) style.Attr{
			func(v float32) style.Attr { return style.MarginTop(v) },
			func(v float32) style.Attr { return style.MarginRight(v) },
			func(v float32) style.Attr { return style.MarginBottom(v) },
			func(v float32) style.Attr { return style.MarginLeft(v) },
		}
		for i := range 4 {
			if p.marginSet&(1<<i) != 0 {
				add(margins[i](space(p.margin[i])))
			}
		}
	}
	if p.radiusSet != 0 {
		r := own.radius
		for i := range 4 {
			if p.radiusSet&(1<<i) != 0 {
				r[i] = space(p.radius[i])
			}
		}
		add(style.Radius(r[0], r[1], r[2], r[3]))
	}
	bc, bcSet := p.borderColorFor(t, highContrast)
	if p.borderSet != 0 {
		b := own.border
		for i := range 4 {
			if p.borderSet&(1<<i) != 0 {
				b[i] = p.border[i]
			}
		}
		add(style.BorderWidth(b[0], b[1], b[2], b[3]))
		// A border the control had keeps its color unless the style sets one.
		if !bcSet && own.border == ([4]float32{}) {
			bc, bcSet = t.Resolve(t.Border), true
		}
	}
	if bcSet {
		add(style.BorderColor(bc))
	}
	s := p.set
	if s&pBorderStyle != 0 {
		add(style.BorderStyle(p.borderStyle))
	}
	if s&pWidth != 0 {
		// A width of its own is the control's size where there is room, and
		// no more than the room: wider than its container it would paint
		// outside the card it is in. The smaller maximum applies, so a
		// MaxWidth of the style takes the cap's place instead of meeting it.
		add(style.Width(style.Px(p.width)))
		if s&pMaxWidth == 0 {
			add(style.MaxWidth(style.Percent(100)))
		}
	}
	if s&pHeight != 0 {
		add(style.Height(style.Px(p.height)))
	}
	if s&pMinWidth != 0 {
		add(style.MinWidth(style.Px(p.minW)))
	}
	if s&pMaxWidth != 0 {
		add(style.MaxWidth(style.Px(p.maxW)))
	}
	if s&pMinHeight != 0 {
		add(style.MinHeight(style.Px(p.minH)))
	}
	if s&pMaxHeight != 0 {
		add(style.MaxHeight(style.Px(p.maxH)))
	}
	if s&pOpacity != 0 {
		add(style.Opacity(p.opacity))
	}
	if s&pCursor != 0 {
		add(style.Cursor(p.cursor))
	}
	if s&pBlur != 0 && p.blur > 0 {
		add(style.Blur(p.blur))
	}
	if s&pShadows != 0 {
		sh := make([]style.BoxShadow, len(p.shadows))
		for i, x := range p.shadows {
			sh[i] = style.BoxShadow{X: x.x, Y: x.y, Blur: x.blur, Spread: x.spread, Color: x.c.resolve(t), Inset: x.inset}
		}
		add(style.Shadow(sh))
	}
	if s&pBackground != 0 {
		add(style.Background(p.background.resolve(t)))
	}
	if s&pGradient != 0 {
		add(p.gradient.fill(p.gradient.from.resolve(t), p.gradient.to.resolve(t), p.gradient.angle))
	}
	if s&pFontSize != 0 {
		size := p.fontSize
		if size == 0 {
			z := p.textSize
			if int(z) >= len(sizeScale) {
				z = Base
			}
			size = t.FontSize * sizeScale[z]
		}
		add(style.FontSize(size))
	}
	if s&pFontWeight != 0 {
		add(style.FontWeight(style.Weight(p.weight)))
	}
	if s&pItalic != 0 {
		add(style.Italic(true))
	}
	if s&pMono != 0 {
		add(style.Font("monospace"))
	}
	if s&pTruncate != 0 {
		add(style.SingleLine(true), style.Ellipsis("…"))
	}
	if s&pTextColor != 0 {
		add(style.TextColor(p.text.resolve(t)))
	}
	if p.transition > 0 {
		add(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: p.transition}, Colors: true}))
	}
	return out
}

// shows reports whether a style of the control, or the skin's look of it, has
// the variant k. Under mu.
func (b *core) shows(k variant) bool {
	look := b.lookStyle()
	return look != nil && look.v[k] != nil || b.style.v[k] != nil
}

// styleAttrs returns the control's look, its skin's under its own styles,
// as attributes: the state at rest, and one for each state ui resolves as it
// paints, which carries all the control shows in that state: a background the
// control sets at rest wins over the builder's own hover, and a variant setting
// one side of a border has the others of the control's own. Under mu.
//
// ui merges its states in the order Hover, Pressed, Focused, Disabled, Checked,
// which is not effective's (Hover, Selected, Focused, Pressed, Disabled). So
// Focused and Selected are no states of ui here: focused and the widget's
// selected say whether they hold, and those ui resolves go over them.
func (b *core) styleAttrs(t *ui.Theme, highContrast bool, e ownEdges, focused bool) style.Attr {
	look := b.lookStyle()
	if look == nil && !b.styled {
		return style.Attr{}
	}
	outer := styling
	styling = b.status // the status roles resolve to the control's own
	defer func() { styling = outer }()
	var own *Style
	if b.styled {
		own = &b.style
	}
	return stateAttrs(t, highContrast, look, own, e, looked{selected: b.selected != nil && b.selected(), focused: focused})
}

// looked is how what a look styles stands, beside the states ui resolves: a
// part of a control that is disabled with it, and no element of ui's that is,
// shows its Disabled variant by disabled.
type looked struct{ selected, focused, disabled bool }

// stateAttrs returns look under own, either nil for none, as attributes: the
// state at rest, and one for each state ui resolves as it paints.
func stateAttrs(t *ui.Theme, highContrast bool, look, own *Style, e ownEdges, l looked) style.Attr {
	if look == nil && own == nil {
		return style.Attr{}
	}
	state := func(hover, pressed, disabled bool) []style.Attr {
		var p props
		if look != nil {
			p = look.effective(t.Dark, hover, l.selected, l.focused, pressed, disabled)
		}
		if own != nil {
			over := own.effective(t.Dark, hover, l.selected, l.focused, pressed, disabled)
			p.over(&over)
		}
		return p.attrs(t, highContrast, e)
	}
	out := append(state(false, false, l.disabled),
		style.Hover(state(true, false, l.disabled)...), style.Pressed(state(true, true, l.disabled)...))
	if look != nil && look.v[vDisabled] != nil || own != nil && own.v[vDisabled] != nil {
		out = append(out, style.Disabled(state(false, false, true)...))
	}
	return style.Of(out...)
}

// own runs fn on the control's own style, which applies over its Apply
// styles, as an inline style over classes.
func (c *common[W]) own(fn func(s Style) Style) *W {
	c.change(func() { c.ownStyle = fn(c.ownStyle); c.restyle() })
	return c.self
}

// Apply styles the control with styles, in order: a later one wins, and
// the control's own methods (Padding, Bold, …) win over them all. Apply
// replaces the styles given before; Apply() removes them.
func (c *common[W]) Apply(styles ...Style) *W {
	cp := append([]Style(nil), styles...)
	c.change(func() { c.applied = cp; c.restyle() })
	return c.self
}

// Padding sets the room inside the widget's edges on every side, in theme
// units (4 DIPs): gota's p-2 is Padding(2).
func (c *common[W]) Padding(n float32) *W { return c.own(func(s Style) Style { return s.Padding(n) }) }
func (c *common[W]) PaddingX(n float32) *W {
	return c.own(func(s Style) Style { return s.PaddingX(n) })
}
func (c *common[W]) PaddingY(n float32) *W {
	return c.own(func(s Style) Style { return s.PaddingY(n) })
}
func (c *common[W]) PaddingTop(n float32) *W {
	return c.own(func(s Style) Style { return s.PaddingTop(n) })
}
func (c *common[W]) PaddingRight(n float32) *W {
	return c.own(func(s Style) Style { return s.PaddingRight(n) })
}
func (c *common[W]) PaddingBottom(n float32) *W {
	return c.own(func(s Style) Style { return s.PaddingBottom(n) })
}
func (c *common[W]) PaddingLeft(n float32) *W {
	return c.own(func(s Style) Style { return s.PaddingLeft(n) })
}

// Margin sets the room around the widget on every side, in theme units:
// gota's mt-3 is MarginTop(3).
func (c *common[W]) Margin(n float32) *W { return c.own(func(s Style) Style { return s.Margin(n) }) }
func (c *common[W]) MarginX(n float32) *W {
	return c.own(func(s Style) Style { return s.MarginX(n) })
}
func (c *common[W]) MarginY(n float32) *W {
	return c.own(func(s Style) Style { return s.MarginY(n) })
}
func (c *common[W]) MarginTop(n float32) *W {
	return c.own(func(s Style) Style { return s.MarginTop(n) })
}
func (c *common[W]) MarginRight(n float32) *W {
	return c.own(func(s Style) Style { return s.MarginRight(n) })
}
func (c *common[W]) MarginBottom(n float32) *W {
	return c.own(func(s Style) Style { return s.MarginBottom(n) })
}
func (c *common[W]) MarginLeft(n float32) *W {
	return c.own(func(s Style) Style { return s.MarginLeft(n) })
}

// Align places the widget horizontally in a VBox: gota's halign-start is
// Align(Start).
func (c *common[W]) Align(a Align) *W { return c.own(func(s Style) Style { return s.Align(a) }) }

// VAlign places the widget vertically in an HBox.
func (c *common[W]) VAlign(a Align) *W { return c.own(func(s Style) Style { return s.VAlign(a) }) }

// HExpand gives the widget the free width of its HBox.
func (c *common[W]) HExpand() *W { return c.own(func(s Style) Style { return s.HExpand() }) }

// VExpand gives the widget the free height of its VBox.
func (c *common[W]) VExpand() *W { return c.own(func(s Style) Style { return s.VExpand() }) }

// Expand is HExpand and VExpand.
func (c *common[W]) Expand() *W {
	return c.own(func(s Style) Style { return s.HExpand().VExpand() })
}

// TextSize sets the size of the text: gota's text-xl is TextSize(XL).
func (c *common[W]) TextSize(z Size) *W { return c.own(func(s Style) Style { return s.TextSize(z) }) }
func (c *common[W]) Bold() *W           { return c.own(func(s Style) Style { return s.Bold() }) }
func (c *common[W]) Italic() *W         { return c.own(func(s Style) Style { return s.Italic() }) }

// Mono draws the text in the system's monospace font.
func (c *common[W]) Mono() *W { return c.own(func(s Style) Style { return s.Mono() }) }

// Muted draws the text in the theme's color for secondary text.
func (c *common[W]) Muted() *W {
	return c.own(func(s Style) Style { return s.TextColor(RoleTextMuted) })
}

func (c *common[W]) TextColor(col style.Color) *W {
	return c.own(func(s Style) Style { return s.TextColor(Fixed(col)) })
}
func (c *common[W]) Background(col style.Color) *W {
	return c.own(func(s Style) Style { return s.Background(Fixed(col)) })
}

// Border outlines the widget, width DIPs wide.
func (c *common[W]) Border(width float32, col style.Color) *W {
	return c.own(func(s Style) Style { return s.BorderWidth(width).BorderColor(Fixed(col)) })
}

// Radius rounds the widget's corners by n theme units.
func (c *common[W]) Radius(n float32) *W { return c.own(func(s Style) Style { return s.Radius(n) }) }

// SetSize sets the widget's width and height in DIPs. A 0 leaves that
// dimension as it was: the natural size if it was never set, and there is
// no way back to it once it is. A width is the size where the container has
// the room, and no more than the room (a combo of 400 in a card of 350 is
// 350 wide); a MaxWidth overrides that cap, set before or after SetSize
// (tw's max-w-none lifts it). In a Fields or Grid cell it is the cell's room;
// in an HBox it is the box's width, not what the siblings leave, so a label
// and a control that must fit side by side go in Fields.
func (c *common[W]) SetSize(w, h float32) *W {
	return c.own(func(s Style) Style {
		if w > 0 {
			s = s.Width(w)
		}
		if h > 0 {
			s = s.Height(h)
		}
		return s
	})
}
