package widget

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

type shortcut struct {
	key  ui.Key
	mods ui.Modifiers
	fn   func()
}

// OnActivate runs fn with the key of a row double-clicked, or chosen when
// Enter is pressed.
func (t *DataGridViewWidget[T, K]) OnActivate(fn func(k K)) *DataGridViewWidget[T, K] {
	t.change(func() { t.onActivate = fn; t.remade() })
	return t
}

// OnKey runs fn when key is pressed with mods while the table has the
// keyboard focus. Each call adds a key. Space without mods stays the check
// boxes' in a table with a CheckboxColumn, and runs OnCheck.
func (t *DataGridViewWidget[T, K]) OnKey(key ui.Key, mods ui.Modifiers, fn func()) *DataGridViewWidget[T, K] {
	t.change(func() { t.shortcuts = append(t.shortcuts, shortcut{key, mods, fn}); t.remade() })
	return t
}

// ContextMenu shows items when rows are right-clicked, or the menu key is
// pressed on them, and only then. An item's OnClick reads the rows from
// Selected.
func (t *DataGridViewWidget[T, K]) ContextMenu(items ...MenuItem) *DataGridViewWidget[T, K] {
	t.change(func() { t.menu = items; t.remade() })
	return t
}

// OnCheck runs fn on the event goroutine with the key of a row the user
// checked or unchecked, and whether it is checked (WinForms' ItemCheck): a
// click on the row's box or Space, and the header's box, once for each row it
// flips. SetChecked and the other setters do not run it.
func (t *DataGridViewWidget[T, K]) OnCheck(fn func(k K, on bool)) *DataGridViewWidget[T, K] {
	t.change(func() { t.onCheck = fn })
	return t
}

// ContextMenuFunc shows the items fn makes when rows are right-clicked, or
// the menu key is pressed on them: fn gets the keys of the rows selected at
// that moment, in the order shown. fn runs on the event goroutine, after
// the click and without the package's lock, so it may read the table
// (Selected, CountSelected, Row), take its time, or query a database; the
// menu opens where the user clicked when fn returns. It does not open if
// the user pressed a key or a button meanwhile, if another right-click
// came (the latest wins), or if fn returns no items. An item's OnClick
// runs on the event goroutine, as for ContextMenu, which ContextMenuFunc
// replaces when both are set.
func (t *DataGridViewWidget[T, K]) ContextMenuFunc(fn func(selected []K) []MenuItem) *DataGridViewWidget[T, K] {
	t.change(func() { t.menuFunc = fn; t.remade() })
	return t
}

// OnColumnsChange runs fn with the columns' layout after the user
// resizes, moves or fits a column: once a frame while a column is dragged.
// Keep it to give SetColumnsLayout.
func (t *DataGridViewWidget[T, K]) OnColumnsChange(fn func(ui.TableLayout)) *DataGridViewWidget[T, K] {
	t.change(func() { t.onColumns = fn })
	return t
}

// SetColumnsLayout arranges the columns as l, which OnColumnsChange gave:
// their order and widths by title ("#" for the index column).
func (t *DataGridViewWidget[T, K]) SetColumnsLayout(l ui.TableLayout) *DataGridViewWidget[T, K] {
	t.change(func() { t.layout = l })
	return t
}

// FollowEnd, when on, starts the table at its end and keeps the end in view as
// rows are added or grow while it shows it, as a log does: scrolling away from
// the end stops following it, and scrolling back to it follows again. It
// starts the table at its end only before its first frame; one already shown
// stays where it is, and ScrollToEnd takes it to the end.
func (t *DataGridViewWidget[T, K]) FollowEnd(on bool) *DataGridViewWidget[T, K] {
	t.change(func() { t.follows = on })
	return t
}

// ScrollToEnd scrolls the table to its last row, at the next frame, where
// FollowEnd follows it again.
func (t *DataGridViewWidget[T, K]) ScrollToEnd() *DataGridViewWidget[T, K] {
	t.change(func() { t.toEnd = true })
	return t
}

// CopyFunc sets what the table copies: fn gets the keys of the rows
// selected, in the order shown, and returns the text. Both Ctrl+C (Cmd+C)
// and the Edit menu's Copy use it, so they agree; without it, or with nil,
// they copy the cells of the rows, a line each, tab-separated. fn runs on
// the main thread, off the package's lock: it may call the table's getters,
// but should be quick.
func (t *DataGridViewWidget[T, K]) CopyFunc(fn func(selected []K) string) *DataGridViewWidget[T, K] {
	t.change(func() { t.copyFn = fn })
	return t
}

// SetClipboardCopy turns the table's copy on Ctrl+C (Cmd+C) and the Edit
// menu's Copy off, or back on; it is on by default.
func (t *DataGridViewWidget[T, K]) SetClipboardCopy(on bool) *DataGridViewWidget[T, K] {
	t.change(func() { t.noCopy = !on; t.remade() })
	return t
}

// OnSelectionChanged runs fn on the event goroutine after the set of rows
// Selected returns changes (WinForms' SelectionChanged): when the user
// chooses rows (a click, Shift or Ctrl with it, the keys, select all), when
// selected rows are deleted, and when a search hides or shows selected rows,
// a new search or rows that changed under one. Sorting, which only orders
// them, does not run it. Changes made before fn runs run it once. A change of
// the rows under a search is seen as the table next builds, or when Selected
// or Checked is read.
func (t *DataGridViewWidget[T, K]) OnSelectionChanged(fn func()) *DataGridViewWidget[T, K] {
	t.change(func() { t.onSelChanged, t.selSeen = fn, nil })
	return t
}

// selectionChanged posts OnSelectionChanged's fn, unless it is posted and has
// not run yet. Under mu.
func (t *DataGridViewWidget[T, K]) selectionChanged() {
	if t.onSelChanged == nil || t.selPending {
		return
	}
	t.selPending = true
	Post(func() {
		mu.Lock()
		fn := t.onSelChanged
		t.selPending = false
		mu.Unlock()
		if fn != nil {
			fn()
		}
	})
}

// copyChosen copies the rows chosen of those the window shows. On its thread.
func (t *DataGridViewWidget[T, K]) copyChosen(c *ui.Context) {
	rows, ok := t.chosenRows()
	if !ok {
		f := t.frame
		mu.Lock()
		for i := range f.order {
			if r := f.rowAt(i); r != nil && t.chosen.value.Has(t.key(r)) {
				rows = append(rows, i)
			}
		}
		mu.Unlock()
	}
	if len(rows) > 0 {
		c.WriteClipboard(t.copyRows(rows))
	}
}

// copyRows returns what the lines rows of those the window shows copy as: a
// text each, their cells apart by tabs, or what CopyFunc makes of their keys.
// On the window's thread, without mu.
func (t *DataGridViewWidget[T, K]) copyRows(rows []int) string {
	mu.Lock()
	if fn := t.copyFn; fn != nil {
		// The keys are read under mu, in a closure so that a panic of key
		// unlocks it; fn runs off the lock.
		keys := func() []K {
			defer mu.Unlock()
			keys := make([]K, 0, len(rows))
			for _, row := range rows {
				if r := t.frame.rowAt(row); r != nil {
					keys = append(keys, t.key(r))
				}
			}
			return keys
		}()
		return fn(keys)
	}
	defer mu.Unlock()
	if t.cells != nil {
		return t.cells.copy(t.frame, rows)
	}
	var lines []string
	for _, row := range rows {
		r := t.frame.rowAt(row)
		if r == nil {
			continue
		}
		cells := make([]string, len(t.visCols))
		for j, i := range t.visCols {
			cells[j] = t.cols[i].Text(r)
		}
		lines = append(lines, strings.Join(cells, "\t"))
	}
	return strings.Join(lines, "\n")
}

// events gives f what the user does with the rows. On the window's thread.
func (t *DataGridViewWidget[T, K]) events(f *gridFrame[T, K]) {
	mu.Lock()
	activate, copies, checks := t.onActivate, !t.noCopy, t.checks
	var paste func(*gridFrame[T, K])
	if t.cells != nil {
		paste = t.cells.paste
	}
	var undo func(rows ui.Element) []string
	if t.editing != nil {
		undo = t.editing.undo
	}
	shortcuts, menu, menuFunc := t.shortcuts, t.menu, t.menuFunc
	mu.Unlock()
	rows := f.tb.Rows
	rows.BeforePress(f.pressed)
	if activate != nil {
		f.tb.OnActivate(func(item int) {
			if item >= 0 {
				k := f.keyOf(item).k
				Post(func() { activate(k) })
			}
		})
	}
	commands := []string{"selectAll"}
	if copies {
		commands = append(commands, "copy")
		rows.OnShortcut(ui.Cmd, ui.KeyC, func() { t.copyChosen(f.c) })
	}
	if paste != nil {
		commands = append(commands, "paste")
		rows.OnShortcut(ui.Cmd, ui.KeyV, func() { paste(f) })
	}
	if undo != nil {
		commands = append(commands, undo(rows.Element)...)
	}
	rows.EditCommands(commands...)
	for _, sc := range shortcuts { // before ui's keys and the grid's
		rows.OnShortcut(sc.mods, sc.key, func() { Post(sc.fn) })
	}
	if checks { // before the app's: Space is the boxes'
		rows.OnShortcut(0, ui.KeySpace, func() { t.checkChosen() })
	}
	if menuFunc != nil {
		f.tb.RowMenu(func(m *ui.Menu, item int) { t.lateMenu(f, m, item, menuFunc) })
	} else if len(menu) > 0 {
		f.tb.RowMenu(func(m *ui.Menu, item int) {
			if item >= 0 {
				buildMenu(m, menu)
			}
		})
	}
	t.listMenu(f, rows.Element, menu, menuFunc)
}

// belowRows is the item of lateMenu for a right-click below the rows.
const belowRows = math.MinInt

// listMenu gives the list el, below and beside its rows, the menu of the rows
// chosen, as the fork's: a right-click there opens it.
func (t *DataGridViewWidget[T, K]) listMenu(f *gridFrame[T, K], el ui.Element, menu []MenuItem, menuFunc func([]K) []MenuItem) {
	switch {
	case menuFunc != nil:
		el.ContextMenu(func(m *ui.Menu) { t.lateMenu(f, m, belowRows, menuFunc) })
	case len(menu) > 0:
		el.ContextMenu(func(m *ui.Menu) { buildMenu(m, menu) })
	}
}

// pressed has the window take what setters changed before a press on a row, as
// pressed(c) does for other controls. A change that makes the grid again waits
// for the frame, as it would take the row pressed away: the press then starts
// from the rows chosen now alone.
func (f *gridFrame[T, K]) pressed() {
	t, win := f.t, windowOf(f.c)
	mu.Lock()
	now := t.shape()
	now.skin, now.scale = f.shape.skin, f.shape.scale
	again := now != f.shape || win.skinMoved
	mu.Unlock()
	if again {
		t.chosen.bind()
		return
	}
	win.catchUp()
}

// lateMenu fills the menu of the line item for ContextMenuFunc. The build that
// opens the menu posts fn, with the keys of the rows chosen; the one that
// follows fn's return (Menu.Later) makes the items. On the window's thread.
func (t *DataGridViewWidget[T, K]) lateMenu(f *gridFrame[T, K], m *ui.Menu, item int, fn func([]K) []MenuItem) {
	if item < 0 && item != belowRows {
		return // a group's header
	}
	if open := m.Later(); open != nil {
		// The right-click chose its row in ui's set: take it now, not in a
		// later event, which may come while fn runs and would replace what fn
		// set with SetSelected.
		f.userChanged()
		var k K
		if item >= 0 {
			k = f.keyOf(item).k
		}
		mu.Lock()
		ks := t.shown(&t.chosen.value) // below the rows: those chosen
		if item >= 0 && !t.chosen.value.Has(k) {
			ks = []K{k}
		}
		t.lateSeq++
		seq := t.lateSeq
		mu.Unlock()
		Post(func() {
			items := fn(ks)
			mu.Lock()
			latest := seq == t.lateSeq
			if latest {
				t.late = items
			}
			mu.Unlock()
			if latest && len(items) > 0 {
				open()
			}
		})
		return
	}
	mu.Lock()
	items := t.late
	mu.Unlock()
	buildMenu(m, items)
}

// arranged takes the columns' layout the user gave them. Under mu.
func (t *DataGridViewWidget[T, K]) arranged(l ui.TableLayout) {
	t.keepHidden(&l)
	t.layout = l
	if fn := t.onColumns; fn != nil {
		Post(func() { fn(l) })
	}
}

// checkChosen checks the rows chosen that show, or unchecks them when all are
// checked, as Space does.
func (t *DataGridViewWidget[T, K]) checkChosen() {
	locked(func() {
		ks := t.shown(&t.chosen.value)
		if t.fold != nil {
			ks = t.fold.unfolded(ks) // the user sees what it checks
		}
		on := slices.ContainsFunc(ks, func(k K) bool { return !t.checked.value.Has(k) })
		ks = slices.DeleteFunc(ks, func(k K) bool { return t.checked.value.Has(k) == on })
		for _, k := range ks {
			t.checked.set(k, on)
		}
		if on {
			t.fireCheck(ks, nil)
		} else {
			t.fireCheck(nil, ks)
		}
		t.changed()
	})
}

// keepHidden puts the hidden columns back into l.Order, where ui, which
// knows the columns shown only, left them out: each after the column it
// followed before. Under mu.
func (t *DataGridViewWidget[T, K]) keepHidden(l *ui.TableLayout) {
	var hidden []string
	for _, cl := range t.cols {
		if cl.Hidden && !slices.Contains(hidden, cl.Title) && !slices.Contains(l.Order, cl.Title) {
			hidden = append(hidden, cl.Title)
		}
	}
	if len(l.Order) == 0 || len(hidden) == 0 {
		return
	}
	prev := t.layout.Order
	if len(prev) == 0 {
		if t.numbered {
			prev = append(prev, "#")
		}
		for _, cl := range t.cols {
			prev = append(prev, cl.Title)
		}
	}
	after := map[string]string{} // a hidden title: the title before it in prev
	last := ""
	for _, id := range prev {
		if slices.Contains(hidden, id) {
			after[id] = last
		} else {
			last = id
		}
	}
	out := make([]string, 0, len(l.Order)+len(hidden))
	put := func(anchor string) {
		for _, h := range hidden {
			if a, ok := after[h]; ok && a == anchor {
				out = append(out, h)
			}
		}
	}
	put("")
	for _, id := range l.Order {
		out = append(out, id)
		put(id)
	}
	for _, h := range hidden {
		if !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	l.Order = out
}
