package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// SetColumns shows the tree in columns under a header (DevExpress's
// TreeList): the first, headed treeTitle, holds each node's arrow, check
// box, image and text; then one column of cols each, showing its Text. Of
// a Column it reads Title, Text, Width, MinWidth, Align and Hidden. The
// user resizes and moves the columns. SetColumns("") shows the tree
// without columns again.
func (t *TreeViewWidget[T, K]) SetColumns(treeTitle string, cols ...Column[T]) *TreeViewWidget[T, K] {
	t.change(func() {
		t.look++ // every row is made again, in its new columns or without any
		t.made++
		if treeTitle == "" && len(cols) == 0 {
			t.inColumns = nil
			return
		}
		// New slices, never changed: rows ui makes late hold them. Only the
		// Text functions are kept, and cols read in place: a copy of a Column
		// would keep Column's type in every app with a TreeView, through the
		// tree's dictionary.
		columns := []ui.TableColumn{{Title: treeTitle, MinWidth: 120}}
		var texts []func(*T) string
		for i := range cols {
			if cl := &cols[i]; !cl.Hidden {
				texts = append(texts, cl.Text)
				columns = append(columns, ui.TableColumn{Title: cl.Title, Width: cl.Width, MinWidth: cl.MinWidth, Align: cl.Align.ui()})
			}
		}
		t.inColumns = treeInColumns(t, columns, texts)
	})
	return t
}

// treeInColumns returns the TreeView's inColumns: ui's outline table of the
// tree's frame. texts are the Text of the columns after the tree's.
func treeInColumns[T any, K comparable](t *TreeViewWidget[T, K], columns []ui.TableColumn, texts []func(*T) string) func(f *treeFrame[T, K]) ui.Element {
	return func(f *treeFrame[T, K]) ui.Element {
		c := f.c
		// The tree's row in the first column, spaced as without columns, else
		// the column's Text, empty on the Loading row.
		cell := func(it treeItem[K], col int) {
			if col == 0 {
				sp := c.Theme().Space(1)
				ui.Row().Style(style.Gap(sp), style.Align(style.Center), style.Grow(1)).Children(func() { f.content(it) })
				return
			}
			if it.head != 0 {
				return
			}
			if ln := f.lineOf(it); ln != nil {
				ui.Text(follow(ln, texts[col-1])).Style(style.SingleLine(true))
			}
		}
		same := func(it treeItem[K]) treeItem[K] { return it }
		o := ui.OutlineTable(f.roots, same, f.children, columns, cell).Expanded(t.open.shown.keys()).Select(t.cursor)
		o.RowLabel(t.labelOf).Skip(func(it treeItem[K]) bool { return it.head == waitRow }).ReadInside().IndentGap(c.Theme().Space(1))
		o.BeforePress(func() { f.press(true) }) // a click on what the window shows chosen is no change to ui
		o.ChooseOneAsMany(noLine[K]())          // Shift, Cmd+A and Cmd-click as the fork's tree
		o.EditOnTheText()                       // a slow click edits on the node's text, as the fork's
		o.AltOpensAll()                         // Shift-click on an arrow opens the node alone, as the fork's
		o.KeepLookInactive()                    // not gray in an inactive window, as the fork's
		o.HeaderCell(func(cell ui.Element, _ int) { headerLook(c, cell) })
		if lookOf(skinhook.KindGridHeader) != nil {
			o.ColumnsToEdge() // the header's ground ends at the table's edge
		}
		if tk, scale := skinOf(c); tk != nil {
			// Rows the skin's height, as the fork's, not the table's 32.
			o.RowHeight(tk.RowHeight*scale).LeastHeights(tk.RowHeight*scale, tk.HeaderHeight*scale)
			// The skin's chosen row while the tree has the focus, light or
			// dark as the theme turns; without the focus, ui's gray.
			light, dark := skinhook.Get(false), skinhook.Get(true)
			if light == nil || dark == nil {
				light, dark = tk, tk
			}
			o.RowLook(style.Attr{}, tk.RowHover, style.Background(style.LightDark(light.RowSelected, dark.RowSelected)),
				style.TextColor(style.LightDark(skinhook.RowText(light), skinhook.RowText(dark))))
		}
		mu.Lock()
		activate := t.onActivate != nil
		mu.Unlock()
		if activate {
			o.OnActivate(t.activated)
		}
		f.name, f.draft, f.resume = o.SetRowName, o.ChosenDraft, o.EditChosenFrom
		f.place = func() any { return o.Place() }
		f.setPlace = func(v any) {
			if p, ok := v.(ui.TablePlace[treeItem[K]]); ok { // not a place without columns
				o.SetPlace(p)
			}
		}
		return o.Element
	}
}
