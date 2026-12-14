//go:build widget_unported

package widget

import "github.com/egoist/mygo/ui"

// frameList outlines e, the scrolling element of a list control, in 1 DIP
// of the theme's strong line on the content background, as WinForms frames
// its lists, and keeps its scroll bars showing while its rows overflow. The
// control's style, applied after, overrides the frame; when e is inside the
// element render styles (a table's, in a column with its panel), own are the
// styles that land there, and a border or a background one sets stands
// instead of the frame's.
func frameList(c *ui.Context, e ui.Element, own ...*Style) {
	e.KeepScrollbars(true)
	sets := func(f func(*props) bool) bool {
		for _, s := range own {
			if s.sets(f) {
				return true
			}
		}
		return false
	}
	t := c.Theme()
	if !sets(func(p *props) bool { return p.borderSet != 0 }) {
		line := t.Border
		if tk, _ := skinOf(c); tk != nil {
			line = tk.BorderStrong
		}
		// A border color alone recolors the frame, as it does where the style
		// lands on the framed element itself.
		for _, s := range own {
			p := s.effective(t.Dark, false, false, false, false, false)
			if col, ok := p.borderColorFor(c, t); ok {
				line = col
			}
		}
		e.Border(1, line).Radius(t.Radius)
	}
	if !sets(func(p *props) bool { return p.set&(pBackground|pGradient) != 0 }) {
		e.Background(t.Background)
	}
}

// sets reports whether f holds for s or one of its variants.
func (s *Style) sets(f func(*props) bool) bool {
	if f(&s.props) {
		return true
	}
	for _, v := range s.v {
		if v != nil && v.sets(f) {
			return true
		}
	}
	return false
}
