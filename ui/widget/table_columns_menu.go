package widget

import "github.com/egoist/mygo/ui"

// BestFit fits each column titled in titles to its header and its cells in
// view, as a double click on the edge of its header does; with no titles,
// every column shown. It applies at the next frame, and OnColumnsChange
// gets the new layout. Titles of no column, or of hidden ones, are ignored.
func (t *DataGridViewWidget[T, K]) BestFit(titles ...string) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.fit = t.fitColumns
		if len(titles) > 0 {
			t.fits = append(t.fits, titles...)
			return
		}
		for _, cl := range t.cols {
			t.fits = append(t.fits, cl.Title) // ui fits those it shows
		}
	})
	return t
}

// fitColumns is fit, which BestFit alone sets: with columns asked for, it
// returns what has ui fit them, to Post: a measure of the view runs nothing
// posted, and leaves them to the window. Under mu.
func (t *DataGridViewWidget[T, K]) fitColumns(f *gridFrame[T, K]) func() {
	if len(t.fits) == 0 {
		return nil
	}
	return func() {
		mu.Lock()
		fits := t.fits
		t.fits = nil
		mu.Unlock()
		f.tb.FitColumns(fits...)
	}
}

// SetColumnChooser gives the header a context menu, or takes it away, as by
// default. The menu lists every column, checked when it shows, which
// choosing it hides or shows as SetColumnVisible does; the last column
// shown cannot be hidden. "Best fit" fits the column right-clicked and
// "Best fit (all columns)" every one, as BestFit does; "Clear sorting",
// there while the rows are sorted, does what ClearSort does.
func (t *DataGridViewWidget[T, K]) SetColumnChooser(on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.headMenu = nil
		if on {
			t.headMenu = t.columnsMenu
		}
		t.remade()
	})
	return t
}

// SetCellHints, when on, shows the full Text of a cell cut off by its
// column as a tooltip, or not, as by default. A column's Hint wins over it.
func (t *DataGridViewWidget[T, K]) SetCellHints(on bool) *DataGridViewWidget[T, K] {
	t.change(func() { t.hints = on; t.remade() })
	return t
}

// columnsMenu fills the header's menu with the column chooser: col is the
// index of the column right-clicked among ui's, -1 past the columns. The
// setters make the choices.
func (t *DataGridViewWidget[T, K]) columnsMenu(f *gridFrame[T, K], m *ui.Menu, col int) {
	mu.Lock()
	defer mu.Unlock()
	shown := 0
	for _, cl := range t.cols {
		if !cl.Hidden {
			shown++
		}
	}
	choice := func(text, id string, fn func()) *ui.MenuItem {
		return m.Item(text).ID(id).OnClick(func() { Post(fn) })
	}
	for _, cl := range t.cols {
		title, on := cl.Title, !cl.Hidden
		choice(title, "column:"+title, func() { t.SetColumnVisible(title, !on) }).Checked(on).Disabled(on && shown == 1)
	}
	m.Separator()
	fit := "" // the column right-clicked: not the check boxes', nor the index column
	if col >= 0 {
		if ci, ok := f.columnOf(col); ok && ci >= 0 {
			fit = t.cols[ci].Title
		}
	}
	choice("Best fit", "best fit", func() { t.BestFit(fit) }).Disabled(fit == "")
	choice("Best fit (all columns)", "best fit all", func() { t.BestFit() })
	if len(t.sort.value) > 0 {
		m.Separator()
		choice("Clear sorting", "clear sorting", func() { t.ClearSort() })
	}
}
