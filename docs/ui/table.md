# Table

<!-- preview table 310 -->

`ui.Table` puts a [list](list.md)'s rows in columns, under a header of
`ui.TableColumn`s, each with a title, a width (or 0 to share the room the
others leave) and an alignment; `cell` builds the content of a row's
column, usually a `Text`. It builds only the rows in view, as a list does,
and rows are as high as their tallest cell, so text that wraps makes its
row taller.

```go
cols := []ui.TableColumn{{Title: "Name"}, {Title: "Size", Width: 90, Align: ui.End}}
app.files.Selected = &app.file
if ui.Table(c, &app.files, cols, len(files), func(row, col int) {
	switch col {
	case 0:
		ui.Text(c, files[row].Name).SingleLine()
	case 1:
		ui.Text(c, files[row].Size())
	}
}).Grow(1).Submitted() {
	app.open(files[app.file])
}
```

## Choosing rows

The table takes the same `ListState` as a list, or `nil`, and takes the
keyboard focus for it: with `Selected`, a click or the keys choose a row,
with `Selection` several, and `Submitted` reports a double click or Enter;
`Key`, `Label`, `Reorder`, `DragRows` and the rest work as for a list. A row `Header`
names spans every column, which `cell` builds as column 0, and stays at the
top while its section's rows scroll under it.

Ctrl+Shift-click (Cmd+Shift on macOS) adds the rows from the one last chosen to the one clicked to those chosen; a Shift-click alone takes their place.
Ctrl+Shift with the arrows, Home and End (and Page Up and Page Down off macOS) extends the choice the same way, and going back takes out only the rows it added.

Chosen and hovered rows are square from edge to edge, as in Finder's list
view; `RoundRows` rounds their corners at the theme's `Radius`, as a list's
rows are, for an app whose other lists are rounded.
`GridLines` draws a line under each row and at the end of each cell, in the
theme's `Border`.
`FixedColumnOrder` keeps the columns in their order: the user still resizes
them, but does not move them by their headers.

A chosen row's text takes the theme's `AccentText`, which reads on the
accent; a cell coloring its own text leaves the color out where
`c.RowSelected()` reports its row chosen:

```go
e := ui.Text(c, f.Status)
if !c.RowSelected() {
	e.TextColor(statusColor(f))
}
```

Rows are at least the theme's `Space(8)` high, and as high as their tallest
cell. `RowHeight` makes every row exactly that high instead, as AppKit's
`rowHeight` does, with each cell's content in the middle and clipped: a denser table,
showing more rows, for a log or a list of branches. The header keeps its
height.

## Choosing cells

With `Selection`, `CellSelect` makes the table choose a block of cells, as a
spreadsheet does: the rows chosen, times the columns from `Cells.Anchor` to
`Cells.Cursor` in the order shown (`Cells.All` for every column). It is one
block: separate ranges of cells, as Excel's Cmd-drag adds, are not chosen.

- **Clicks.** A click on a cell chooses its row and its column; a
  Shift-click extends the rows and the columns to it; a Cmd-click (Ctrl-click
  on Linux and Windows) adds its row or takes it out and keeps the columns.
  A press on a cell outside the block chooses as the pointer goes down; a
  press inside the block waits for the release.
- **Dragging** over cells chooses those it goes over, and scrolls the table
  near its edges, down and sideways.
- **Keys.** Left and Right move `Cells.Cursor`, Shift with them extends the
  columns; the keys that move the rows leave one column unless with Shift;
  Cmd+A chooses every row and every column. Right to left, Left goes to the
  column on the left of the screen. In an `OutlineTable`, Left and Right
  still open and close the rows, and the columns are chosen with the pointer.
  Cmd+Shift (Ctrl+Shift on Linux and Windows) with Left and Right extends the
  columns as Shift does, the cells being one block; with the keys that move
  the rows it extends the rows besides those chosen before.
- **Right-click.** On a cell outside the block, it chooses that cell before
  the context menu opens; inside, the block stays. `MenuKeepsSelection`
  leaves the block as it is.
- **Row headers.** A `RowHeader` column, as a spreadsheet's row numbers,
  chooses whole rows: a click or a drag on its cells chooses rows with every
  column, and a click on its header every row. It does not sort.

The cells of the block show as a chosen row does, in the accent color with
the accent's text color while the table has the focus and in gray
otherwise, as do the row headers of whole rows chosen, and the
cell at `Cells.Cursor` in the row the keys move from has a border while the
table has the focus. A cell holding the focus, as an editor in it, shows as
it is. Chosen rows are not tinted whole. `SelectedColumns` returns the
block's column IDs in the order shown, and `SelectColumns` chooses every row
and a range of columns, for the app's own commands. `CellSelected(row, col)`
tells a cell builder whether its cell is chosen, and with `Emphasized(c)`
whether it shows in the accent, for text of its own color to show on it;
a block in `CellsStyle`'s colors, and a cell holding the focus, show as
they do whatever it says.
`KeepAccent` keeps the accent while the table does not have the focus. A
cell that reads its
row's click with `RowClicked`, or its double click with `RowDoubleClicked`,
leaves the click to the row, so the block follows it.

`CellsStyle` paints the block in colors of its own rather than the accent,
as a spreadsheet's two levels and stripes: `Cell` fills the block's cells,
`CellText` colors their text, `Row` fills the rest of the rows chosen, and
`Stripe` fills every other row. A zero color paints none. The cursor's
border takes `CellText` in the block and `Cell` out of it, or the accent
and its text where those are zero.

```go
t := c.Theme()
app.grid.CellSelect = true
app.grid.CellsStyle = ui.CellsStyle{
	Cell:     t.Accent,
	CellText: t.AccentText,
	Row:      t.Accent.Alpha(0.12),
	Stripe:   t.Text.Alpha(0.04),
}
```

```go
cols := []ui.TableColumn{{Title: "#", RowHeader: true, Width: 48, Fixed: true}, {Title: "Name"}, {Title: "Size", Width: 90}}
app.grid.Selection, app.grid.CellSelect = &app.chosen, true
ui.Table(c, &app.grid, cols, len(rows), func(row, col int) {
	text, color := rows[row][col], c.Theme().Text
	if text == "" {
		text, color = "empty", c.Theme().TextMuted
	}
	if app.grid.CellSelected(row, col) && app.grid.Emphasized(c) {
		color = c.Theme().AccentText // muted does not show on the accent
	}
	ui.Text(c, text).TextColor(color).SingleLine()
}).Grow(1)
```

## Keeping a current cell

`CurrentCell`, with `Selection`, makes the table keep a current column, as a
grid's current cell, without choosing blocks of cells: a click sets
`Cells.Cursor` to the column it hit, Left and Right move it (Shift does not
extend it), and a border shows the cell while the table has the focus. Rows are
chosen whole, as without it. A table cannot set both `CurrentCell` and
`CellSelect`. In an `OutlineTable`, Left and Right still open and close the
rows, as with `CellSelect`; the column is set with the pointer.

## Editing a cell

With `CurrentCell`, `EditCell(row, col, how)` is asked on Enter, F2 and a
double click whether the cell of that row and the current column edits. When
it says yes the table does not submit or activate the row: it calls
`OnEditCell(row, col, x, y, how)`, where `how` is `EditKey`, `EditF2` or
`EditClick`, and `x`, `y` are the window's point of the double click (zero for
the keys). With `EditCell` nil nothing changes. Both run in a frame, on the
main thread.

`ui.CellInput` is the editor to build in that cell: the same text input as an
[editable text](editable-text.md)'s, which the caller shows when it likes and
owns the draft of. `CellStart{Fresh: true}` on its first frame gives it the
focus, with all the text selected (`SelectAll`), the caret at the point of the
window (`HasAt`, `X`, `Y`) or at the end. `Submitted` reports Enter;
`OnShortcut` takes Escape and Tab; `Error(msg)` marks it not valid.

```go
if app.editing == row && col == app.editCol {
	e := ui.CellInput(c, &app.draft, ui.CellStart{Fresh: app.fresh, SelectAll: true})
	e.OnShortcut(0, ui.KeyEscape, app.cancel)
	if e.Submitted() {
		app.commit(row)
	}
	return
}
```

## Arranging columns

The user arranges the columns, as in Finder:

- **Resizing.** Dragging the right edge of a column's header resizes the
  column, between its `MinWidth` and `MaxWidth`, and a double click there
  fits it to its cells. The columns before it that share the room left keep
  their widths, for the edge to follow the pointer. `ListState.FitColumns(ids...)`
  fits columns from the view, in the table's next frame, each to its header
  and its cells in view; it ignores IDs of no column and of `Fixed` ones.
- **Moving.** Dragging a header moves its column among the others.
- **Scrolling sideways.** Columns wider than the table scroll sideways, the
  header with them.
- **Fixed columns.** A `Fixed` column stays where it is, as wide as it is.
- **Frozen columns.** A `Frozen` column stays at the start of the table (on
  the right, right to left) while the others scroll sideways under it. It is not `Fixed`: the user still
  moves and resizes it. Only the columns from the first in a row are pinned,
  each with a `Width` (or one the user gave it), and the pinned ones follow
  the order of the columns. Give them room: the columns that scroll can only
  be seen in what they leave, so pinned columns as wide as the table, or wider,
  leave nothing of the others to see. The table does not unpin them.

`ListState.VirtualColumns` makes the table build, in each row, only the
columns in view and half its width of them on both sides, as it builds only
the rows in view; the others are blocks as wide as they are, so that it
scrolls as with all of them. It needs a `Width` for every column, else the
table builds them all. The headers are built whole, and the cell builder is
not called for a column out of view.

`ListState.Columns` keeps the order and the widths, by the columns' `ID`s
(their titles by default): set it from saved settings to restore them, and
save it when the table's `Changed` reports it. `Columns` changes as the
pointer moves, but `Changed` reports it once, as the user lets go of a header
or an edge, when the order or a width is new, and once a double click fits a
column to its cells, so the settings are written once per gesture:

```go
if ui.Table(c, &app.files, cols, len(files), cell).Grow(1).Changed() {
	app.settings.Columns = app.files.Columns
	app.saveSettings()
}
```

With `Sort` or `SortBy` set too, `Changed` also reports a new sort: save
both when it reports either.

## Sorting

With `ListState.Sort`, a click on the header of a `Sortable` column sorts
the rows by it, ascending, and a second click reverses the order: the header
shows an arrow, assistive technology reads the order, and the table's
`Changed` reports it. The table shows the rows in the order `cell` gets
them, so sort them as it says, keyed by `Key` for the choice to follow its
rows:

```go
cols := []ui.TableColumn{{Title: "Name", Sortable: true}, {Title: "Size", Width: 90, Align: ui.End, Sortable: true}}
app.files.Sort = &app.sort
sorted := sortFiles(app.files, app.sort) // by app.sort.Column, Descending or not
app.files.Key = func(i int) any { return sorted[i].ID }
```

To sort by several columns, set `ListState.SortBy`. A click still sorts by
one column, and reverses it when it was first; a Cmd-click (Ctrl-click on
Linux and Windows) or a Shift-click, as in web data grids, adds the column
after those sorted by, ascending; another makes it descending, and a third
takes it out. The headers show their direction and, when there are several,
their place. `SortBy` gets a new slice as it changes, so one the app kept
stays as it was. With `Sort` set too, the table keeps it the first of
`SortBy`, the zero `SortOrder` when it sorts by none, so code that reads the
column sorting first goes on reading `Sort`:

```go
app.files.SortBy = &app.sortBy // []ui.SortOrder, the first first
sorted := sortFiles(app.files, app.sortBy...)
```

## Header menu

`ListState.HeaderMenu` gives the header a context menu, built as
[ContextMenu](context-menu.md)'s is. `col` is the index of the column
clicked in the columns given to `Table`, whatever order the user moved them
into, or -1 for the part of the header past the columns, as AppKit's
`clickedColumn`. A menu built without items does not open:

```go
app.files.HeaderMenu = func(m *ui.Menu, col int) {
	if col >= 0 && m.Item("Hide Column").Chosen() {
		app.hide(cols[col].ID)
	}
	if m.Item("Show All Columns").Chosen() {
		app.showAll()
	}
}
```

## Header cells

`ListState.HeaderCell` is called as the table builds each column's header
cell, with the cell and the column's index, as `HeaderMenu`'s: what it
builds goes in the cell after the title and the sort arrow, and it may
give the cell a tooltip or a card of its own:

```go
app.files.HeaderCell = func(cell ui.Element, col int) {
	cell.Tooltip(app.columnTypes[col])
}
```

## Cell menu

`ListState.CellMenu` gives the cells a context menu over the whole cell,
padding included, built as [ContextMenu](context-menu.md)'s is. `row` and
`col` are as the cell builder receives them. A menu built without items does
not open, and a context menu of what a cell holds takes the right-click over
it instead:

```go
app.grid.CellMenu = func(m *ui.Menu, row, col int) {
	if m.Item("Copy").Chosen() {
		app.copy(row, col)
	}
}
```

## Renaming in place

An [editable text](editable-text.md) in a cell is renamed in place, as
Finder's file names: Return on macOS and F2 on every platform edit the chosen
row's text, as does a click on it once the row is chosen.

```go
ui.Table(c, &app.files, cols, len(files), func(row, col int) {
	if col == 0 && ui.EditableText(c, &files[row].Name).Changed() {
		app.rename(files[row])
	}
})
```

## Checking rows

`ListState.Checked`, a `*ui.Selection[K]`, adds a column of checkboxes before
the others, apart from the rows chosen: a checkbox checks its row by the
row's `Key` (the index without one). The column is the table's own, so `cell`
still gets your columns as 0, 1, ... and the user cannot move or resize it.
The header's checkbox shows whether none, some or all of the rows shown are
checked, and a click checks all of them, or unchecks all of them when all are.
Assistive technology reads it as "Check all".
The checkboxes do not take the keyboard focus: a click leaves it on the table,
so its keys and Copy keep working, and Space, while the table has it, checks
the rows chosen, or unchecks them when all are checked, instead of scrolling
a page. While you type to choose a row by its `Label`, Space extends what you
type instead: a plain Space within a second of the last letter or digit typed
adds a space to the prefix and checks nothing. A row's checkbox reads as
"Check", followed by the row's `Label` when the table has one.

```go
app.files.Checked = &app.checked
if ui.Table(c, &app.files, cols, len(files), cell).Grow(1).CheckedChanged() {
	app.updateToolbar()
}
```

Rows not shown keep their keys, so rows a filter hides stay checked, and the
header counts and changes only the rows shown. An app that wants only the
rows shown checked clears the selection when the filter changes, with
`app.checked.Clear()`.

The header counts the rows shown that are checked whenever the checks or
the rows shown change, row by row. A table of very many rows that knows
that count sets `ListState.CheckedCount` to return it instead, and
`Selection.CopyFrom` copies a large selection in one step.

`Checked.All()` includes rows that are hidden, so run an action on the rows
checked in the order shown by looping over them:

```go
for i := range app.view.Len() {
	a := &app.accounts[app.view.Row(i)]
	if app.checked.Has(a.ID) {
		run(a)
	}
}
```

Keys must be unique. The keys of rows removed stay in the selection until
you take them out.

An [`OutlineTable`](outline.md) takes the same `Checked`, `CheckedCount`,
`RowMenu` and `Copy`, on `OutlineState.List`. A row's key is its item, so a
row stays checked while its parent is closed and when it opens again, and
`rows` in `RowMenu` and `Copy` are positions shown, deep rows included:
read an item with `state.Item(row)`.

```go
app.files.List.Checked = &app.checked // a Selection of the items' type
app.files.List.Copy = func(rows []int) string {
	var b strings.Builder
	for _, row := range rows {
		b.WriteString(app.files.Item(row) + "\n")
	}
	return b.String()
}
```

## Row menus and copying

`ListState.RowMenu` gives the rows a [context menu](context-menu.md). It
fills the menu for `rows`, the rows chosen in the order shown. A right click
(Ctrl-click on macOS) on a row not chosen chooses it first, and a table that
does not choose rows gets the row clicked alone. The Menu key, Shift+F10 and
a right click on a section header, on the column header or below the rows
open the menu on the rows chosen, and nothing opens when none is chosen.

```go
app.files.RowMenu = func(m *ui.Menu, rows []int) {
	if m.Item("Open").Chosen() {
		app.open(rows)
	}
}
```

`ListState.Copy` returns the text for the same `rows`: it goes to the
clipboard on Cmd+C (Ctrl+C on Linux and Windows), or Copy in the Edit menu,
while the table has the keyboard focus. Nothing is copied when no row is
chosen, and a text being edited in a cell copies its own. When `Copy` returns
"", the clipboard stays as it was, and holding Cmd+C copies once, not at every
key repeat. Separate columns
with tabs, for a spreadsheet to take them in cells:

```go
app.files.Copy = func(rows []int) string {
	lines := make([]string, len(rows))
	for i, row := range rows {
		f := files[row]
		lines[i] = f.Name + "\t" + f.Size()
	}
	return strings.Join(lines, "\n")
}
```

`rows` are positions shown, so with a `TableView` (see [Many rows](#many-rows)) read
`files[view.Row(row)]` instead.

## Events

A table reports what the user did with separate queries, each with a
callback that runs after input, before the view is built again:

| Query | Callback | Reports |
|---|---|---|
| `SelectionChanged()` | `OnSelectionChange(func())` | the rows chosen changed |
| `SortChanged()` | `OnSortChange(func())` | a click on a header changed `Sort` |
| `ColumnsChanged()` | `OnColumnsChange(func())` | a column was resized, moved or fitted: save `Columns` |
| `CheckedChanged()` | `OnCheckedChange(func())` | a checkbox changed `Checked` |
| `Activated()` (`row, ok`) | `OnActivate(func(row int))` | a double click on a row; Enter on the chosen row, with `Selected` or `Selection` |

```go
t := ui.Table(c, &app.files, cols, len(files), cell).Grow(1)
if t.SortChanged() {
	app.resort()
}
if t.ColumnsChanged() {
	app.save(app.files.Columns)
}
if row, ok := t.Activated(); ok {
	app.open(row)
}
```

Enter activates the chosen row, with one exception: on macOS, Return renames
the chosen row's `EditableText` in place (see
[Renaming in place](#renaming-in-place)), so there it activates the row only
in a table without one. F2 renames on every platform.

A table that does not choose rows (no `Selected`, no `Selection`) makes its
rows take clicks, so a double click on a row reports `Activated`, though not
`Submitted`. A click on a row then no longer reaches the table's own `Clicked`
or `OnClick`.

A column fitted by a double click on its header's edge reports
`ColumnsChanged` in the frame after the fit. `Changed` still reports a new
choice or sort, and `Submitted` a double click or Enter, as before.

## Many rows

A table builds only the rows in view, but sorting and filtering 100,000 rows
in every frame would not do. A `ui.TableView[T]` keeps the order of your rows
between frames and updates it for the rows that changed. You keep the rows;
the view only says which row to show at each place. `NewTableView` takes a
comparator for each sortable column, by its `ID` (its title by default); a
column without one shows the rows in the slice's order. Comparators and the
filter get pointers to rows of your slice, which spares copying a large row
at each comparison; they must not change the rows nor keep the pointers.
Use the view on the main thread only.

For a table that also keeps the checks, the sort and a search bar for you, see
[Data table](data-table.md).

Call `Sync` in every frame: it costs nothing when nothing changed, places
again only the rows changed or appended, and sorts all of them when the sort,
the filter or the slice changed. Give the table the view's `Len`, and read
rows through `Row`:

```go
app.view = ui.NewTableView(map[string]func(a, b *Account) int{
	"Name":   func(a, b *Account) int { return strings.Compare(a.Name, b.Name) },
	"Status": func(a, b *Account) int { return cmp.Compare(a.Status, b.Status) },
})

app.view.Sync(app.accounts, app.sort)
app.list.Sort = &app.sort
app.list.Key = func(i int) any { return app.accounts[app.view.Row(i)].ID }
app.list.Version = app.view.Version()
ui.Table(c, &app.list, cols, app.view.Len(), func(r, col int) {
	a := &app.accounts[app.view.Row(r)]
	// ...
}).Grow(1)
```

A click on a header changes the sort, and `Sync` sorts again in the same
frame. Rows of equal value keep the slice's order. With `SortBy`, give
`Sync` its columns, the first first; it sorts by those with a comparator:

```go
app.view.Sync(app.accounts, app.sortBy...)
app.list.SortBy = &app.sortBy
```

`SetFilter` shows only the rows its function keeps. As functions cannot be
compared, the next `Sync` goes through all rows, so call it when what the
filter keeps changes, not in every frame. It sorts none of them again: a
filter changes which rows show, not their order, which the view keeps
while a filter hides rows, so a search on rows already sorted, or clearing
it, costs a pass over them, not a sort. The exception is a filter keeping
half the rows or fewer when the rows were sorted under it (at the first
`Sync`, or after a change of the sort, `Reset` or a reallocated slice):
the view sorted only the rows it kept, so the next filter sorts again.
Keeping the order of all rows makes a `Sync` placing changed rows cost
about half again as much while a filter hides rows.

`SetFilterKey` names the filter by a comparable key, such as the search,
and does nothing when given the key it was last given: a view can call it
in every frame, and the rows are filtered again only when the key changes.

```go
app.view.SetFilterKey(app.search, matches(app.search))
```

```go
if ui.SearchField(c, &app.keyword).Label("Search accounts").Changed() {
	kw := app.keyword
	app.view.SetFilter(func(a *Account) bool { return strings.Contains(a.Name, kw) })
	app.checked.Clear()
}
```

### Groups

`SetGroupBy(key, order...)` puts the rows under groups. The group is the first
key the rows sort by, before the columns of the sort, so the rows of a group show
together, in the order the sort gives them, and sorting by a column does not move
the groups. The groups named in `order` come first, in that order; the others
follow, by title; a title no row has makes no group. `key` gets a pointer to a
row, like a comparator, and is asked once for each row when all rows are placed
and for each row `Changed` names, never while sorting. As functions cannot be
compared, the next `Sync` places all rows again, so call `SetGroupBy` when the
groups change, not in every frame; `nil` shows none.

`Groups` lists the groups shown, each with the positions of its rows. The view's
`Len` and `Row` still count rows only. To show a header before each group, give
the table `Places`, the lines it shows (the rows and the headers), name the
headers in `ListState.Header`, and translate with `PosOf`, which says which row,
or which group's header, is at a line, and `PlaceOf`, its inverse for a row:

```go
app.view.SetGroupBy(func(a *Account) string { return a.Status }, "Active")
app.view.Sync(app.accounts, app.sort)
groups := app.view.Groups()
app.list.Header = func(line int) bool { pos, _ := groups.PosOf(line); return pos < 0 }
app.list.Version = app.view.Version()
ui.Table(c, &app.list, cols, app.view.Places(), func(line, col int) {
	pos, g := groups.PosOf(line)
	if pos < 0 { // the header of group g, built as column 0
		ui.Text(c, groups[g].Title).Bold()
		return
	}
	a := &app.accounts[app.view.Row(pos)]
	// ...
}).Grow(1)
```

The version changes when a group's rows change, also when a row moves from one
group to the next and the order stays. The headers are not chosen: a `Key` for
them must be of a type of its own, and each header's key different, as the keys
of the rows are. For a million rows, placing all of them takes about a tenth
longer with ten groups than without groups and less with a thousand or more (the
rows are sorted group by group), placing rows changed takes up to a fifth longer
with up to 1,000 groups, and the view keeps four bytes more for each row.

After you change a row in place, tell the view with `Changed(index...)` for it
to place the row again. Rows appended to the slice need not be named. Call
`Reset` after you remove or move rows: `Sync` sees a shorter slice or another
one, but not rows removed and others appended back to the same length.

`ListState.Version` tells the table its rows changed order or membership
while their number stayed the same, as the view's `Version` does. The choice,
the Shift pivot and the focused row then follow their keys across all the
rows, wherever the sort sent them, and the table keeps its place by index.
Each change of `Version` costs a pass over all the rows' keys (the search for
the choice and the header checkbox's count), so it must change when the rows
do, never in every frame: the view's does.

Workers should not touch the rows or the view. Have them collect results
under a mutex, and apply a batch of them with `Window.Update` a few times a
second, for one redraw each:

```go
// In a goroutine: results come in, the view hears of them ten times a second.
for range time.Tick(100 * time.Millisecond) {
	batch := app.takeResults() // under the app's mutex
	win.Update(func() {
		for _, r := range batch {
			app.accounts[r.index].Status = r.status
			app.view.Changed(r.index)
		}
	})
}
```

## Accessibility

Assistive technology sees a table, named by its `Label`, of rows named by
the text inside them, each saying which of all the rows it is, with column
headers that say the order the rows are sorted in, and the cells of a
`RowHeader` column naming their rows as row headers. With `CellSelect`,
the cells of the block say they are chosen.
The header's checkbox is a plain cell, not a column header, so that
assistive technology finds "Check all".

For a tree of rows in columns, see [Outline](outline.md#in-columns).
