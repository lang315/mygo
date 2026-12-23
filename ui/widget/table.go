package widget

import (
	"cmp"
	"iter"
	"slices"
	"strconv"
	"strings"
	"unsafe"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Column is a column of a table of rows of type T. Its functions get a
// pointer to a row and run under the package's lock, while the table
// builds, sorts or searches: they read the row and call no widget method.
type Column[T any] struct {
	// Title heads the column; it is also its ID in a ui.TableLayout.
	Title string
	// Text is what a cell shows. It is required.
	Text func(*T) string
	// Compare sorts by the column, as cmp.Compare does; nil compares Text.
	Compare func(a, b *T) int
	// Width and MinWidth are in DIPs; a Width of 0 shares the room left.
	Width, MinWidth float32
	Align           Align
	Sortable        bool
	// Filterable lists the column in the bottom panel's search.
	Filterable bool
	// Filter keeps a row for a search's keyword; nil keeps the rows whose
	// Text holds the keyword, whatever its case.
	Filter func(row *T, keyword string) bool
	// Spans, when set, makes the cell draw the spans it returns, as
	// Label.Rich does, in place of Text, which still sorts, searches and
	// copies, and names the row; assistive technology reads the cell as
	// its spans' text. On a selected row the spans' text takes the
	// selection's color, but their backgrounds stay, as badges do; that
	// copies the spans of each cell drawn, so keep them with the rows if
	// you can. A nil or empty result draws Text. It runs under the
	// package's lock, once for each cell drawn.
	Spans func(*T) []ui.Span
	// Color is the color of the text; nil, or a zero Color, keeps the
	// theme's, as does a selected row.
	Color func(*T) style.Color
	// Image shows before the text, 16 DIPs square; nil for none.
	Image func(*T) *ui.Bitmap
	// Frozen pins the column at the table's start while the others scroll
	// sideways, as ui.TableColumn.Frozen: only a run of Frozen columns
	// with a Width, from the first shown, pins. The index column pins with
	// a Frozen first column.
	Frozen bool
	// Hidden leaves the column out of the table at first, as WinForms'
	// Visible = false: SetColumnVisible shows it. A hidden column still
	// sorts the rows once they are sorted by it, and its Filterable
	// search works; it is not drawn, read by assistive technology or copied.
	Hidden bool
	// Badge, when set, draws the cell's Text as a badge of the status it
	// returns; StatusNone draws plain Text.
	Badge func(*T) Status
	// BadgeDetail, when set, is a StatusRunning badge's current step, drawn
	// after the pill in TextMuted, as BadgeWidget.SetDetail.
	BadgeDetail func(*T) string
	// Format, when set, styles the cell of a row: its fill, text color and
	// weight. A zero CellFormat keeps the cell's own look.
	Format func(*T) CellFormat
	// Summary, when set, gives the column a total in a row under the
	// table: it gets the rows the table shows (after its search), and
	// returns the text of the column's cell there. It runs when the rows
	// change, not in every frame, under the package's lock: it calls no
	// widget method.
	Summary func(rows iter.Seq[*T]) string
	// GroupSummary, when set, gives the column a total for each group
	// (SetGroupBy), shown in the group's header line under the column: it
	// gets the group's rows the table shows, and returns the text there. As
	// Summary, it runs when the rows change, not in every frame, under the
	// package's lock, and calls no widget method; without groups it does not
	// run.
	GroupSummary func(rows iter.Seq[*T]) string
	// Hint, when set, is the tooltip of the column's cells: the pointer
	// resting on a cell shows what it returns for the row. Empty means no
	// tooltip. It wins over SetCellHints' full text. It runs under the
	// package's lock as the cell is built: it calls no widget method.
	Hint func(r *T) string

	// edit is the column's *CellEditor[T] (EditColumn), held as an any so that
	// Column does not name the type.
	edit any
}

// IntColumn makes a sortable column of an int, right-aligned, whose Compare
// is by value (so 9 sorts before 10): the cell shows get(row) in decimal. Set
// its other fields, as Width is, on the Column it returns.
func IntColumn[T any](title string, width float32, get func(*T) int) Column[T] {
	return Column[T]{
		Title: title, Width: width, Align: End, Sortable: true,
		Text:    func(r *T) string { return strconv.Itoa(get(r)) },
		Compare: func(a, b *T) int { return cmp.Compare(get(a), get(b)) },
	}
}

// DataGridViewWidget shows rows of type T, each told apart by a key of type K,
// in columns that sort, for as many as a million rows. The rows are its
// source's (DataGridViewOf shares one between tables; DataGridView makes
// one of its own). A table shows in one window at a time.
type DataGridViewWidget[T any, K comparable] struct {
	common[DataGridViewWidget[T, K]]
	src     *RowSource[T, K]
	key     func(*T) K // src's
	link    *tableLink // what src knows of the table
	cols    []Column[T]
	columns []ui.TableColumn // the cols shown, after the index column if any
	visCols []int            // the indexes in cols of the columns shown: never changed, replaced
	view    *ui.TableView[T]
	filter  func(*T) bool // the view's, nil for none: the search's and the columns' filters (refilter)
	search  func(*T) bool // the bottom panel's search, nil for none
	// frame is the grid as the window showing it does, the last to have made it.
	// Under mu to set, on the window's thread to use.
	frame  *gridFrame[T, K]
	made   int  // counts what makes the elements again: see gridShape
	gone   bool // rows went since the window last took the changes: commits look for their keys only then
	resets int  // test hook: how often catchUp had the view start over
	// groupBy and groupOrder are SetGroupBy's and SetGroupOrder's.
	groupBy    func(*T) string
	groupOrder []string
	// posOf is each row's place in the view, -1 if hidden, as of
	// posVersion: Selected and Checked build it on first use.
	posOf                                   []int32
	posVersion                              uint64
	sort                                    sortOrders
	multiSort                               bool // SetMultiSort's
	chosen, checked                         keys[K]
	checks                                  bool // the check box column shows
	panel                                   *BoxWidget
	totalLabel, selectedLabel, checkedLabel *LabelWidget
	words                                   panelWords // what the panel's texts were worked out from
	column                                  *ComboBoxWidget
	keyword                                 *TextBoxWidget
	searchButton                            *ButtonWidget
	text                                    PanelText
	textSet                                 bool // PanelText was called: the words are the app's, not the language's
	beforeSearch                            func(column, keyword string)
	onActivate                              func(K)
	onColumns                               func(ui.TableLayout)
	shortcuts                               []shortcut
	menu                                    []MenuItem
	menuFunc                                func([]K) []MenuItem // ContextMenuFunc's
	lateSeq                                 int                  // the last right-click's that ran menuFunc
	late                                    []MenuItem           // what it made
	copyFn                                  func([]K) string     // CopyFunc's
	layout                                  ui.TableLayout       // SetColumnsLayout's, or the user's since, with the hidden columns
	numbered                                bool                 // the index column shows
	indexKey                                indexKey             // what indexWidth was measured for; zero before the first frame
	indexWidth                              float32              // the # column's width for the digits, before uiColumns applies its floor of 56
	bySource                                bool                 // it numbers the rows by their place in the source, and sorts by it
	noCopy                                  bool                 // SetClipboardCopy(false)
	onSelChanged                            func()               // OnSelectionChanged's
	selPending                              bool                 // a selection change is posted, not run yet
	// selSeen are the keys of the rows selected that a search showed, as of
	// the view's version selVersion, the selection's generation selGen and
	// the source's change selSeq; nil when not known (see watchSearch).
	selSeen                    map[K]struct{}
	selVersion, selGen, selSeq uint64

	// onCheck is OnCheck's: it gets the keys the user checked and unchecked.
	onCheck func(K, bool)

	// look versions how rows look, which the rows' own generations
	// (RowSource.Version) do not: a change of it has the cells in view show
	// theirs again. Under mu.
	look uint64
	// rowHeight and grid are SetRowHeight's and SetGridLines'; searchBox holds
	// the panel's search; shownN are its counts under a search.
	rowHeight float32
	grid      bool
	fixedCols bool // SetColumnsMovable(false)
	searchBox *BoxWidget
	shownN    shownCounts

	// editing is in-cell editing, nil in a table that never edits, and cells
	// the choice of cells (SelectCells), nil in one that chooses whole rows.
	editing *cellEditing[T, K]
	cells   *cellChoosing[T, K]

	// rowFormat is SetRowFormat's, and statusHook makes the cells of a grid with
	// badges or formats (enableStatus); boxes is a test hook, how many cells
	// showed one.
	rowFormat  func(*T) CellFormat
	statusHook func(f *gridFrame[T, K], ln *gridLine[T, K], ci int, content func()) func() style.Attr
	boxes      int
	// withEmpty shows SetEmptyState's over the table, nil for none.
	withEmpty func(f *gridFrame[T, K])
	// footer is the row of the columns' Summary texts, which summarize works
	// out, and groupSums the totals of the groups: nil without a Summary, or a
	// GroupSummary.
	footer    *gridFooter
	summarize func(ver, seq uint64) uint64
	groupSums *gridGroupSums
	// fold is the folding of the groups (table_fold.go), nil for a grid that
	// never asked for it.
	fold *gridFold[T, K]

	// Column filters (table_filter.go): flAny, a *gridFilters held as an any
	// so that a grid without filters does not link it, is made at the first
	// filter call, which sets withFilters (the search's filter with the
	// columns'). filterHead adds the filters' part to the header cell of a
	// column, in a header with a line of fields while tallHead is set, and
	// filterStrip makes the filter panel.
	flAny       any
	withFilters func(search func(*T) bool) func(*T) bool
	filterHead  func(f *gridFrame[T, K], cell ui.Element, ci int)
	filterStrip func()
	tallHead    bool
	// ranges are the columns' RangeFilter by index in cols, nil without one.
	ranges []*gridRange[T]
	// rangeCheck, set with them, asks the rows again as they change.
	rangeCheck func()

	// fits are the titles BestFit asked to fit, which fit, set with the first,
	// has ui do; headMenu is SetColumnChooser's menu of the header, and hints
	// SetCellHints'.
	fits     []string
	fit      func(f *gridFrame[T, K]) func()
	headMenu func(f *gridFrame[T, K], m *ui.Menu, col int)
	hints    bool

	// reorder is SetRowReorder's, in a table of its own rows (DataGridView),
	// and dragRows DragRows's; handDrag, set with either, gives them to ui.
	reorder, ownRows bool
	onReordered      func()
	dragRows         func([]*T) any
	handDrag         func(f *gridFrame[T, K])

	// follows is FollowEnd, and toEnd a ScrollToEnd the window is to make.
	follows, toEnd bool

	// A ListView's (listview.go): watch gets the keys the user chose and
	// unchose, after OnSelectionChanged; images is the image list of the
	// first column, whose generation versions the rows; framer is the control
	// whose style frames the table; mode is the view the rows show in, and
	// icons makes the views that are not Details.
	watch  func(on, off []K)
	images *ImageListWidget
	framer *core
	mode   ViewMode
	icons  func(f *gridFrame[T, K])
	asks   int // test hook: the lines a view looked at for its headers
	// lead is the row a ListView's SetSelected chose last, which the keys of
	// a view that is not Details move from, as of the frame that takes it.
	lead    K
	hasLead bool
}

// DataGridView makes a table of cols whose rows key tells apart. key runs under
// the package's lock, as the columns' functions do.
func DataGridView[T any, K comparable](key func(*T) K, cols ...Column[T]) *DataGridViewWidget[T, K] {
	t := DataGridViewOf(NewRowSource(key), cols...)
	t.ownRows = true // not shared yet
	return t
}

// DataGridViewOf makes a table of cols that shows the rows of src, which
// other tables may show too: the table has its own sort, search, selection
// and checks. Its SetRows, AddRows, UpdateRow and DeleteRows change src.
func DataGridViewOf[T any, K comparable](src *RowSource[T, K], cols ...Column[T]) *DataGridViewWidget[T, K] {
	compare := map[string]func(a, b *T) int{
		// The view compares rows of one slice, the source's: their addresses
		// are in the source's order.
		"#": func(a, b *T) int { return cmp.Compare(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b))) },
	}
	for _, cl := range cols {
		switch {
		case !cl.Sortable:
		case cl.Compare != nil:
			compare[cl.Title] = cl.Compare
		default:
			text := cl.Text
			compare[cl.Title] = func(a, b *T) int { return strings.Compare(text(a), text(b)) }
		}
	}
	t := &DataGridViewWidget[T, K]{src: src, key: src.key, link: &tableLink{}, cols: slices.Clone(cols), view: ui.NewTableView(compare)}
	t.columns = t.uiColumns()
	if slices.ContainsFunc(cols, func(cl Column[T]) bool { return cl.Badge != nil || cl.Format != nil }) {
		t.enableStatus()
	}
	if slices.ContainsFunc(cols, func(cl Column[T]) bool { return cl.Summary != nil }) {
		t.enableSummaries()
	}
	if slices.ContainsFunc(cols, func(cl Column[T]) bool { return cl.GroupSummary != nil }) {
		t.enableGroupSummaries()
	}
	t.init(t)
	t.link.core, t.link.prune = &t.core, t.prune
	t.fills = true
	mu.Lock()
	src.attach(t.link)
	mu.Unlock()
	return t
}

// uiColumns returns the columns ui shows. Under mu, or before the table
// is shared.
func (t *DataGridViewWidget[T, K]) uiColumns() []ui.TableColumn {
	var cs []ui.TableColumn
	if t.numbered {
		cs = append(cs, ui.TableColumn{Title: "#", Width: max(56, t.indexWidth), Align: style.End, Fixed: true, Sortable: t.bySource, RowHeader: t.cells != nil})
	}
	vis := make([]int, 0, len(t.cols)) // a new slice: rows ui makes late hold the old one
	for i, cl := range t.cols {
		if cl.Hidden {
			continue
		}
		vis = append(vis, i)
		cs = append(cs, ui.TableColumn{Title: cl.Title, Width: cl.Width, MinWidth: cl.MinWidth,
			Align: cl.Align.ui(), Sortable: cl.Sortable, Frozen: cl.Frozen})
	}
	if t.numbered && len(vis) > 0 && t.cols[vis[0]].Frozen {
		cs[0].Frozen = true
	}
	t.visCols = vis
	return cs
}

// SetColumnVisible shows or hides the column titled title, in the place its
// position and the columns' layout give it; a title no column has is ignored.
// Titles tell the columns apart, in layouts and in ui, so they must differ.
func (t *DataGridViewWidget[T, K]) SetColumnVisible(title string, on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		changed := false
		for i := range t.cols {
			if t.cols[i].Title == title && t.cols[i].Hidden == on {
				t.cols[i].Hidden, changed = !on, true
			}
		}
		if changed {
			t.columns = t.uiColumns() // visCols is what shows, for ShownCells and the copy
			t.remade()
		}
	})
	return t
}

// ColumnVisible reports whether a column titled title shows; false for a
// title no column has.
func (t *DataGridViewWidget[T, K]) ColumnVisible(title string) bool {
	mu.Lock()
	defer mu.Unlock()
	return slices.ContainsFunc(t.cols, func(cl Column[T]) bool { return cl.Title == title && !cl.Hidden })
}

// IndexColumn shows first the position of each row as shown, from 1.
func (t *DataGridViewWidget[T, K]) IndexColumn() *DataGridViewWidget[T, K] {
	t.change(func() { t.numbered, t.bySource = true, false; t.remade() })
	return t
}

// IndexColumnBySource shows first the place of each row in the source, from
// 1: the order rows show in unsorted, which sorting and searching do not
// change (inserting and deleting rows do). A click on its header, titled
// "#", sorts by it, as Sort("#", descending) does.
func (t *DataGridViewWidget[T, K]) IndexColumnBySource() *DataGridViewWidget[T, K] {
	t.change(func() { t.numbered, t.bySource = true, true; t.remade() })
	return t
}

// SetRowHeight makes every row h DIPs tall, its cells clipped; 0, the
// default, keeps the theme's least height, which a taller cell grows.
func (t *DataGridViewWidget[T, K]) SetRowHeight(h float32) *DataGridViewWidget[T, K] {
	t.change(func() { t.rowHeight = h; t.remade() })
	return t
}

// SetGridLines draws a line under each row and between the cells, or not,
// as by default.
func (t *DataGridViewWidget[T, K]) SetGridLines(on bool) *DataGridViewWidget[T, K] {
	t.change(func() { t.grid = on; t.remade() })
	return t
}

// SetColumnsMovable lets the user reorder the columns by dragging their
// headers, as by default, or not (WinForms' AllowUserToOrderColumns). The
// user resizes them either way.
func (t *DataGridViewWidget[T, K]) SetColumnsMovable(on bool) *DataGridViewWidget[T, K] {
	t.change(func() { t.fixedCols = !on; t.remade() })
	return t
}

// SetGroupBy groups the rows: fn returns the title of a row's group, under
// a header "Title (n)", as ListView.SetGroupBy. nil shows no groups.
// Within a group the rows keep the table's sort and search; a click on a
// header selects nothing, and Selected and Checked return the keys in the
// order shown. fn runs under the package's lock and calls no widget method.
// A ListView groups its rows with its own SetGroupBy, not its Details'.
func (t *DataGridViewWidget[T, K]) SetGroupBy(fn func(*T) string) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.groupBy = fn
		t.view.SetGroupBy(fn, t.groupOrder...)
	})
	return t
}

// SetGroupOrder says the order of the groups by title, as
// ListView.SetGroupOrder: a group it does not name comes after those it
// does, by title.
func (t *DataGridViewWidget[T, K]) SetGroupOrder(titles ...string) *DataGridViewWidget[T, K] {
	t.change(func() {
		t.groupOrder = slices.Clone(titles)
		t.view.SetGroupBy(t.groupBy, t.groupOrder...)
	})
	return t
}

// SetRows shows a copy of rows instead of the rows shown. Of rows with
// the same key, the last stays, where the first was. Like AddRows,
// UpdateRow and DeleteRows, it changes the table's source.
func (t *DataGridViewWidget[T, K]) SetRows(rows []T) *DataGridViewWidget[T, K] {
	t.src.SetRows(rows)
	return t
}

// AddRow shows row after the others, or instead of the row of its key.
func (t *DataGridViewWidget[T, K]) AddRow(row T) *DataGridViewWidget[T, K] {
	return t.AddRows([]T{row})
}

// AddRows shows rows after the others, each instead of the row of its
// key if one shows.
func (t *DataGridViewWidget[T, K]) AddRows(rows []T) *DataGridViewWidget[T, K] {
	t.src.AddRows(rows)
	return t
}

// InsertRows shows rows before the row at i of the source, the order the
// rows show in unsorted, from 0, each instead of the row of its key if one
// is held (a row a search hides too); see RowSource.InsertRows.
func (t *DataGridViewWidget[T, K]) InsertRows(i int, rows ...T) *DataGridViewWidget[T, K] {
	t.src.InsertRows(i, rows...)
	return t
}

// Rows returns a copy of the rows, the hidden by a search too, in the
// source's order.
func (t *DataGridViewWidget[T, K]) Rows() []T { return t.src.Rows() }

// UpdateRow runs fn on the row of key k, if one shows, to change it in
// place. fn runs under the package's lock: it changes the row but not its
// key, and calls no widget method.
func (t *DataGridViewWidget[T, K]) UpdateRow(k K, fn func(*T)) *DataGridViewWidget[T, K] {
	t.src.UpdateRow(k, fn)
	return t
}

// DeleteRows removes the rows of keys ks.
func (t *DataGridViewWidget[T, K]) DeleteRows(ks ...K) *DataGridViewWidget[T, K] {
	t.src.DeleteRows(ks...)
	return t
}

// Clear removes every row.
func (t *DataGridViewWidget[T, K]) Clear() *DataGridViewWidget[T, K] { return t.SetRows(nil) }

// catchUp applies the changes the source made since the table last read
// them: rows changed in place go to the view. A table that fell behind the
// log, or by more than it holds, has the view sort again. Rows that went
// were pruned as they did (prune). Under mu.
func (t *DataGridViewWidget[T, K]) catchUp() {
	l, s := t.link, t.src
	if l.seq == s.seq {
		return
	}
	if changes, ok := s.since(l.seq); !ok || len(changes) > s.bound() {
		t.view.Reset()
		t.resets++
	} else {
		for _, c := range changes {
			if c.row >= 0 {
				t.view.Changed(c.row)
			}
		}
	}
	l.seq = s.seq
}

// prune is the table's link's: rows went from the source. The view sorts
// again, the selection and the checks drop their keys, and commits look
// for the keys of rows gone until the table builds again. Under mu.
func (t *DataGridViewWidget[T, K]) prune() {
	t.view.Reset()
	t.gone = true
	n := t.chosen.value.Len()
	t.chosen.keep(t.src.index)
	if t.chosen.value.Len() != n {
		t.selectionChanged()
	}
	t.checked.keep(t.src.index)
	if t.editing != nil {
		t.editing.prune()
	}
}

// Row returns the row of key k.
func (t *DataGridViewWidget[T, K]) Row(k K) (T, bool) { return t.src.Row(k) }

// Len returns how many rows the table has, the hidden by a search too.
func (t *DataGridViewWidget[T, K]) Len() int { return t.src.Len() }

// ClearSort shows the rows in the source's order (as added, and inserted),
// as before a header click.
func (t *DataGridViewWidget[T, K]) ClearSort() *DataGridViewWidget[T, K] {
	t.change(func() { t.sort.set(nil) })
	return t
}

// Sort sorts the rows by the column titled column alone, as a click on its
// header does, and the header shows the direction: SortBy with one order. A
// title of no Sortable column is ignored.
func (t *DataGridViewWidget[T, K]) Sort(column string, descending bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		if t.sortable(column) {
			t.sort.set([]ui.SortOrder{{Column: column, Descending: descending}})
		}
	})
	return t
}

// SortBy sorts the rows by several columns, the first first: rows equal by
// one compare by the next, by Compare or else Text, and rows equal by all
// keep the source's order. With groups (SetGroupBy), the rows sort inside
// each group. An order whose title is no Sortable column's, or a column's
// already named, is dropped; with no orders, it is ClearSort. Without
// SetMultiSort, the headers show the first column's direction alone.
func (t *DataGridViewWidget[T, K]) SortBy(orders ...ui.SortOrder) *DataGridViewWidget[T, K] {
	t.change(func() {
		var by []ui.SortOrder
		for _, o := range orders {
			if t.sortable(o.Column) && !slices.ContainsFunc(by, func(p ui.SortOrder) bool { return p.Column == o.Column }) {
				by = append(by, o)
			}
		}
		t.sort.set(by)
	})
	return t
}

// SortOrders returns a copy of the columns the rows are sorted by, the first
// first; none when unsorted.
func (t *DataGridViewWidget[T, K]) SortOrders() []ui.SortOrder {
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(t.sort.value)
}

// SetMultiSort lets the user sort by several columns, or not, as by
// default: on, a Shift-click or a Cmd-click (Ctrl-click on Linux and
// Windows) on a Sortable header adds its column after the others, another
// makes it descending and a third takes it out, as ui's Table.SortBy;
// a plain click sorts by the column alone either way.
func (t *DataGridViewWidget[T, K]) SetMultiSort(on bool) *DataGridViewWidget[T, K] {
	t.change(func() { t.multiSort = on; t.remade() })
	return t
}

// sortable reports whether the rows sort by the column titled column. Under mu.
func (t *DataGridViewWidget[T, K]) sortable(column string) bool {
	return column == "#" && t.bySource || slices.ContainsFunc(t.cols, func(cl Column[T]) bool { return cl.Sortable && cl.Title == column })
}

// sortOrders is a table's sort. The slice is replaced, never changed. Under mu.
type sortOrders struct{ value []ui.SortOrder }

func (m *sortOrders) set(v []ui.SortOrder) { m.value = v }

// multiSorts reports whether the user sorts by several columns.
func (t *DataGridViewWidget[T, K]) multiSorts() bool {
	mu.Lock()
	defer mu.Unlock()
	return t.multiSort
}

// sync brings the view up to date with the rows. A window shows the lines it
// took from the view last, whatever the view goes through meanwhile. Under mu.
func (t *DataGridViewWidget[T, K]) sync() {
	t.catchUp()
	if t.rangeCheck != nil {
		t.rangeCheck()
	}
	t.view.Sync(t.src.rows, t.sort.value...)
	if t.onSelChanged != nil && t.filter != nil {
		t.watchSearch()
	} else {
		t.selSeen = nil
	}
}

// watchSearch fires OnSelectionChanged when the rows changed so that the
// search hides or shows other selected rows: the view or the source changed
// (the source may put other rows in the places the view shows), the
// selection did not (the user's changes, and deletes, fire by themselves). It
// costs a pass over the rows selected when the view or the source changes.
// Under mu, after the view synced.
func (t *DataGridViewWidget[T, K]) watchSearch() {
	v, gen, seq := t.view.Version(), t.chosen.gen, t.src.seq
	if t.selSeen != nil && v == t.selVersion && gen == t.selGen && seq == t.selSeq {
		return
	}
	known := t.selSeen != nil && gen == t.selGen
	same, n := t.selSeen != nil, 0
	for k := range t.chosen.value.All() {
		if i, ok := t.src.index[k]; ok && t.filter(&t.src.rows[i]) {
			n++
			if _, was := t.selSeen[k]; !was {
				same = false
			}
		}
	}
	if same = same && n == len(t.selSeen); !same {
		if t.selSeen == nil {
			t.selSeen = make(map[K]struct{}, n)
		}
		clear(t.selSeen)
		for k := range t.chosen.value.All() {
			if i, ok := t.src.index[k]; ok && t.filter(&t.src.rows[i]) {
				t.selSeen[k] = struct{}{}
			}
		}
		if known {
			t.selectionChanged()
		}
	}
	t.selVersion, t.selGen, t.selSeq = v, gen, seq
}

// rowVersion versions what the cells of the row at i of the source show: the
// generation of the row there, how rows look, and the row's place in the
// source where the index column prints it. Under mu.
func (t *DataGridViewWidget[T, K]) rowVersion(k K, i int) uint64 {
	place := 0
	if t.numbered && t.bySource {
		place = i + 1
	}
	return versionOf(t.src.gens.of(k), foldLook(t.look, t.images.generation()), place)
}

// keyAt returns the key of the row at row of the lines the window shows.
func (t *DataGridViewWidget[T, K]) keyAt(row int) (k K) {
	mu.Lock()
	defer mu.Unlock()
	if r := t.frame.rowAt(row); r != nil {
		k = t.key(r)
	}
	return k
}

// labelAt returns the label of the line at row of those the window shows.
func (t *DataGridViewWidget[T, K]) labelAt(row int) string {
	mu.Lock()
	defer mu.Unlock()
	if f := t.frame; row < len(f.order) {
		return f.label(f.order[row])
	}
	return ""
}

func (t *DataGridViewWidget[T, K]) build(c *ui.Context) ui.Element {
	// It fills the room it is given, as ScrollPanel does: as tall as its
	// rows, it would not fit where nothing grows it, as in View.
	return ui.Column().Style(style.Gap(8), style.Grow(1)).Children(func() {
		shape := read(&t.core, t.shape)
		win := windowOf(c)
		ui.DynamicOn(func() gridShape { s := shape(); s.skin, s.scale = win.skin.Get(), c.Preferences().TextScale; return s }, func(s gridShape) {
			t.table(c, s)
		})
		ui.DynamicOn(read(&t.core, func() *BoxWidget { return t.panel }), func(p *BoxWidget) {
			if p != nil {
				render(p, vertical, nil)
			}
		})
	})
}

// indexKey is what the width of the # column is measured for: the digits of
// the largest number, the font size (the OS's text scale changes it live), the
// font family (a skin's Font changes it live) and the grid lines, which take 1
// DIP of a cell. A live theme change of the spacing alone is not in it: the
// width keeps until the key changes (limit: main cuts these too).
type indexKey struct {
	digits int
	font   float32
	family string
	grid   bool
}

// indexKey returns what the # column is to be measured for now: the largest
// number it can show is that of the rows in the source for
// IndexColumnBySource, else of the rows shown.
func (f *gridFrame[T, K]) indexKey() indexKey {
	if t := f.t; t.views[f.c] != nil {
		t.views[f.c].ver.Get()
	}
	th := f.c.Theme()
	mu.Lock()
	defer mu.Unlock()
	t := f.t
	t.sync()
	n := t.view.Len()
	if t.bySource {
		n = len(t.src.rows)
	}
	digits := 1
	for ; n >= 10; n /= 10 {
		digits++
	}
	return indexKey{digits, th.FontSize, th.Font, t.grid}
}

// measure widens the # column to the number key says, when it was not measured
// for it.
func (f *gridFrame[T, K]) measure(key indexKey) {
	t := f.t
	mu.Lock()
	same := !t.numbered || key == t.indexKey
	mu.Unlock()
	if same {
		return
	}
	// The widest digit is not 9: the number is digits of it.
	var widest float32
	for d := '0'; d <= '9'; d++ {
		widest = max(widest, f.c.ShapeText(string(d), style.Attr{}, 0).Width)
	}
	grid := float32(0)
	if key.grid {
		grid = 1
	}
	mu.Lock()
	t.indexKey, t.indexWidth = key, float32(key.digits)*widest+2*f.c.Theme().Space(2.5)+grid
	mu.Unlock()
}

// cellContent makes what the cell of the row of ln shows in column
// ci (an index into t.cols): its image and text, whose color Column.Color sets
// while the row is not chosen.
func (t *DataGridViewWidget[T, K]) cellContent(f *gridFrame[T, K], ln *gridLine[T, K], ci int) {
	over := f.over
	if ed := f.editing; ed != nil && f.edits[ci] {
		ed.cell(f, ln, ci, func() { t.cellShown(f, ln, ci, over) })
		return
	}
	t.cellShown(f, ln, ci, over)
}

// cellShown makes what the cell shows while it is not edited; over, nil for
// never, says when a format's text color wins over the column's.
func (t *DataGridViewWidget[T, K]) cellShown(f *gridFrame[T, K], ln *gridLine[T, K], ci int, over func() bool) {
	cl := &t.cols[ci] // never changed but for Hidden and edit
	if cl.Image == nil {
		t.cellText(ln, cl, over)
		return
	}
	ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
		side := iconSide(f.c)
		ui.Dynamic(func() {
			if b := follow(ln, cl.Image)(); b != nil {
				ui.Image(b).Style(style.Size(side))
			} else {
				ui.Box().Style(style.Size(side))
			}
		})
		t.cellText(ln, cl, over)
	})
}

// cellText makes the text of a cell, or its spans. A row chosen keeps the
// selection's color for both, which reads on it; a column's own may not.
func (t *DataGridViewWidget[T, K]) cellText(ln *gridLine[T, K], cl *Column[T], over func() bool) {
	if cl.Color == nil && cl.Spans == nil {
		ui.Text(follow(ln, cl.Text)).Style(style.SingleLine(true))
		return
	}
	chosen := func() bool { return t.chosen.shown.keys().Has(ln.key) }
	plain := func() ui.Element {
		e := ui.Text(follow(ln, cl.Text)).Style(style.SingleLine(true))
		if cl.Color != nil {
			e.Style(style.Dynamic(func() style.Attr {
				if col := follow(ln, cl.Color)(); col != (style.Color{}) && !chosen() && (over == nil || !over()) {
					return style.TextColor(col)
				}
				return style.Attr{}
			}))
		}
		return e
	}
	if cl.Spans == nil {
		plain()
		return
	}
	spans := ui.NewMemoFunc(func() []ui.Span {
		s := follow(ln, cl.Spans)()
		if len(s) > 0 && chosen() {
			s = slices.Clone(s)
			for i := range s {
				s[i].Style = uncolored(s[i].Style)
			}
		}
		return s
	}, nil)
	ui.Show(func() bool { return len(spans.Get()) > 0 }, func() {
		ui.Spans(spans).Style(style.SingleLine(true))
	}, func() { plain() })
}
