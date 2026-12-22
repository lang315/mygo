package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// SetRowFormat sets one format for every cell of a row; a column's Format wins
// over it field by field. nil removes it.
func (t *DataGridViewWidget[T, K]) SetRowFormat(f func(*T) CellFormat) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.rowFormat = f
		if f != nil && t.statusHook == nil {
			t.enableStatus()
			t.remade()
		}
		t.look++ // the rows in view show theirs again
	})
	return t
}

// SetEmptyState draws e over the body while the grid shows no row (none, or
// none its search keeps); the headers stay. nil removes it.
func (t *DataGridViewWidget[T, K]) SetEmptyState(e *EmptyStateWidget) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.withEmpty = nil
		if e != nil {
			t.withEmpty = func(f *gridFrame[T, K]) {
				emptyOver(e, func() bool { f.moved.Get(); return len(f.order) == 0 }, f.bodyTop())
			}
		}
		t.remade()
	})
	return t
}

// emptyOver shows e over what the box being made holds, top DIPs from its top,
// while shows holds.
func emptyOver(e *EmptyStateWidget, shows func() bool, top float32) {
	ui.Show(shows, func() {
		renderCell(e, vertical, nil, func(el ui.Element) {
			el.Style(style.Position(style.Absolute), style.Insets(top, 0, 0, 0))
		})
	})
}

// bodyTop is the top of the body of the table in its box: under its border, its
// header and the line under the header.
func (f *gridFrame[T, K]) bodyTop() float32 {
	if f.tb == nil {
		return 0 // a view of a ListView with no header
	}
	if f.tallHead {
		return 1 + f.headerHeight() + f.lineHeight() + 1
	}
	return 1 + f.headerHeight() + 1
}

// headerHeight is how high the header of the table is, without the auto filter
// row.
func (f *gridFrame[T, K]) headerHeight() float32 {
	if tk, scale := skinOf(f.c); tk != nil && tk.HeaderHeight > 0 {
		return tk.HeaderHeight * scale
	}
	return f.c.Theme().Space(8)
}

// lineHeight is how high a row of the table is at least, and the auto filter row.
func (f *gridFrame[T, K]) lineHeight() float32 {
	if tk, scale := skinOf(f.c); tk != nil && tk.RowHeight > 0 {
		return tk.RowHeight * scale
	}
	return f.c.Theme().Space(8)
}

// cellStatus is what a cell shows besides its text, as the column's functions
// and the row's format say: they run as the row changes.
type cellStatus struct {
	format CellFormat
	badge  badgeLook
}

// enableStatus hands the grid the maker of cells with a badge or a format (a
// method value, made once). The constructor calls it for a column with Badge or
// Format, and SetRowFormat, so that a grid without them links its code only for
// the shapes of the grids that have them. Under mu, or before the table is
// shared.
func (t *DataGridViewWidget[T, K]) enableStatus() { t.statusHook = t.statusCell }

// statusCell is the statusHook: it makes the cell of ln in column ci, -1 for the
// index column, whose content makes what the cell shows without a badge, and
// returns what styles the cell.
func (t *DataGridViewWidget[T, K]) statusCell(f *gridFrame[T, K], ln *gridLine[T, K], ci int, content func()) func() style.Attr {
	var cl *Column[T]
	if ci >= 0 {
		cl = &t.cols[ci]
	}
	status := ui.NewMemo(follow(ln, func(r *T) cellStatus {
		var s cellStatus
		if t.rowFormat != nil {
			s.format = t.rowFormat(r)
		}
		if cl == nil {
			return s
		}
		if cl.Format != nil {
			s.format = cl.Format(r).over(s.format)
		}
		if cl.Badge != nil {
			if s.badge.status = cl.Badge(r); s.badge.status != StatusNone {
				s.badge.text = cl.Text(r)
			}
			if s.badge.status == StatusRunning && cl.BadgeDetail != nil {
				s.badge.detail = cl.BadgeDetail(r)
			}
		}
		return s
	}))
	chosen := func() bool { return t.chosen.shown.keys().Has(ln.key) }
	plain := content
	content = func() {
		f.over = func() bool { return status.Get().format.Text != (style.Color{}) }
		plain()
		f.over = nil
	}
	if cl == nil || cl.Badge == nil {
		content()
	} else {
		disabled := read(&t.core, func() bool { return t.disabled })
		ui.Show(func() bool { return status.Get().badge.status != StatusNone }, func() {
			badgePill(f.c, func() badgeLook { b := status.Get().badge; b.disabled = disabled(); return b }, chosen)
		}, content)
	}
	return func() style.Attr {
		// The selection's fill and text win over every format, as over
		// Column.Color.
		s := status.Get()
		if s.badge.status != StatusNone || s.format != (CellFormat{}) {
			t.boxes++
		}
		if s.format == (CellFormat{}) || chosen() {
			return style.Attr{}
		}
		return s.format.attr(f.c)
	}
}

// attr is the look of a cell of format f, which fills the cell inside its grid
// line.
func (f CellFormat) attr(c *ui.Context) style.Attr {
	th := c.Theme()
	var fill, text style.Color
	bold := f.Bold
	if f.Status != StatusNone {
		fill, text, _, _ = statusColorsOf(th, f.Status)
		if skinhook.Get(th.Dark) != nil && skinhook.FlatStatus() {
			// A skin of no subtle fills: the family's text, bold, on the row.
			fill, bold = style.Color{}, true
		}
	}
	if f.Fill != (style.Color{}) {
		fill = f.Fill
	}
	if f.Text != (style.Color{}) {
		text = f.Text
	}
	var out []style.Attr
	if fill != (style.Color{}) {
		out = append(out, style.Background(fill))
	}
	if text != (style.Color{}) {
		out = append(out, style.TextColor(text))
	}
	if bold {
		out = append(out, style.FontWeight(style.Bold))
	}
	return style.Of(out...)
}
