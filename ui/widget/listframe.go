package widget

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// frameList outlines e, the scrolling element of the list control b, in 1 DIP
// of the theme's strong line on the content background, as WinForms frames its
// lists. The control's style, applied after, overrides the frame; when e is
// inside the element render styles (a table's, in a column with its panel),
// the control's styles land there, and a border or a background one sets
// stands instead of the frame's.
//
// The styles of also, a ListView holding the list, frame it the same way.
func (b *core) frameList(c *ui.Context, e ui.Element, also ...*core) {
	p := b.follow(c)
	e.Style(style.Dynamic(func() style.Attr {
		p.ver.Get()
		t, hc := c.Theme(), c.Preferences().HighContrast
		tk, _ := skinOf(c)
		mu.Lock()
		defer mu.Unlock()
		ss := []*Style{&b.style}
		for _, o := range also {
			ss = append(ss, &o.style)
		}
		sets := func(f func(*props) bool) bool {
			return slices.ContainsFunc(ss, func(s *Style) bool { return s.sets(f) })
		}
		var out []style.Attr
		if !sets(func(p *props) bool { return p.borderSet != 0 }) {
			line := t.Border
			if tk != nil {
				line = tk.BorderStrong
			}
			// A border color alone recolors the frame, as it does where the
			// style lands on the framed element itself.
			for _, s := range ss {
				own := s.effective(t.Dark, false, false, false, false, false)
				if col, ok := own.borderColorFor(t, hc); ok {
					line = col
				}
			}
			out = append(out, style.BorderWidth(1), style.BorderColor(line), style.Radius(t.Radius))
		}
		if !sets(func(p *props) bool { return p.set&(pBackground|pGradient) != 0 }) {
			out = append(out, style.Background(t.Background))
		}
		return style.Of(out...)
	}))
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
