package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// Option is a choice of a group or a combo: Value is what the program
// reads, Text what the user sees.
type Option struct{ Value, Text string }

// ButtonWidget is a push button.
type ButtonWidget struct {
	common[ButtonWidget]
	text    string
	icon    *ui.SVG
	png     *ui.Bitmap // SetIconPNG's, drawn in its own colors
	look    lookKind
	onClick func()
}

// Button makes a button showing text.
func Button(text string) *ButtonWidget {
	b := &ButtonWidget{text: text}
	b.init(b)
	b.lookAs(skinhook.KindButton)
	b.control, b.names = true, true
	return b
}

func (b *ButtonWidget) OnClick(fn func()) *ButtonWidget {
	b.change(func() { b.onClick = fn })
	return b
}
func (b *ButtonWidget) SetText(s string) *ButtonWidget { b.change(func() { b.text = s }); return b }

// SetIcon shows an icon before the text, in the color of the text; nil
// removes it. It replaces a PNG icon.
func (b *ButtonWidget) SetIcon(s *ui.SVG) *ButtonWidget {
	b.change(func() { b.icon, b.png = s, nil })
	return b
}

// SetIconPNG shows the image in data (PNG, see PictureBox) before the
// text, in its own colors, as MenuItem.IconPNG does: as high as the text, as
// an SVG icon. Give it 32 by 32 pixels to stay sharp on a 2× display. nil, or
// bytes that are no image, remove it (the tooltip still names a button with
// no text). It replaces an SVG icon.
func (b *ButtonWidget) SetIconPNG(data []byte) *ButtonWidget {
	bmp := decodeImage(data) // outside mu: decoding takes a while
	b.change(func() { b.png, b.icon, bitmapIcon = bmp, nil, drawBitmapIcon })
	return b
}

// bitmapIcon draws a bitmap icon, side DIPs high, set by SetIconPNG: an app
// that gives none does not link the drawing of images. Under mu.
var bitmapIcon func(bmp *ui.Bitmap, side func() float32)

func drawBitmapIcon(bmp *ui.Bitmap, side func() float32) {
	w, h := bmp.Size()
	// As wide as its aspect makes it: an image's width of Auto stays its own.
	// In the middle of the text's line, which is higher, as an SVG icon is.
	ui.Image(bmp).Style(style.AlignSelf(style.Center), style.Height(side), style.Width(func() float32 { return side() * float32(w) / float32(max(h, 1)) }))
}

// Suggested draws the button as the main action, gota's suggested-action
// and tw's: the accent for its background, with the accent's text, and the
// accent's hover and pressed roles. Its border is in the fill, in each state,
// where the plain button's is gray (under High Contrast it keeps the strong
// outline). It is the button's own style, which wins over applied ones, a
// border color included; a Border given after it wins over its border in
// every state. It replaces a Destructive given before.
func (b *ButtonWidget) Suggested() *ButtonWidget {
	return b.own(b.look.to(suggestedLook, suggestedStyle))
}

// suggestedStyle is the look of Suggested, of buttons and tool buttons.
func suggestedStyle(s Style) Style {
	return filledStyle(s, RoleAccent, RoleAccentHover, RoleAccentPressed)
}

// Destructive draws the button as an action that destroys, as Delete,
// gota's destructive-action and tw's: the danger color for its background
// (darkened where the accent's text would be under 4.5:1 on it, as in the
// dark theme), with the accent's text, darker by 8% when hovered and 16%
// pressed. Its border is in the fill, as Suggested's is. It is the button's
// own style. It replaces a Suggested given before.
func (b *ButtonWidget) Destructive() *ButtonWidget {
	return b.own(b.look.to(destructiveLook, destructiveStyle))
}

// destructiveStyle is the look of Destructive, of buttons and tool buttons.
func destructiveStyle(s Style) Style {
	return filledStyle(s, Color{role: roleDestructive, ok: true},
		Color{role: roleDestructiveHover, ok: true}, Color{role: roleDestructivePressed, ok: true})
}

// filledStyle gives s a look filled with rest, hover and pressed, in the
// accent's text, and a border in the fill. The border is set once, at rest:
// it follows the background of each state, and a border an app sets later
// replaces it in all of them.
func filledStyle(s Style, rest, hover, pressed Color) Style {
	s = s.Background(rest).BorderColor(fillBorder).TextColor(RoleAccentText)
	s = withMerged(s, vHover, NewStyle().Background(hover))
	return withMerged(s, vPressed, NewStyle().Background(pressed))
}

// lookKind is the last look a button was given: Suggested or Destructive.
type lookKind uint8

const (
	plainLook lookKind = iota
	suggestedLook
	destructiveLook
)

// lookHoverProps is what each look sets in its hover and pressed variants.
var lookHoverProps = [...]prop{suggestedLook: pBackground, destructiveLook: pBackground}

// to returns the own style function giving look l, which style draws, in
// place of *k: it takes out the hover and pressed properties the look before
// set, so the last look wins whole, and keeps the rest of the hover and
// pressed looks. It runs under mu, in own. style is passed, not looked up, so
// that an app links only the looks it uses.
func (k *lookKind) to(l lookKind, style func(Style) Style) func(Style) Style {
	return func(s Style) Style {
		if bits := lookHoverProps[*k]; bits != 0 {
			for _, v := range [...]variant{vHover, vPressed} {
				if old := s.v[v]; old != nil {
					w := *old
					w.set &^= bits
					s.v[v] = &w
				}
			}
		}
		*k = l
		return style(s)
	}
}

// withMerged sets variant k of s to v over the one s has, so a hover or
// pressed look set before is kept where v sets nothing.
func withMerged(s Style, k variant, v Style) Style {
	if old := s.v[k]; old != nil {
		v = old.Merge(v)
	}
	return s.with(k, v)
}

// face is what a button shows: its text and its icon.
type face struct {
	label string
	at    int // the character to underline (mnemonicFace), -1 for none
	svg   *ui.SVG
	png   *ui.Bitmap
}

func (b *ButtonWidget) build(c *ui.Context) ui.Element {
	e := ui.Button("")
	e.Label(read(&b.core, func() string {
		label, _, _ := parseMnemonic(b.text)
		return b.nameOf(label)
	}))
	registerMnemonic(read(&b.core, func() rune {
		if b.onClick == nil || b.icon != nil || b.png != nil {
			return 0
		}
		_, key, _ := parseMnemonic(b.text)
		return key
	}), e, false, b.onClicked)
	e.Children(func() {
		shown := read(&b.core, func() face { return face{b.text, -1, b.icon, b.png} })
		ui.DynamicOn(func() face {
			f := shown()
			f.label, f.at = mnemonicFace(c, f.label)
			return f
		}, func(f face) { b.drawFace(c, f, false, nil) })
	})
	e.Style(style.Dynamic(func() style.Attr {
		tk, _ := skinOf(c)
		t := c.Theme()
		line := skinRole(roleButtonBorder, t)
		if tk != nil && c.Preferences().HighContrast {
			line = line.Mix(t.Resolve(t.Text), 0.45) // as ui makes the theme's borders stronger
		}
		return style.BorderColor(line)
	}))
	return e.OnClick(b.onClicked)
}

// nameOf names a control that shows text: what SetAccessibleName gave, the
// text, or the tooltip of one with no text, so that assistive technology and
// a Tester find an icon-only button by name. Under mu.
func (b *core) nameOf(text string) string {
	switch {
	case b.accName != "":
		return b.accName
	case text != "":
		return text
	}
	return b.tooltip
}

// drawFace shows f in a button: its icon, SVG or bitmap, and its text.
// center centers the icon and the text across, as a tool button does. side,
// unless nil, is the height of the icon, as a skin's tool strip gives it.
func (b *core) drawFace(c *ui.Context, f face, center bool, side func() float32) {
	if f.svg == nil && f.png == nil {
		look := style.Of(style.NoWrap(true), style.MaxLines(1))
		switch {
		case f.at >= 0:
			ui.Spans(mnemonicSpans(f.label, f.at)).BaseStyle(look)
		case f.label != "":
			ui.Text(f.label).BaseStyle(look)
		}
		return
	}
	row := ui.Row().Style(style.Gap(func() float32 { return c.Theme().Space(1.5) }))
	if !center {
		row.Style(style.Align(style.Stretch))
	}
	row.Children(func() {
		if f.svg != nil {
			icon := ui.Icon(f.svg)
			if side != nil {
				icon.Style(style.FontSize(side)) // an icon is as high as its font size, as wide as its aspect makes it
			}
		} else {
			if side == nil {
				side = func() float32 {
					size := c.Theme().FontSize
					return read(b, func() float32 { return b.textSize(size) })()
				}
			}
			mu.Lock()
			draw := bitmapIcon
			mu.Unlock()
			draw(f.png, side)
		}
		if f.label != "" {
			ui.Text(f.label)
		}
	})
}

// textSize returns the size of the control's text at rest, in DIPs, base
// being the theme's. Under mu.
func (b *core) textSize(base float32) float32 {
	for _, s := range [...]*Style{&b.style, b.lookStyle()} {
		if s == nil || s.set&pFontSize == 0 {
			continue
		}
		if s.fontSize > 0 {
			return s.fontSize
		}
		return base * sizeScale[min(int(s.textSize), len(sizeScale)-1)]
	}
	return base
}

// onClicked is ui's OnClick callback: it runs the OnClick of the moment.
func (b *ButtonWidget) onClicked() {
	mu.Lock()
	h := b.onClick
	mu.Unlock()
	if h != nil {
		Post(h)
	}
}
