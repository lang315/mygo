package widget

import (
	"cmp"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListViewWidget shows rows in the view the app or the user picks, as
// WinForms' ListView: in columns (ViewDetails), as large or small icons in a
// grid, or as a list. The rows, their choice and their checks are the same in
// every view, kept by key, so switching the view at run time keeps what was
// chosen and checked.
//
// Details is a DataGridView underneath (Details), and the icon views show its
// rows, in its order, over the same sets of keys.
type ListViewWidget[T any, K comparable] struct {
	common[ListViewWidget[T, K]]
	t        *DataGridViewWidget[T, K]
	image    func(*T) *ui.Bitmap // SetImage's, nil for the first column's
	iconSize float32
	// colImage is the Image the first column had when the list view was made.
	colImage func(*T) *ui.Bitmap
	// imageSize is the side an image list says its images are drawn at, 0 for
	// the defaults: iconSize for large icons, iconSide for the others.
	imageSize float32
	onSelect  func([]K)
}

// ListView makes a list view of rows told apart by key, whose Details
// columns are cols; the first column's text is the text of a row in the
// other views. key and the columns' functions run under the package's lock.
func ListView[T any, K comparable](key func(*T) K, cols ...Column[T]) *ListViewWidget[T, K] {
	return ListViewOf(NewRowSource(key), cols...)
}

// ListViewOf makes a list view of the rows of src, which other tables may
// show too.
func ListViewOf[T any, K comparable](src *RowSource[T, K], cols ...Column[T]) *ListViewWidget[T, K] {
	lv := &ListViewWidget[T, K]{t: DataGridViewOf(src, cols...), iconSize: 48}
	if len(cols) > 0 {
		lv.colImage = cols[0].Image
	}
	lv.init(lv)
	lv.fills = true
	mu.Lock()
	lv.t.watch = lv.watched
	lv.t.framer = &lv.core
	lv.t.icons = lv.icons
	mu.Unlock()
	return lv
}

// ListViewGroup is a group of rows the icon views show under a header: its
// title and how many rows of the view are in it.
type ListViewGroup struct {
	Title string
	Count int
}

// SetGroupBy groups the rows of every view: fn returns the title of the group
// of a row, under a header "Title (n)" that is not chosen, as the
// ListViewGroup of a WinForms ListView. Within a group the rows keep the order
// of the table, its sort and its search apply to them; the groups come in the
// order SetGroupOrder gives. nil shows no groups. fn runs under the package's
// lock and calls no widget method. It runs once for each row when the rows or
// the groups change, and for each row changed in place, not in every frame and
// the same in every view.
//
// With groups, Selected and Checked return the keys in the order shown, which
// is grouped in every view.
func (lv *ListViewWidget[T, K]) SetGroupBy(fn func(*T) string) *ListViewWidget[T, K] {
	lv.t.SetGroupBy(fn)
	return lv
}

// SetGroupOrder says the order of the groups by title. A group it does not name
// comes after those it does, by title, as a text column sorts, so that sorting
// the table does not move the groups; a title that no row has shows no group.
func (lv *ListViewWidget[T, K]) SetGroupOrder(titles ...string) *ListViewWidget[T, K] {
	lv.t.SetGroupOrder(titles...)
	return lv
}

// Groups returns the groups as the last frame showed them, in order, each with
// the number of its rows; none without SetGroupBy, or before the first frame.
func (lv *ListViewWidget[T, K]) Groups() []ListViewGroup {
	mu.Lock()
	defer mu.Unlock()
	f := lv.t.frame
	if lv.t.groupBy == nil || f == nil {
		// SetGroupBy(nil) takes effect at the next frame: the caller sees none.
		return nil
	}
	var gs []ListViewGroup
	for _, g := range f.groups {
		gs = append(gs, ListViewGroup{g.Title, g.Len})
	}
	return gs
}

// Details returns the DataGridView underneath, for the options of its
// columns: sorting, Search, SetColumnsLayout, OnColumnsChange, BottomPanel and
// the rest. Sort and filter drive every view: the icons show the rows in the
// order of the table and leave out those its search hides. Do not add it to a
// window yourself: the list view shows it.
func (lv *ListViewWidget[T, K]) Details() *DataGridViewWidget[T, K] { return lv.t }

// SetView shows the rows in view m, keeping the choice and the checks, and
// firing no event.
func (lv *ListViewWidget[T, K]) SetView(m ViewMode) *ListViewWidget[T, K] {
	lv.t.change(func() { lv.t.mode = m })
	return lv
}

// View returns the view the rows show in.
func (lv *ListViewWidget[T, K]) View() ViewMode {
	mu.Lock()
	defer mu.Unlock()
	return lv.t.mode
}

// SetImage sets the icon of a row, for the icon views (large, 48 DIPs square
// by default; small, 16) and before the text of the first Details column (16);
// nil for none. fn runs under the package's lock and calls no widget method.
// Without it the first column's Image is used, if it has one.
func (lv *ListViewWidget[T, K]) SetImage(fn func(*T) *ui.Bitmap) *ListViewWidget[T, K] {
	lv.setImage(fn, 0, nil)
	return lv
}

// SetImageList shows the image of the list under key(row) as a row's icon, drawn
// at the list's Size in the icon views and the list, as WinForms' ImageList.ImageSize
// says (Details draws 16 DIPs); no image for a key the list lacks. key runs under
// the package's lock.
func (lv *ListViewWidget[T, K]) SetImageList(il *ImageListWidget, key func(*T) string) *ListViewWidget[T, K] {
	lv.setImage(ImagesBy(il, key), float32(il.Size()), il)
	return lv
}

// setImage sets the icon function and the side it is drawn at, and gives the
// first Details column the function too.
func (lv *ListViewWidget[T, K]) setImage(fn func(*T) *ui.Bitmap, side float32, il *ImageListWidget) {
	lv.t.change(func() {
		lv.image, lv.imageSize, lv.t.images = fn, side, il
		lv.t.look++
		if len(lv.t.cols) > 0 {
			if fn == nil {
				fn = lv.colImage // the column's own, if the app gave one
			}
			lv.t.cols[0].Image = fn
		}
		lv.t.remade() // a cell with an image is made of more
	})
}

// SetIconSize sets the side of the large icons in DIPs, 48 by default.
func (lv *ListViewWidget[T, K]) SetIconSize(size float32) *ListViewWidget[T, K] {
	lv.t.change(func() { lv.iconSize = max(size, 16); lv.t.remade() })
	return lv
}

// SetRows shows a copy of rows instead of those shown; of rows with the same
// key the last stays, where the first was.
func (lv *ListViewWidget[T, K]) SetRows(rows []T) *ListViewWidget[T, K] {
	lv.t.SetRows(rows)
	return lv
}

// AddRow shows row after the others, or instead of the row of its key.
func (lv *ListViewWidget[T, K]) AddRow(row T) *ListViewWidget[T, K] {
	lv.t.AddRow(row)
	return lv
}

// AddRows shows rows after the others, each instead of the row of its key
// if one shows.
func (lv *ListViewWidget[T, K]) AddRows(rows []T) *ListViewWidget[T, K] {
	lv.t.AddRows(rows)
	return lv
}

// InsertRows shows rows before the row at i, in the order added, each
// instead of the row of its key if one shows; see RowSource.InsertRows.
func (lv *ListViewWidget[T, K]) InsertRows(i int, rows ...T) *ListViewWidget[T, K] {
	lv.t.InsertRows(i, rows...)
	return lv
}

// Rows returns a copy of the rows, in the source's order (as added, and
// inserted).
func (lv *ListViewWidget[T, K]) Rows() []T { return lv.t.Rows() }

// UpdateRow runs fn on the row of key k, if one shows, to change it in place.
// fn runs under the package's lock: it changes the row but not its key, and
// calls no widget method.
func (lv *ListViewWidget[T, K]) UpdateRow(k K, fn func(*T)) *ListViewWidget[T, K] {
	lv.t.UpdateRow(k, fn)
	return lv
}

// DeleteRows removes the rows of keys ks, with their choice and checks and
// without an event.
func (lv *ListViewWidget[T, K]) DeleteRows(ks ...K) *ListViewWidget[T, K] {
	lv.t.DeleteRows(ks...)
	return lv
}

// Clear removes every row.
func (lv *ListViewWidget[T, K]) Clear() *ListViewWidget[T, K] {
	lv.t.Clear()
	return lv
}

// Row returns the row of key k.
func (lv *ListViewWidget[T, K]) Row(k K) (T, bool) { return lv.t.Row(k) }

// Len returns how many rows the list view has, the hidden by a search too.
func (lv *ListViewWidget[T, K]) Len() int { return lv.t.Len() }

// Selected returns the keys of the rows chosen that show, in the order shown.
func (lv *ListViewWidget[T, K]) Selected() []K { return lv.t.Selected() }

// CountSelected returns how many rows are chosen that show, as Selected.
func (lv *ListViewWidget[T, K]) CountSelected() int { return lv.t.CountSelected() }

// SetSelected chooses the rows of keys ks instead of those chosen, firing no
// event; the last is the one the keys move from in the icon views. A key that
// is not a row is ignored.
func (lv *ListViewWidget[T, K]) SetSelected(ks ...K) *ListViewWidget[T, K] {
	t := lv.t
	t.change(func() {
		t.setSelected(ks)
		for _, k := range ks {
			if _, ok := t.src.index[k]; ok {
				t.lead, t.hasLead = k, true
			}
		}
	})
	return lv
}

// CheckBoxes shows a check box on each row, in every view.
func (lv *ListViewWidget[T, K]) CheckBoxes() *ListViewWidget[T, K] {
	lv.t.CheckboxColumn()
	return lv
}

// Checked returns the keys of the rows checked that show, in the order shown.
func (lv *ListViewWidget[T, K]) Checked() []K { return lv.t.Checked() }

// IsChecked reports whether the row of key k is checked.
func (lv *ListViewWidget[T, K]) IsChecked(k K) bool { return lv.t.IsChecked(k) }

// SetChecked checks, or unchecks, the rows of keys ks, firing no event.
func (lv *ListViewWidget[T, K]) SetChecked(ks []K, on bool) *ListViewWidget[T, K] {
	lv.t.SetChecked(ks, on)
	return lv
}

// OnSelect runs fn on the event goroutine with the keys of the rows chosen,
// in the order shown, after the user changes the choice in any view
// (WinForms' SelectedIndexChanged). Setters, and switching the view, do not
// run it.
func (lv *ListViewWidget[T, K]) OnSelect(fn func(selected []K)) *ListViewWidget[T, K] {
	lv.change(func() { lv.onSelect = fn })
	return lv
}

// OnCheck runs fn on the event goroutine with the key of a row the user
// checked or unchecked, and whether it is checked (WinForms' ItemCheck).
func (lv *ListViewWidget[T, K]) OnCheck(fn func(k K, on bool)) *ListViewWidget[T, K] {
	lv.t.OnCheck(fn)
	return lv
}

// OnActivate runs fn with the key of a row double-clicked, or chosen when
// Enter is pressed, in any view.
func (lv *ListViewWidget[T, K]) OnActivate(fn func(k K)) *ListViewWidget[T, K] {
	lv.t.OnActivate(fn)
	return lv
}

// ContextMenu shows items when rows are right-clicked, in every view; see
// DataGridView.ContextMenu.
func (lv *ListViewWidget[T, K]) ContextMenu(items ...MenuItem) *ListViewWidget[T, K] {
	lv.t.ContextMenu(items...)
	return lv
}

// ContextMenuFunc shows the items fn makes for the keys of the rows chosen,
// in every view; see DataGridView.ContextMenuFunc.
func (lv *ListViewWidget[T, K]) ContextMenuFunc(fn func(selected []K) []MenuItem) *ListViewWidget[T, K] {
	lv.t.ContextMenuFunc(fn)
	return lv
}

// CopyFunc sets what Ctrl+C (Cmd+C) and the Edit menu's Copy copy, in every
// view; see DataGridView.CopyFunc.
func (lv *ListViewWidget[T, K]) CopyFunc(fn func(selected []K) string) *ListViewWidget[T, K] {
	lv.t.CopyFunc(fn)
	return lv
}

// watched is the underlying table's watch: it posts OnSelect for what the
// user chose. Under mu.
func (lv *ListViewWidget[T, K]) watched(on, off []K) {
	if h := lv.onSelect; h != nil {
		ks := lv.t.shown(&lv.t.chosen.value)
		Post(func() { h(ks) })
	}
}

// build shows the table, whose frame makes the view the rows show in: the
// table in Details, or icons. The focus goes to the view that shows.
func (lv *ListViewWidget[T, K]) build(c *ui.Context) ui.Element {
	e := ui.Column().Style(style.Grow(1)).Children(func() { render(lv.t, vertical, nil) })
	lv.takesFocusAt(e, func() ui.Element {
		mu.Lock()
		defer mu.Unlock()
		if f := lv.t.frame; f != nil && f.c == c {
			return f.view
		}
		return e
	})
	return e
}

// icons makes the view of the frame f that is not Details: a grid of items
// over the lines of f, the headers of the groups across it. What the rows
// show, what is chosen and checked and what the keys do are the frame's, as
// in Details. On the window's thread.
func (lv *ListViewWidget[T, K]) icons(f *gridFrame[T, K]) {
	t, c := lv.t, f.c
	th, side := c.Theme(), iconSide(c)
	mu.Lock()
	mode, checks, empty := t.mode, t.checks, t.withEmpty
	// The icons copy with CopyFunc only: they have no columns to copy.
	activate, copies, shortcuts, menu, menuFunc := t.onActivate, !t.noCopy && t.copyFn != nil, t.shortcuts, t.menu, t.menuFunc
	large := cmp.Or(lv.imageSize, lv.iconSize)
	small := cmp.Or(lv.imageSize, side)
	mu.Unlock()
	minWidth, height := large+56, large+44
	if mode != ViewLargeIcon {
		minWidth, height = 180, max(30, small+8)
		if mode == ViewList {
			minWidth = 1e6 // one column
			if tk, scale := skinOf(c); tk != nil && tk.RowHeight > 0 {
				height = max(tk.RowHeight*scale, small+8) // rows, as Details'
			}
		}
	}
	var box ui.Element
	if empty != nil {
		box = ui.Column().Style(style.Grow(1), style.Overflow(style.Clip))
	}
	in := func(fn func()) {
		if empty != nil {
			box.Children(fn)
		} else {
			fn()
		}
	}
	var g *ui.GridElement[int, lineKey[K]]
	cell := func(item int, r ui.ListRow) {
		lv.item(f, item, mode, large, small, checks)
		if item < 0 {
			return
		}
		switch {
		case menuFunc != nil:
			r.Element().ContextMenu(func(m *ui.Menu) { t.lateMenu(f, m, item, menuFunc) })
		case len(menu) > 0:
			r.Element().ContextMenu(func(m *ui.Menu) { buildMenu(m, menu) })
		}
	}
	in(func() { g = ui.GridView(func() []int { f.moved.Get(); return f.order }, f.keyOf, cell) })
	g.Style(style.Grow(1), style.Padding(0, th.Space(2)))
	g.CellSize(minWidth, height).SelectMany(t.chosen.shown.keys()).ItemLabel(f.labelOf)
	if f.shape.grouped {
		g.Headers(func() []int {
			t.asks += len(f.groups)
			heads := make([]int, len(f.groups))
			for k, gr := range f.groups {
				heads[k] = gr.Start + k
			}
			return heads
		})
	}
	f.view, f.keys, f.give = g.Element, g.ChoiceKeys, g.SetChoiceKeys
	if tk, _ := skinOf(c); tk != nil {
		// The skin's chosen row, as Details', focused or not, as the fork's.
		_, chosen, text := skinRowColors(tk)
		g.SelectionLook(style.Background(chosen), style.TextColor(text))
	}
	g.AccentChoice()
	g.KeepLookInactive()
	g.ShiftClickReplaces()
	g.BeforePress(f.pressed)
	g.ExtendWithCmd()
	g.OnChange(f.userChanged)
	if activate != nil {
		g.OnActivate(func(item int) {
			if item >= 0 {
				k := f.keyOf(item).k
				Post(func() { activate(k) })
			}
		})
	}
	commands := []string{"selectAll"}
	if copies {
		commands = append(commands, "copy")
		g.OnShortcut(ui.Cmd, ui.KeyC, func() { t.copyChosen(c) })
	}
	g.EditCommands(commands...)
	for _, sc := range shortcuts { // before ui's keys
		g.OnShortcut(sc.mods, sc.key, func() { Post(sc.fn) })
	}
	if checks { // before the app's: Space is the boxes'
		g.OnShortcut(0, ui.KeySpace, func() { t.checkChosen() })
	}
	g.KeepScrollbars(true) // as the fork's lists: also with the pointer elsewhere
	t.frameList(c, g.Element, &lv.core)
	t.listMenu(f, g.Element, menu, menuFunc)
	keep(t, "place", func() any {
		p := g.Place()
		return viewPlace[K]{details: f.kept.details, list: &p, keys: g.ChoiceKeys(), mode: mode}
	}, func(v any) {
		switch p := v.(type) {
		case viewPlace[K]:
			f.kept = p
			if p.list != nil {
				g.SetPlace(*p.list)
			}
			g.SetChoiceKeys(p.keys)
		case ui.TablePlace[lineKey[K]]:
			g.SetChoiceKeys(p.Keys())
		}
	})
	if empty != nil {
		in(func() { empty(f) })
	}
}

// item makes what the cell of the line item shows: a group's header, or the
// row's icon and the text of the first column, under it in large icons and
// beside it in the others, with its check box.
func (lv *ListViewWidget[T, K]) item(f *gridFrame[T, K], item int, mode ViewMode, large, small float32, checks bool) {
	if item < 0 {
		f.groupCell(item)
		return
	}
	ln, t := f.line(item), lv.t
	// The first column's text, hidden in Details or not, as the fork's.
	first := func(r *T) string {
		if len(t.cols) > 0 {
			return t.cols[0].Text(r)
		}
		return ""
	}
	text := follow(ln, first)
	img := follow(ln, func(r *T) *ui.Bitmap {
		switch {
		case lv.image != nil:
			return lv.image(r)
		case len(t.cols) > 0 && t.cols[0].Image != nil:
			return t.cols[0].Image(r)
		}
		return nil
	})
	icon := func(side float32) {
		ui.Dynamic(func() {
			if b := img(); b != nil {
				ui.Image(b).Style(style.Size(side))
			} else if mode == ViewLargeIcon {
				ui.Box().Style(style.Size(side))
			}
		})
	}
	th := f.c.Theme()
	if mode == ViewLargeIcon {
		ui.Column().Style(style.Align(style.Center), style.Gap(th.Space(1))).Children(func() {
			ui.Row().Style(style.Align(style.Start)).Children(func() {
				if checks {
					// Idle, it has no panel but over a picture, to read there.
					box := f.checkCell(item, first)
					on := ln.checked.Get
					box.FaceStyle(style.Dynamic(func() style.Attr {
						if on() || img() != nil {
							return style.Attr{}
						}
						return style.Background(style.RGBA(0, 0, 0, 0))
					}))
				}
				icon(large)
			})
			ui.Text(text).Style(style.MaxLines(2), style.TextAlign(style.Center))
		})
		return
	}
	// One row across the item, the box and the text on the line, as a
	// Details cell lays them out.
	ui.Row().Style(style.AlignSelf(style.Stretch), style.Align(style.Center), style.Gap(th.Space(2)), style.PaddingLeft(th.Space(1))).Children(func() {
		if checks {
			f.checkCell(item, first)
		}
		icon(small)
		ui.Text(text).Style(style.SingleLine(true))
	})
}
