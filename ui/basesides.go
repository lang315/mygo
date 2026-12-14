package ui

import (
	sa "github.com/egoist/mygo/internal/styleattr"
	"github.com/egoist/mygo/style"
)

// BorderWidths returns the widths of the border of the element's own style
// (BaseStyle, a widget's): top, right, bottom and left, in DIPs. What Style
// sets over it is not in them. A style that sets one side of a border, which
// Style has only whole, takes the others from here.
func (el Element) BorderWidths() [4]float32 {
	m := el.ownStyle()
	if m == nil {
		return [4]float32{}
	}
	if m.Borders.IsSet() {
		t, r, b, l := m.Borders.Sides(false)
		return [4]float32{t, r, b, l}
	}
	w := m.BorderWidth
	return [4]float32{w, w, w, w}
}

// Radii returns the radii of the corners of the element's own style, as the
// theme's Radius moves them: top left, top right, bottom right and bottom
// left, in DIPs. What Style sets over it is not in them.
func (el Element) Radii() [4]float32 {
	m := el.ownStyle()
	if m == nil {
		return [4]float32{}
	}
	c := m.Corners
	if !m.has(sa.UCorners) || !c.IsSet() {
		c = style.Round(m.Radius)
	}
	return c.Radii()
}

// ownStyle returns the element's own style as the theme it shows in has it,
// nil for an element that has none or is gone.
func (el Element) ownStyle() *cstyle {
	id := el.node()
	if id == 0 {
		return nil
	}
	e := el.c.e
	base := e.n(id).base
	if base == 0 {
		return nil
	}
	f, d := e.metricsOf(id)
	return e.styles.get(e.compose(base, 0, f, d))
}
