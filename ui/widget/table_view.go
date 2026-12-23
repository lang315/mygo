package widget

import (
	"maps"
	"slices"
	"strconv"

	"github.com/egoist/mygo/internal/i18nlink"
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// lineKey tells the lines of a grid apart: a row by its key, and a group's
// header by the number of its title, from 1.
type lineKey[K comparable] struct {
	k    K
	head int32
}

// gridFrame is a grid as a window shows it: the lines of the last change the
// window took, whatever goroutines deleted or reordered since, and what its
// rows in view show. ui's Table shows it, making the rows in view and
// choosing among the lines; the source's order is the grid's TableView's.
//
// It lives on the window's thread, which alone changes it. What others read
// (Selected, a test) and what reads a row, which UpdateRow changes in place,
// is under mu.
type gridFrame[T any, K comparable] struct {
	t     *DataGridViewWidget[T, K]
	c     *ui.Context
	tb    *ui.TableElement[int, lineKey[K]]
	shape gridShape // what it was made for
	// kept is the place of a ListView's views that came to it (keep).
	kept viewPlace[K]
	// view is the element of the rows, which takes the focus; keys, in a
	// view that is not a table, returns the keys it moves from.
	view ui.Element
	keys func() ui.ChoiceKeys[lineKey[K]]
	give func(ui.ChoiceKeys[lineKey[K]])

	// rows are the source's, and order the lines: the place in rows of a row,
	// or -1-g for the header of the group g of groups. ui holds order, so the
	// next ones are made in spare; moved wakes it.
	rows         []T
	order, spare []int
	groups       ui.TableGroups
	moved        *ui.Signal[int]
	// version and removed are the view's version and the source's removedSeq
	// the lines are of.
	version, removed uint64
	made             bool
	// shut says which of groups are folded, their rows not among the lines,
	// nil while none is; folds is the fold's gen the lines are of.
	shut     []bool
	folds    uint64
	filtered bool // a filter hid rows, or may have
	// titles numbers the groups' titles, for the keys of their headers.
	titles map[string]int32
	near   int // the group of the line asked last: see locate

	// lines are the rows in view and near it, by key, and last the one its
	// cells are being made for.
	lines  map[lineKey[K]]*gridLine[T, K]
	last   *gridLine[T, K]
	lastOf int // the line's item, while the rows are these

	// What the user changes in ui: by and first are the sort, with several
	// columns and with one, layout the columns'. given are the values the
	// widget gave them last, which tell a change of the user's.
	by      *ui.Signal[[]ui.SortOrder]
	first   *ui.Signal[ui.SortOrder]
	layout  *ui.Signal[ui.TableLayout]
	givenBy []ui.SortOrder
	givenL  ui.TableLayout

	all     *ui.Signal[ui.CheckState] // the header's check box
	follows bool                      // the table follows its end

	// editing is the widget's, as the frame was made, edits the columns that
	// edit, and column the title of the current cell's.
	editing *cellEditing[T, K]
	edits   []bool
	column  *ui.Signal[string]

	// vis are the grid's columns shown, as the frame was made, after the check
	// boxes' column and the index column where it has them.
	vis              []int
	checks, numbered bool
	drag             rowsDrag
	tallHead         bool    // the header has the auto filter row under its titles
	high             float32 // SetRowHeight's, 0 for rows as high as their cells

	// sums moves as the totals of the columns and the groups do, whose gens
	// are sumGen (gridFooter, gridGroupSums).
	sums   *ui.Signal[int]
	sumGen uint64
	// look styles the cell made last, nil for none of its own (statusHook).
	look func() style.Attr
	// over, set while a cell is made, says whether its format colors the text,
	// which wins over Column.Color.
	over func() bool
}

// gridLine is a line ui made the row of.
type gridLine[T any, K comparable] struct {
	key  lineKey[K]
	r    *T // nil for a header
	ver  uint64
	tick *ui.Signal[int] // moves as what its cells show does
	// pos is the place of the row among those shown, from 0, where the cells
	// print it, and checked whether it is checked, where they show it.
	pos     *ui.Signal[int]
	checked *ui.Signal[bool]
	edit    *ui.Signal[*editCore] // the edit of one of its cells, where they edit
}

// gridShape is what the elements of a grid are made for: a change of it makes
// them again, where any other change only moves what they follow.
type gridShape struct {
	made    int // remade counts the setters that change it
	grouped bool
	drag    rowsDrag
	skin    int
	scale   float32 // the OS's text scale, which sizes the rows and the icons
	mode    ViewMode
}

// remade has the windows make the grid again: its columns, or what its rows
// are made of. Under mu.
func (t *DataGridViewWidget[T, K]) remade() { t.made++ }

func (t *DataGridViewWidget[T, K]) shape() gridShape {
	s := gridShape{made: t.made, grouped: t.groupBy != nil, mode: t.mode}
	if t.handDrag != nil {
		s.drag = t.drags()
	}
	return s
}

// table makes the ui table of the grid, and what goes with it. What shape says
// is read of it alone: a setter called since it was taken makes the next one.
func (t *DataGridViewWidget[T, K]) table(c *ui.Context, shape gridShape) {
	f := &gridFrame[T, K]{t: t, c: c, shape: shape, moved: ui.NewSignal(0), lines: map[lineKey[K]]*gridLine[T, K]{}, titles: map[string]int32{},
		by:     ui.NewSignalFunc(nil, slices.Equal[[]ui.SortOrder]),
		first:  ui.NewSignal(ui.SortOrder{}),
		layout: ui.NewSignalFunc(ui.TableLayout{}, ui.TableLayout.Equal),
		all:    ui.NewSignal(ui.CheckOff)}
	f.sums = ui.NewSignal(0)
	p := t.follow(c)
	// The rows shown until now, which go once these are made.
	was := t.frame
	focused := was != nil && was.c == c && was.view != (ui.Element{}) && was.view.Focused()
	f.measure(f.indexKey()) // before the columns are made
	mu.Lock()
	t.frame = f
	cols := t.uiColumns()
	t.columns = cols
	checks, numbered, multi := t.checks, t.numbered, t.multiSort
	f.vis, f.checks, f.numbered = t.visCols, checks, numbered
	status, sums, groupSums, empty := t.statusHook, t.footer, t.groupSums, t.withEmpty
	filterHead, filterStrip := t.filterHead, t.filterStrip
	f.tallHead = t.tallHead
	headMenu, hints, handDrag := t.headMenu, t.hints, t.handDrag
	hinted := hints || slices.ContainsFunc(t.cols, func(cl Column[T]) bool { return cl.Hint != nil })
	f.drag = shape.drag
	still, follows := t.fixedCols, t.follows
	f.high = t.rowHeight
	grid := t.grid
	if f.editing = t.editing; t.icons != nil { // a ListView never edits
		f.editing = nil
	}
	if f.editing != nil {
		for i := range t.cols {
			f.edits = append(f.edits, t.cols[i].edit != nil)
		}
	}
	icons, cells := t.icons, t.cells
	measuring := windows[c].measuring
	mu.Unlock()
	f.update()
	if shape.mode != ViewDetails && icons != nil {
		icons(f)
		f.follow(p)
		if focused {
			f.view.Focus(ui.FocusOptions{PreventScroll: true})
		}
		return
	}

	if checks {
		// The width of 1.0's check boxes and the cells' padding, as ui's
		// tables had it.
		cols = append([]ui.TableColumn{{ID: checkColumn, Width: c.Theme().Space(8), Align: style.Center, Fixed: true, RowHeader: cells != nil, Frozen: len(cols) > 0 && cols[0].Frozen}}, cols...)
	}
	// In a box of its own, the empty state goes over it.
	var box ui.Element
	if empty != nil {
		box = ui.Column().Style(style.Grow(1))
	}
	in := func(fn func()) {
		if empty != nil {
			box.Children(fn)
		} else {
			fn()
		}
	}
	var tb *ui.TableElement[int, lineKey[K]]
	cell := func(item int, col int) {
		f.look = nil
		if item < 0 {
			f.groupCell(item)
			return
		}
		ci, ok := f.columnOf(col)
		switch {
		case !ok:
			f.checkCell(item, t.firstShown)
		case status != nil:
			f.look = status(f, f.line(item), ci, func() { f.cell(item, ci) })
		default:
			f.cell(item, ci)
		}
	}
	in(func() {
		tb = ui.Table(func() []int {
			f.moved.Get()
			if measuring { // a window fitted to its content counts a few rows
				return f.order[:min(len(f.order), fitRows)]
			}
			return f.order
		}, f.keyOf, cols, cell)
	})
	tb.Style(style.Grow(1))
	f.tb, f.view = tb, tb.Rows.Element
	tb.KeepRows(f.placed).RowLabel(f.labelOf).SelectMany(t.chosen.shown.keys()).RecordKeys().Columns(f.layout).
		KeepOffset(true) // sorted again, the top row would take the view wherever it went
	if cells != nil {
		cells.frame(f)
	}
	if f.editing != nil {
		f.editing.frame(f)
	}
	if multi {
		tb.SortBy(f.by)
	} else {
		tb.Sort(f.first)
	}
	if shape.grouped {
		tb.Header(func(item int) bool { return item < 0 })
		if groupSums != nil {
			f.groupTotals(groupSums)
		}
	}
	tb.RowHeight(f.high)
	tb.ColumnsMovable(!still)
	if handDrag != nil {
		handDrag(f)
	}
	if f.follows = follows; follows {
		tb.Rows.FollowEnd()
	}
	tb.HeaderCell(func(cell ui.Element, col int) {
		f.headerCell(cell)
		ci, ok := f.columnOf(col)
		if !ok {
			cell.Style(style.Gap(0)) // beside an empty title
			cell.Role(ui.RoleGroup)  // no column header: Check all is a check box, as on the fork
			f.checkAllCell()
		} else if filterHead != nil {
			filterHead(f, cell, ci)
		}
	})
	tb.TabRowsFirst()
	f.dress(grid)
	if status != nil {
		tb.RowCell(func(cell ui.Element, _ int) {
			if f.look != nil {
				cell.Style(style.Dynamic(f.look))
			}
		})
	}
	if hinted {
		tb.RowCell(func(cell ui.Element, col int) { f.hint(cell, col, hints) })
	}
	if headMenu != nil {
		tb.HeaderMenu(func(m *ui.Menu, col int) { headMenu(f, m, col) })
	}
	tb.OnChange(f.userChanged)
	f.follow(p)
	if numbered {
		ui.Watch(f.indexKey, func(k, _ indexKey) {
			f.measure(k)
			mu.Lock()
			t.columns = t.uiColumns()
			w := t.columns[0].Width
			mu.Unlock()
			j := 0
			if checks {
				j = 1
			}
			tb.SetColumnWidth(j, w)
		})
	}
	t.events(f)
	keep(t, "place", func() any {
		p := tb.Place()
		if t.icons == nil {
			return p
		}
		return viewPlace[K]{details: &p, list: f.kept.list, keys: p.Keys(), mode: ViewDetails}
	}, func(v any) {
		switch p := v.(type) {
		case ui.TablePlace[lineKey[K]]:
			tb.SetPlace(p)
		case viewPlace[K]: // of a ListView
			f.kept = p
			if p.details != nil {
				tb.SetPlace(*p.details)
			}
			tb.Rows.SetChoiceKeys(p.keys)
		}
	})
	if focused {
		tb.Rows.Focus(ui.FocusOptions{PreventScroll: true}) // now, for a key that comes before the next frame
	}
	if empty != nil {
		in(func() { empty(f) })
	}
	if sums != nil {
		f.footer(sums)
	}
	if filterStrip != nil {
		filterStrip()
	}
}

// viewPlace is what a view of a ListView keeps across a move and a change of
// view: where Details is scrolled, and the icon views, which share one place
// by its first item, as the fork's, each kept while the other shows; the view
// it was, mode; and the keys it moves from, which the other views take on.
type viewPlace[K comparable] struct {
	details *ui.TablePlace[lineKey[K]]
	list    *ui.ListPlace
	keys    ui.ChoiceKeys[lineKey[K]]
	mode    ViewMode
}

// follow has f take the changes of the grid as the widget's place p moves, or
// the language.
func (f *gridFrame[T, K]) follow(p *place) {
	type change struct {
		ver      [2]int // and an image list's change, which is no widget's
		locale   string // the panel's words are in the app's language
		catalogs uint64
	}
	c, t := f.c, f.t
	ver := followImages(c, p, func() bool { return t.images != nil })
	ui.Watch(func() change { return change{ver(), c.Locale(), i18nlink.CatalogVersion.Load()} }, func(_, _ change) { f.update() })
}

// checkColumn is the ID of the column of check boxes, which no title is.
const checkColumn = "\x00check"

// ownColumns returns l without the column of check boxes, which ui places and
// the app knows nothing of.
func ownColumns(l ui.TableLayout) ui.TableLayout {
	if i := slices.Index(l.Order, checkColumn); i >= 0 {
		l.Order = slices.Delete(slices.Clone(l.Order), i, i+1)
	}
	if _, ok := l.Widths[checkColumn]; ok {
		l.Widths = maps.Clone(l.Widths)
		delete(l.Widths, checkColumn)
	}
	return l
}

// update takes the changes made to the grid since it last ran: the lines, if
// they moved, and what the rows in view show of theirs.
func (f *gridFrame[T, K]) update() {
	t := f.t
	var (
		moved   bool
		end     bool
		follows bool
		changed []lineKey[K]
		names   []string          // theirs
		checks  []*gridLine[T, K] // whose check is not what they show
		by      []ui.SortOrder
		layout  *ui.TableLayout
		all     ui.CheckState
		edit    func()
		fit     func()
		lead    *K
		sums    uint64
	)
	mu.Lock()
	gone := t.gone
	mu.Unlock()
	if gone && f.tb != nil {
		f.tb.Cursor() // has ui note where the row is the keys move from, if it went
	}
	func() {
		mu.Lock()
		defer mu.Unlock() // the program's column functions may panic
		t.sync()
		moved = f.take()
		ver, seq := t.view.Version(), t.src.seq
		if t.summarize != nil {
			sums = t.summarize(ver, seq)
		}
		if t.groupSums != nil {
			sums += t.groupSums.update(f.groups, ver, seq)
		}
		if f.shut != nil {
			t.fold.took(f)
		}
		if f.editing != nil {
			edit = f.editing.take(f)
		}
		for k, ln := range f.lines {
			if k.head != 0 {
				if v := f.headVersion(k); v != ln.ver {
					ln.ver, changed, names = v, append(changed, k), append(names, f.headText(k))
				}
				continue
			}
			i, ok := t.src.index[k.k]
			if !ok {
				continue // ui drops it as it places the rows
			}
			ln.r = &f.rows[i]
			if v := t.rowVersion(k.k, i); v != ln.ver {
				ln.ver, changed, names = v, append(changed, k), append(names, f.label(i))
			}
			if ln.checked != nil && ln.checked.Peek() != t.checked.value.Has(k.k) {
				checks = append(checks, ln)
			}
		}
		by = t.sort.value
		if f.tb != nil && !windows[f.c].measuring {
			end, t.toEnd = t.toEnd, false
		}
		if l := t.layout; !l.Equal(f.givenL) {
			layout = &l
		}
		follows = t.follows
		if t.hasLead {
			if f.give != nil {
				k := t.lead
				lead = &k
			}
			t.hasLead = false
		}
		if t.fit != nil {
			fit = t.fit(f)
		}
		t.checked.changed, t.checked.dirty, t.gone = t.checked.changed[:0], false, false // the rows read value
		if t.checks {
			switch n := t.shownCount(&t.checked.value); {
			case f.shut != nil:
				all = t.fold.checkState(f)
			case n == 0:
			case n >= t.view.Len():
				all = ui.CheckOn
			default:
				all = ui.CheckMixed
			}
		}
	}()
	t.chosen.bind()
	if moved {
		bump(f.moved)
	}
	if sums != f.sumGen {
		f.sumGen = sums
		bump(f.sums)
	}
	if f.tb != nil && follows != f.follows {
		f.follows = follows
		f.tb.FollowsEnd(follows)
	}
	if end {
		f.tb.Rows.ScrollToEnd()
	}
	if lead != nil {
		k := lineKey[K]{k: *lead}
		f.give(ui.ChoiceKeys[lineKey[K]]{Cursor: k, Pivot: k, HasCursor: true, HasPivot: true})
	}
	if edit != nil {
		if moved {
			f.c.Post(edit) // once ui has the lines
		} else {
			edit()
		}
	}
	if fit != nil {
		f.c.Post(fit)
	}
	for i, k := range changed {
		bump(f.lines[k].tick)
		if f.tb != nil {
			f.tb.SetRowName(k, names[i])
		}
	}
	for _, ln := range checks {
		ln.checked.Set(!ln.checked.Peek())
	}
	f.all.Set(all)
	f.givenBy = by
	f.by.Set(by)
	var first ui.SortOrder
	if len(by) > 0 {
		first = by[0]
	}
	f.first.Set(first)
	if layout != nil {
		f.givenL = *layout
		f.layout.Set(*layout)
	}
	locale := f.c.Locale()
	locked(func() {
		if t.panel != nil {
			t.counts(locale)
		}
	})
}

// take makes the lines those of the view, and reports whether they moved.
// Under mu, after sync.
func (f *gridFrame[T, K]) take() bool {
	v, s := f.t.view, f.t.src
	f.rows, f.last = s.rows, nil
	fold, folds := f.t.fold, uint64(0)
	if fold != nil {
		folds = fold.gen
	}
	if f.made && f.version == v.Version() && f.removed == s.removedSeq && f.folds == folds {
		return false
	}
	f.folds, f.shut = folds, nil
	f.made, f.version, f.removed, f.filtered = true, v.Version(), s.removedSeq, f.t.filter != nil
	next := slices.Grow(f.spare[:0], v.Places())
	f.groups = append(f.groups[:0], v.Groups()...)
	if len(f.groups) == 0 {
		next = v.AppendRows(next, 0, v.Len())
	}
	for g, group := range f.groups {
		if f.titles[group.Title] == 0 {
			f.titles[group.Title] = int32(len(f.titles) + 1)
		}
		next = append(next, -1-g)
		if fold != nil && fold.shut(group.Title) {
			if f.shut == nil {
				f.shut, f.filtered = make([]bool, len(f.groups)), true
			}
			f.shut[g] = true
			continue
		}
		next = v.AppendRows(next, group.Start, group.Start+group.Len)
	}
	f.order, f.spare = next, f.order
	return true
}

// keyOf is ui's key of a line.
func (f *gridFrame[T, K]) keyOf(item int) lineKey[K] {
	if item < 0 {
		return lineKey[K]{head: f.titles[f.groups[-1-item].Title]}
	}
	mu.Lock()
	defer mu.Unlock()
	return lineKey[K]{k: f.t.key(&f.rows[item])}
}

// labelOf is ui's RowLabel, the first column's text: it names a row's check
// box, and typing finds rows by it.
func (f *gridFrame[T, K]) labelOf(item int) string {
	mu.Lock()
	defer mu.Unlock()
	return f.label(item)
}

// label is labelOf under mu.
func (f *gridFrame[T, K]) label(item int) string {
	if item < 0 {
		g := f.groups[-1-item]
		return groupText(g.Title, g.Len)
	}
	if f.t.icons != nil && f.shape.mode != ViewDetails && len(f.t.cols) > 0 {
		return f.t.cols[0].Text(&f.rows[item]) // an icon's text, Details' columns hidden or not
	}
	if vis := f.t.visCols; len(vis) > 0 {
		return f.t.cols[vis[0]].Text(&f.rows[item])
	}
	return ""
}

// groupText is the text of a group's header, and its name for assistive
// technology.
func groupText(title string, n int) string { return title + " (" + strconv.Itoa(n) + ")" }

// line returns what the cells of the line item, being made, follow: the first
// of them makes it, and it goes with the row.
func (f *gridFrame[T, K]) line(item int) *gridLine[T, K] {
	if f.last != nil && f.lastOf == item {
		return f.last
	}
	k := f.keyOf(item)
	ln := f.lines[k]
	if ln == nil {
		ln = &gridLine[T, K]{key: k, tick: ui.NewSignal(0)}
		mu.Lock()
		if item < 0 {
			ln.ver = f.headVersion(k)
		} else {
			ln.r = &f.rows[item]
			ln.ver = f.t.rowVersion(k.k, item)
		}
		mu.Unlock()
		f.lines[k] = ln
		ui.OnCleanup(func() {
			if f.lines[k] == ln {
				delete(f.lines, k)
			}
			if f.last == ln {
				f.last = nil
			}
		})
	}
	f.last, f.lastOf = ln, item
	return ln
}

// placed is told of each row made and moved: what prints the place of a row
// follows it.
func (f *gridFrame[T, K]) placed(item int, i int) {
	if item < 0 {
		return
	}
	if ln := f.lines[f.keyOf(item)]; ln != nil && ln.pos != nil {
		switch {
		case f.shut != nil:
			i = f.t.fold.pos(f, i)
		case len(f.groups) > 0:
			i, _ = f.groups.PosOf(i)
		}
		ln.pos.Set(i)
	}
}

// headVersion is the version of what the header of key k shows. Under mu.
func (f *gridFrame[T, K]) headVersion(k lineKey[K]) uint64 {
	for _, g := range f.groups {
		if f.titles[g.Title] == k.head {
			v := uint64(g.Len) << 1
			if f.t.fold != nil && f.t.fold.shut(g.Title) {
				v++
			}
			return v
		}
	}
	return 0
}

// headText is the text of the header of key k.
func (f *gridFrame[T, K]) headText(k lineKey[K]) string {
	for _, g := range f.groups {
		if f.titles[g.Title] == k.head {
			return groupText(g.Title, g.Len)
		}
	}
	return ""
}

// follow returns what read returns of the row of ln, under mu, for a binding
// of one of its cells.
func follow[T any, K comparable, V any](ln *gridLine[T, K], read func(r *T) V) func() V {
	return func() V {
		ln.tick.Get()
		mu.Lock()
		defer mu.Unlock()
		return read(ln.r)
	}
}

// checkCell makes the check box of a row, named after the row's text. It takes
// no focus: Space checks the rows chosen.
func (f *gridFrame[T, K]) checkCell(item int, text func(*T) string) ui.Element {
	ln, t := f.line(item), f.t
	k := ln.key
	mu.Lock()
	ln.checked = ui.NewSignal(t.checked.value.Has(k.k))
	mu.Unlock()
	return checkSized(f.c, ui.Checkbox(ln.checked, ""), ln.checked.Get).Label(follow(ln, func(r *T) string {
		return "Check " + text(r)
	})).TabStop(false).KeepFocus().OnChange(func() { t.toggleCheck(k.k) })
}

// firstShown returns the text of r in the first column shown.
func (t *DataGridViewWidget[T, K]) firstShown(r *T) string {
	if vis := t.visCols; len(vis) > 0 {
		return t.cols[vis[0]].Text(r)
	}
	return ""
}

// checkAllCell makes the header's check box, which checks the rows shown.
func (f *gridFrame[T, K]) checkAllCell() {
	checkSized(f.c, ui.CheckboxState(f.all, ""), func() bool { return f.all.Get() != ui.CheckOff }).Label("Check all").TabStop(false).KeepFocus().OnPress(pressed(f.c)).OnChange(func() {
		f.t.checkRows(0, len(f.order)-1, f.all.Peek() == ui.CheckOn)
	})
}

// groupCell makes the header of a group, which spans the columns.
func (f *gridFrame[T, K]) groupCell(item int) {
	ln := f.line(item)
	if fold := f.t.fold; fold != nil && fold.on {
		fold.head(f, ln)
		return
	}
	groupHeader(func() string { ln.tick.Get(); return f.headText(ln.key) }, nil)
}

// cell makes what the cell of the row item shows in column ci, -1 for the index
// column.
func (f *gridFrame[T, K]) cell(item, ci int) {
	if ci < 0 {
		f.indexCell(f.line(item))
		return
	}
	f.t.cellContent(f, f.line(item), ci)
}

// indexCell makes the text of the index column.
func (f *gridFrame[T, K]) indexCell(ln *gridLine[T, K]) {
	mu.Lock()
	bySource := f.t.bySource
	mu.Unlock()
	if bySource {
		ui.Text(follow(ln, func(*T) string { return strconv.Itoa(f.t.src.index[ln.key.k] + 1) })).Style(style.SingleLine(true))
		return
	}
	ln.pos = ui.NewSignal(0)
	ui.Text(func() string { return strconv.Itoa(ln.pos.Get() + 1) }).Style(style.SingleLine(true))
}

// hint gives the cell in column col of the row made last its tooltip: the
// column's Hint, or with full its text while its column cuts it, which a badge
// does not take.
func (f *gridFrame[T, K]) hint(cell ui.Element, col int, full bool) {
	ci, ok := f.columnOf(col)
	ln := f.last
	if !ok || ci < 0 || ln == nil || ln.key.head != 0 {
		return
	}
	cl := &f.t.cols[ci]
	if cl.Hint != nil {
		cell.Tooltip(follow(ln, cl.Hint))
	}
	if full && cl.Badge == nil {
		cell.TooltipTruncated()
	}
}

// userChanged takes what the user changed in ui: the sort, the columns or the
// choice of rows.
func (f *gridFrame[T, K]) userChanged() {
	t := f.t
	by := f.by.Peek()
	if o := f.first.Peek(); !t.multiSorts() {
		if by = nil; o.Column != "" {
			by = []ui.SortOrder{o}
		}
		if len(f.givenBy) > 0 && o == f.givenBy[0] {
			by = f.givenBy // the others stay
		}
	}
	layout := ownColumns(f.layout.Peek())
	sorted, arranged := !slices.Equal(by, f.givenBy), !layout.Equal(f.givenL)
	f.givenBy, f.givenL = by, layout
	lead, _ := f.lead()
	locked(func() {
		if sorted {
			t.sort.value = by
			t.changed()
		}
		if arranged {
			t.arranged(layout)
		}
		t.commitLocked(&t.chosen, lead)
	})
}

// lead returns the key of the row the keys move from.
func (f *gridFrame[T, K]) lead() (k lineKey[K], ok bool) {
	if f.tb == nil {
		ks := f.keys()
		return ks.Cursor, ks.HasCursor
	}
	if i, ok := f.tb.Cursor(); ok {
		return f.keyOf(f.order[i]), true
	}
	return k, false
}

// locate returns the place among the rows shown, and the group, of the line at
// row; the place is -1 for a header. A frame asks for its lines in order, so it
// tries the group of the line asked last before it searches.
func (f *gridFrame[T, K]) locate(row int) (pos, group int) {
	gs := f.groups
	if k := f.near; k < len(gs) && gs[k].Start+k <= row && (k+1 == len(gs) || row < gs[k+1].Start+k+1) {
		if row == gs[k].Start+k {
			return -1, k
		}
		return row - k - 1, k
	}
	pos, group = gs.PosOf(row)
	f.near = max(group, 0)
	return pos, group
}

// rowAt returns the row of the line at row, nil for a header or none. Under mu.
func (f *gridFrame[T, K]) rowAt(row int) *T {
	if f == nil || row < 0 || row >= len(f.order) || f.order[row] < 0 {
		return nil
	}
	return &f.rows[f.order[row]]
}

// shownKeys is the set of the lines ui shows chosen, which ui changes as the
// user chooses: on the window's thread, as every set of ui's.
type shownKeys[K comparable] struct {
	set *ui.Set[lineKey[K]]
	// rev and n are the revision of set and how many keys it had when the
	// widget last read or wrote it.
	rev uint64
	n   int
}

// keys returns the set to give ui.
func (s *shownKeys[K]) keys() *ui.Set[lineKey[K]] {
	if s.set == nil {
		s.set = ui.NewSet[lineKey[K]]()
	}
	return s.set
}

func (s *shownKeys[K]) Has(k K) bool { return s.keys().PeekHas(lineKey[K]{k: k}) }
func (s *shownKeys[K]) Len() int     { return s.keys().PeekLen() }
func (s *shownKeys[K]) Add(k K)      { s.keys().Add(lineKey[K]{k: k}) }
func (s *shownKeys[K]) Clear()       { s.keys().Clear() }

// All returns the keys of the set.
func (s *shownKeys[K]) All() func(yield func(K) bool) {
	return func(yield func(K) bool) {
		for _, k := range s.keys().PeekKeys() {
			if !yield(k.k) {
				return
			}
		}
	}
}

// seen notes the set as the widget's own.
func (s *shownKeys[K]) seen() { s.rev, s.n = reactive.SetRevision(s.keys()), s.Len() }

// toggled reports whether the user only added lead to the set, or took it out,
// since the widget last saw it.
func (s *shownKeys[K]) toggled(lead K) bool {
	d := -1
	if s.Has(lead) {
		d = 1
	}
	return reactive.SetRevision(s.keys()) == s.rev+1 && s.Len() == s.n+d
}
