package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitButtonWidget is a button joined to an arrow, as Save beside Save
// As…: a click on the button runs OnClick, and the arrow opens a menu of
// related actions. It is ui.SplitButton underneath, as DevExpress's
// DropDownButton with an arrow of its own.
type SplitButtonWidget struct {
	common[SplitButtonWidget]
	text      string
	icon      *ui.SVG
	items     []MenuItem
	suggested bool
	onClick   func()
}

// SplitButton makes a split button showing text, whose arrow opens items,
// which take the same MenuItem as DropDownButton's.
func SplitButton(text string, items ...MenuItem) *SplitButtonWidget {
	b := &SplitButtonWidget{text: text, items: items}
	b.init(b)
	b.control = true // as high as a Button
	b.isGroup = true // of the button and the arrow, as the fork named it
	return b
}

// OnClick runs fn, on the event goroutine, when the button is clicked, not
// the arrow.
func (b *SplitButtonWidget) OnClick(fn func()) *SplitButtonWidget {
	b.change(func() { b.onClick = fn })
	return b
}

// Suggested draws the split button as the main action, in the accent
// color, as ui.PrimarySplitButton.
func (b *SplitButtonWidget) Suggested() *SplitButtonWidget {
	b.change(func() { b.suggested = true })
	return b
}

// SetIcon shows an icon before the text, in the color of the text, as
// ButtonWidget's; nil removes it.
func (b *SplitButtonWidget) SetIcon(s *ui.SVG) *SplitButtonWidget {
	b.change(func() { b.icon = s })
	return b
}

// remake makes the split button anew as its text, its icon or Suggested
// change it, which ui's takes once.
func (b *SplitButtonWidget) remake(_ *ui.Context, place func()) {
	type look struct {
		text      string
		icon      *ui.SVG
		suggested bool
	}
	ui.DynamicOn(read(&b.core, func() look { return look{b.text, b.icon, b.suggested} }), func(look) { place() })
}

func (b *SplitButtonWidget) build(c *ui.Context) ui.Element {
	mu.Lock()
	text, icon, suggested := b.text, b.icon, b.suggested
	mu.Unlock()
	if icon != nil {
		text = ""
	}
	var p ui.SplitButtonParts
	if suggested {
		p = ui.PrimarySplitButton(text)
	} else {
		p = ui.SplitButton(text)
	}
	if icon != nil {
		// The icon alone, named by the text or the tooltip; no gap after ui's
		// empty text.
		p.Button.Style(style.Gap(0)).Label(read(&b.core, func() string { return b.nameOf(b.text) }))
		p.Button.Children(func() { b.drawFace(c, face{at: -1, svg: icon}, false, nil) })
	}
	b.takesFocus(p.Button)
	p.Arrow.Menu(b.buildItems)
	p.Button.OnClick(b.onClicked)
	return p.Group
}

// buildItems is the arrow's menu, which ui builds as it opens.
func (b *SplitButtonWidget) buildItems(m *ui.Menu) {
	mu.Lock()
	items := b.items
	mu.Unlock()
	buildMenu(m, items)
}

// onClicked is ui's OnClick callback: it runs the OnClick of the moment.
func (b *SplitButtonWidget) onClicked() {
	mu.Lock()
	h := b.onClick
	mu.Unlock()
	if h != nil {
		Post(h)
	}
}
