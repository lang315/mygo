package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// ToolStripWidget is a row of tools, for the top of a form (Form.ToolStrip):
// ToolButtons, Separators, Springs, ComboBoxes and DropDownButtons. It is
// ui.Toolbar underneath: its buttons take no face of their own until hovered,
// it is one stop of Tab with the arrow keys moving among its items, and what
// does not fit its width goes, from the last item, into a menu at its end,
// where choosing an item does what clicking it does: a ComboBox goes there
// under its chosen text, and a DropDownButton under its own, and choosing
// either opens its menu. ToolStrip adds no overflow of its own.
type ToolStripWidget struct {
	common[ToolStripWidget]
	items []Control
}

// ToolStrip makes a tool bar of items.
func ToolStrip(items ...Control) *ToolStripWidget {
	s := &ToolStripWidget{items: items}
	s.init(s)
	s.lookAs(skinhook.KindToolStrip)
	return s
}

// Add adds items after the others.
func (s *ToolStripWidget) Add(items ...Control) *ToolStripWidget {
	s.change(func() { s.items = append(s.items, items...) })
	return s
}

func (s *ToolStripWidget) build(c *ui.Context) ui.Element {
	items := read(&s.core, func() []Control { return slices.Clone(s.items) })
	bar := ui.Toolbar(func() {
		ui.For(items, func(w Control) Control { return w }, func(w Control) {
			_, sep := w.(*SeparatorWidget)
			renderCell(w, horizontal, nil, func(e ui.Element) {
				// Its overflow may hide it (window.giveFocus). shortcut: the mark
				// stays if the control moves out of the strip in this window
				// while its place lives; a strip that clears it then would tell.
				mu.Lock()
				if p := w.base().views[c]; p != nil {
					p.stripped = true
				}
				mu.Unlock()
				if !sep {
					return
				}
				e.Style(style.Dynamic(func() style.Attr {
					// Across a separator, ToolbarGap + ToolbarGroupGap from control to
					// control, its line of 1 in the middle.
					if tk, scale := skinOf(c); tk != nil {
						return style.MarginX(((tk.ToolbarGroupGap-tk.ToolbarGap)*scale - 1) / 2)
					}
					return style.Attr{}
				}))
			})
		})
	})
	bar.ToolbarWraps(true) // as the fork's strip, a FocusGroup
	// Its controls as high as the highest, as the fork's strip drew them.
	return bar.Style(style.Align(style.Stretch), style.Dynamic(func() style.Attr {
		tk, scale := skinOf(c)
		if tk == nil {
			return style.Attr{}
		}
		t := c.Theme()
		line := tk.BorderStrong
		if c.Preferences().HighContrast {
			line = line.Mix(tk.Text, 0.45)
		}
		return style.Of(style.Background(tk.Chrome), style.Padding(tk.ToolbarPadTop*scale, t.Space(1), tk.ToolbarPadBottom*scale, t.Space(1)),
			style.Gap(tk.ToolbarGap*scale), style.BorderWidth(0, 0, 1, 0), style.BorderColor(line))
	}))
}

// ToolButtonWidget is a button of a tool strip: an icon, text, or both,
// and a tooltip (SetTooltip). SetToggle makes it a toggle, which keeps
// being checked or not.
type ToolButtonWidget struct {
	common[ToolButtonWidget]
	text     string
	icon     *ui.SVG
	png      *ui.Bitmap // SetIconPNG's, drawn in its own colors
	look     lookKind
	toggle   bool
	on       mirror[bool]
	onClick  func()
	onChange func()
	// destructive is Destructive's, for the overflow menu.
	destructive bool
	// large is set by a ribbon that draws it large (toolLarge).
	large bool
}

// ToolButton makes a tool button showing text; "" with SetIcon is an
// icon-only button, which SetTooltip names.
func ToolButton(text string) *ToolButtonWidget {
	b := &ToolButtonWidget{text: text}
	b.init(b)
	b.control = true // as high as a Button
	b.lookAs(skinhook.KindToolButton)
	b.selected = func() bool { return b.toggle && b.on.value }
	return b
}

// SetText changes the text.
func (b *ToolButtonWidget) SetText(s string) *ToolButtonWidget {
	b.change(func() { b.text = s })
	return b
}

// SetIcon shows an icon before the text, in the color of the text; nil
// removes it. It replaces a PNG icon.
func (b *ToolButtonWidget) SetIcon(icon *ui.SVG) *ToolButtonWidget {
	b.change(func() { b.icon, b.png = icon, nil })
	return b
}

// SetIconPNG shows the image in data before the text, in its own colors, as
// Button's SetIconPNG does; nil, or bytes that are no image, remove it (the
// tooltip still names a button with no text). It replaces an SVG icon.
func (b *ToolButtonWidget) SetIconPNG(data []byte) *ToolButtonWidget {
	bmp := decodeImage(data) // outside mu: decoding takes a while
	b.change(func() { b.png, b.icon, bitmapIcon = bmp, nil, drawBitmapIcon })
	return b
}

// Suggested draws the button as the main action, as Button's Suggested
// does: the accent for its background, with the accent's text, and the
// accent's hover and pressed roles. It is the button's own style, which
// wins over applied ones. A tool button draws no border of its own, so
// there is no ring to hide. In the overflow menu it is a normal item: menus
// have no suggested role. It replaces a Destructive given before.
func (b *ToolButtonWidget) Suggested() *ToolButtonWidget {
	b.change(func() { b.destructive = false })
	return b.own(b.look.to(suggestedLook, suggestedStyle))
}

// Destructive draws the button as an action that destroys, as Button's
// Destructive does: the danger color for its background (darkened where the
// accent's text would be under 4.5:1 on it), with the accent's text, darker
// by 8% when hovered and 16% pressed. It is the button's own style. In the
// overflow menu it is a destructive item (MenuItem.Destructive), which only
// Windows 11 and the web draw apart. It replaces a Suggested given before.
func (b *ToolButtonWidget) Destructive() *ToolButtonWidget {
	b.change(func() { b.destructive = true })
	return b.own(b.look.to(destructiveLook, destructiveStyle))
}

// SetToggle makes the button a toggle: a click checks it or unchecks it,
// and OnChange runs.
func (b *ToolButtonWidget) SetToggle(on bool) *ToolButtonWidget {
	b.change(func() { b.toggle = on })
	return b
}

// Checked reports whether a toggle is checked.
func (b *ToolButtonWidget) Checked() bool { mu.Lock(); defer mu.Unlock(); return b.on.value }

// SetChecked checks or unchecks a toggle. It does not run OnChange: the
// program knows what it set.
func (b *ToolButtonWidget) SetChecked(v bool) *ToolButtonWidget {
	b.change(func() { b.on.set(v) })
	return b
}

// OnClick runs fn on the event goroutine when the user clicks a button that
// is not a toggle.
func (b *ToolButtonWidget) OnClick(fn func()) *ToolButtonWidget {
	b.change(func() { b.onClick = fn })
	return b
}

// OnChange runs fn on the event goroutine after the user checks or
// unchecks a toggle.
func (b *ToolButtonWidget) OnChange(fn func()) *ToolButtonWidget {
	b.change(func() { b.onChange = fn })
	return b
}

// remake makes the button anew as it becomes a toggle, or a button again.
func (b *ToolButtonWidget) remake(_ *ui.Context, place func()) {
	ui.DynamicOn(read(&b.core, func() bool { return b.toggle }), func(bool) { place() })
}

func (b *ToolButtonWidget) build(c *ui.Context) ui.Element {
	mu.Lock()
	toggle := b.toggle
	mu.Unlock()
	var e ui.Element
	if toggle {
		s := b.on.signal(&b.core, "on")
		e = ui.ToggleFace(s, "").OnChange(toggled(&b.core, &b.on, s, &b.onChange))
		// Flat and padded as ui's Toolbar makes its buttons, which it leaves
		// toggles out of; checked, the theme's pressed face, a skin's too.
		e.Style(toolFlat)
		e.Style(style.Dynamic(func() style.Attr { return pressedLook(c, s.Get()) }))
	} else {
		e = ui.Button("").OnClick(b.onClicked)
	}
	ui.Watch(read(&b.core, func() bool { return b.destructive }), func(on, _ bool) { e.ToolbarDanger(on) }) // in the overflow menu
	// Named by its text, or with none by its tooltip, in the overflow menu too.
	e.Label(read(&b.core, func() string { return b.nameOf(b.text) }))
	e.Children(func() {
		ui.DynamicOn(read(&b.core, func() face {
			return face{label: b.text, at: -1, svg: b.icon, png: b.png}
		}), func(f face) {
			mu.Lock()
			large := toolLarge
			if !b.large {
				large = nil
			}
			mu.Unlock()
			if large != nil && (f.svg != nil || f.png != nil) {
				large(c, e, b, f)
				return
			}
			b.drawFace(c, f, true, func() float32 {
				if tk, scale := skinOf(c); tk != nil && tk.ToolbarIcon > 0 {
					return tk.ToolbarIcon * scale
				}
				return c.Theme().FontSize
			})
		})
	})
	return e
}

// toolFlat is the look ui's Toolbar gives its buttons: no face, no border,
// and its padding (ui's buttonPadY, 10).
var toolFlat = style.Of(style.Background(style.Transparent), style.BorderWidth(0), style.Padding(6, 10))

// onClicked is ui's OnClick callback: it runs the OnClick of the moment.
func (b *ToolButtonWidget) onClicked() {
	mu.Lock()
	h := b.onClick
	mu.Unlock()
	if h != nil {
		Post(h)
	}
}

// toolLarge draws the face of a tool button a ribbon has large (its large
// field): its icon above its text. A ribbon sets it, so that an app with
// none does not link it. Under mu.
var toolLarge func(c *ui.Context, e ui.Element, b *ToolButtonWidget, f face)

// DropDownButton makes a tool strip button showing text and an arrow, which
// opens a menu of items.
func DropDownButton(text string, items ...MenuItem) *MenuButtonWidget {
	return MenuButton(text).SetMenu(items...)
}

// ToolStrip docks t at the top of the form, below its header bar and the
// window's menu bar, and above its content; nil removes it.
func (w *Form) ToolStrip(t *ToolStripWidget) *Form {
	w.change(func() { w.tools = t })
	return w
}

func (s *ToolStripWidget) children() []Control { return s.items }
