package widget

import (
	"github.com/egoist/mygo/internal/styleattr"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// dress gives the table of the grid its look: the skin's heights and colors,
// the grid lines and the frame. A change of any makes the table again
// (gridShape).
func (f *gridFrame[T, K]) dress(grid bool) {
	t, tb, c := f.t, f.tb, f.c
	if grid {
		tb.RowLines()
		cell := style.Of(style.BorderWidth(0, 1, 0, 0), style.BorderColor(style.Palette.Border))
		tb.RowCell(func(el ui.Element, _ int) { el.Style(cell) })
	}
	if grid || lookOf(skinhook.KindGridHeader) != nil { // a header's ground and edges end there too
		tb.ColumnsToEdge()
	}
	var hover, text style.Color
	if tk, scale := skinOf(c); tk != nil {
		var chosen style.Color
		hover, chosen, text = skinRowColors(tk)
		tb.LeastHeights(tk.RowHeight*scale, tk.HeaderHeight*scale)
		// The skin's chosen row while the table has the focus, ui's gray
		// without, as the fork's.
		tb.Rows.SelectionLook(style.Background(chosen), style.TextColor(text))
	}
	f.sectionLook(grid)
	if f.tallHead {
		tb.HeaderHeight(f.headerHeight() + f.lineHeight())
	}
	tb.RowLook(style.Attr{}, hover, style.Color{}, text)
	tb.Rows.KeepLookInactive()   // as the fork's, not gray in an inactive window
	tb.Rows.ShiftClickReplaces() // as the fork's, also on macOS
	tb.KeepScrollbars(true)
	if t.framer != nil {
		t.frameList(c, tb.Element, t.framer) // a ListView's style frames it too
	} else {
		t.frameList(c, tb.Element)
	}
}

// skinRowColors returns the colors of tk's rows under the pointer and
// chosen, and of the chosen rows' text, each light or dark as the theme
// turns.
func skinRowColors(tk *skinhook.Tokens) (hover, chosen, text style.Color) {
	light, dark := skinhook.Get(false), skinhook.Get(true)
	if light == nil || dark == nil {
		light, dark = tk, tk
	}
	return style.LightDark(light.RowHover, dark.RowHover), style.LightDark(light.RowSelected, dark.RowSelected),
		style.LightDark(skinhook.RowText(light), skinhook.RowText(dark))
}

// sectionLook has the headers of the groups go across the rows, as high as they
// are.
func (f *gridFrame[T, K]) sectionLook(grid bool) {
	look := []style.Attr{style.Grow(1)}
	tk, _ := skinOf(f.c)
	if f.high > 0 || tk != nil && tk.RowHeight > 0 {
		look = append(look, style.Padding(0, 10))
	}
	if f.high == 0 {
		h := f.lineHeight()
		if grid {
			h-- // the line under it
		}
		look = append(look, style.MinHeight(h))
	}
	f.tb.SectionLook(look...)
}

// headerCell styles the cell of a column's header as the skin has it: its
// Label sizes the title, which keeps ui's weight, and its GridHeader look
// styles the cell.
func (f *gridFrame[T, K]) headerCell(cell ui.Element) { headerLook(f.c, cell) }

// headerLook styles the cell of a column's header of a grid or a tree in
// columns, as headerCell says.
func headerLook(c *ui.Context, cell ui.Element) {
	tk, scale := skinOf(c)
	look := lookOf(skinhook.KindGridHeader)
	if tk != nil && tk.Label.Size > 0 {
		cell.Style(style.FontSize(tk.Label.Size * scale))
	}
	if look == nil {
		return
	}
	cell.Style(style.Dynamic(func() style.Attr {
		th, hc := c.Theme(), c.Preferences().HighContrast
		state := func(hover, pressed bool) []style.Attr {
			p := look.effective(th.Dark, hover, false, false, pressed, false)
			return p.attrs(th, hc, ownEdges{})
		}
		return style.Of(append(state(false, false), style.Hover(state(true, false)...), style.Pressed(state(true, true)...))...)
	}))
}

// groupHeader makes the header of a group, whose text (groupText) is its title
// and its count, over a background that tells it from the rows.
func groupHeader(text func() string, lead func()) ui.Element {
	th := ui.Current().Theme()
	return ui.Row().Style(style.Grow(1), style.Align(style.Center), style.PaddingLeft(th.Space(2)),
		style.Background(style.Palette.SurfaceHover), style.Radius(th.Radius)).Children(func() {
		if lead != nil {
			lead()
		}
		ui.Text(text).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
	})
}

// uncolored returns a, the constant look of a span, without the color of its
// text, which is then that around it.
func uncolored(a style.Attr) style.Attr {
	color := style.TextColor(style.Palette.Text)
	switch op := styleattr.OpOf(&a); {
	case op == nil:
	case op == styleattr.OpOf(&color):
		return style.Attr{}
	case op.Kind == styleattr.KindBundle:
		_, _, p := styleattr.Words(a)
		all := (*styleattr.Bundle)(p).Consts
		some := make([]style.Attr, len(all))
		for i := range all {
			some[i] = uncolored(all[i])
		}
		return style.Of(some...)
	}
	return a
}
