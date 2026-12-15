package widget

import (
	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// searchDrop is a field that picks a record from a drop-down with a search
// box over a list, LookUpEdit's search panel and FontEdit's: the field shows
// the choice, and a click, Enter, Space, Down or Alt+Down opens the
// drop-down. Its search box keeps the focus: what is typed filters the
// records, Up and Down move the highlighted row, Enter picks it, Escape
// closes. The list makes only the rows in view, however many records there
// are.
type searchDrop struct {
	b    *core
	open *mirror[bool]
	// Under mu: value is the field's text; ver counts the changes of the
	// records, which match lists, those of index i of them holding q (as
	// typed) in order; first is the row highlighted as they show, -1 for
	// none; pick takes the user's choice of record i of version v, and
	// returns what then runs on the event goroutine, nil for nothing.
	value func() string
	ver   func() int
	match func(q string) []int
	first func(q string, rows []int) int
	pick  func(v, i int) func()
	// Made in the window, without the lock: header heads the list (nil for
	// none), cells fills the row of record i, following the records (a row
	// stays while its index matches), and width is the drop-down's width.
	header func()
	cells  func(i int)
	width  func(c *ui.Context) float32
}

// searchDropRows is how many rows the drop-down's list shows at most.
const searchDropRows = 10

// searchRowHeight is the height of a row of the drop-down's list: the skin's
// RowHeight, else 7 spaces.
func searchRowHeight(c *ui.Context) float32 {
	if tk, scale := skinOf(c); tk != nil && tk.RowHeight > 0 {
		return tk.RowHeight * scale
	}
	return c.Theme().Space(7)
}

// build makes the field and its drop-down.
func (d *searchDrop) build(c *ui.Context) ui.Element {
	open := d.open.signal(d.b, "open")
	value := read(d.b, d.value)
	field := ui.ButtonBase().Role(ui.RoleComboBox).Value(value)
	field.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Direction(style.Horizontal), style.Grow(1), style.MinWidth(0), style.Padding(t.Space(1.5), t.Space(3)),
			style.Gap(t.Space(2)), style.Align(style.Center), style.Justify(style.SpaceBetween))
	}))
	d.b.takesFocus(field)
	field.Children(func() {
		ui.Text(value).Style(style.SingleLine(true)).AccessHidden(true) // the field's value
		chevron(c, false)
	})
	// A press on the field is not outside the drop-down: it toggles.
	field.OnPress(pressed(c)).OnClick(func() { open.Set(!open.Peek()) })
	field.OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyDown && (k.Mods == 0 || k.Mods == ui.Alt) && !open.Peek() {
			open.Set(true)
			return true
		}
		return false
	})
	user := d.open.userChange()
	ui.Watch(open.Get, func(bool, bool) { locked(func() { _ = user() && d.open.commit(d.b, open) }) })
	// A hide closes it: the widget's value first, so that the signal's close
	// is no user's.
	hidden := read(d.b, d.b.isHidden)
	ui.Watch(func() bool { return hidden() && open.Get() }, func(close, _ bool) {
		if close {
			locked(func() { d.open.set(false); d.b.changed() })
			open.Set(false)
		}
	})
	ui.PopoverBase(field, open, func(panel ui.Element) { d.panel(c, panel, field, open) }, comboPlace)
	return field
}

// panel makes the drop-down: the search box, the header and the list of the
// matching records, which follows the query and the records. A row is the
// record of its index, kept while it matches: a click that a setter's records
// reach first, before the window drew them, picks the record now under the
// pointer.
func (d *searchDrop) panel(c *ui.Context, panel ui.Element, field ui.Element, open *ui.Signal[bool]) {
	comboPanel(c, panel)
	least := field.Bounds().W // at least as wide as the field, as ui's combo box
	panel.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Gap(t.Space(1)), style.Width(d.width(c)), style.MinWidth(least))
	}))
	query, hl := ui.NewSignal(""), ui.NewSignal(-1)
	in := ui.TextInput(query)
	in.AutoFocus()
	in.Label(l10n.Search())
	in.Placeholder(l10n.Search())
	// rows are the indexes of the records matching, of version ver; moves
	// counts their changes, and shown reads them for a binding.
	var (
		rows  []int
		ver   int
		moves = ui.NewSignal(0)
	)
	shown := func() []int { moves.Get(); return rows }
	var list *ui.ListElement[int, int]
	choose := func(i int) {
		var after func()
		locked(func() { after = d.pick(ver, i) })
		open.Set(false)
		if after != nil {
			Post(after)
		}
	}
	move := func(to int) {
		if to >= 0 && to < len(rows) {
			hl.Set(to)
			list.ScrollTo(to, 0)
		}
	}
	in.OnTextKey(func(k ui.TextKey) bool {
		if k.Mods != 0 || k.Key != ui.KeyDown && k.Key != ui.KeyUp {
			return false
		}
		if k.Key == ui.KeyDown {
			move(hl.Peek() + 1)
		} else {
			move(hl.Peek() - 1)
		}
		return true
	})
	in.OnSubmit(func() {
		if h := hl.Peek(); h >= 0 && h < len(rows) {
			choose(rows[h])
		}
	})
	// Assistive technology reads the row the arrows are on, none while none is.
	ui.Effect(func() {
		if hl.Get() < 0 {
			in.ActiveDescendant(ui.Element{})
		}
	})
	version := read(d.b, d.ver)
	some := func() bool { return len(shown()) > 0 }
	ui.Show(some, func() {
		if d.header != nil {
			d.header()
		}
	})
	list = ui.List(shown, func(i int) int { return i }, func(i int, lr ui.ListRow) {
		d.row(c, in, hl, shown, i, lr, func() { choose(i) })
	})
	list.Style(style.Dynamic(func() style.Attr {
		n := float32(min(len(shown()), searchDropRows))
		return style.Height(n * searchRowHeight(c))
	}))
	ui.Show(func() bool { return !some() }, func() {
		ui.Text(l10n.NoResults()).Style(style.Dynamic(func() style.Attr {
			t := c.Theme()
			return style.Of(style.TextColor(t.TextMuted), style.Padding(t.Space(1.5), t.Space(2.5)))
		}))
	})
	// The matches follow the query and the records; the highlight starts
	// afresh with them, and with nothing else the widget's setters change.
	matched, seen := false, ""
	ui.Effect(func() {
		q, v := query.Get(), version()
		if matched && q == seen && v == ver {
			return
		}
		matched, seen = true, q
		mu.Lock()
		found := d.match(q)
		h := d.first(q, found)
		mu.Unlock()
		rows, ver = found, v
		moves.Set(moves.Peek() + 1)
		hl.Set(h)
		list.ScrollTo(max(h, 0), style.Start)
	})
}

// row gives the row lr of the list, of record i, its look and behavior:
// filled while the arrows or the pointer are on it, picking its record on a
// click.
func (d *searchDrop) row(c *ui.Context, in *ui.TextInputElement, hl *ui.Signal[int], shown func() []int, i int, lr ui.ListRow, pick func()) {
	e := lr.Element()
	lit := func() bool {
		h, rows := hl.Get(), shown()
		return h >= 0 && h < len(rows) && rows[h] == i
	}
	e.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		bg, fg := highlightOf(t)
		a := style.Of(style.Direction(style.Horizontal), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5)),
			style.Radius(t.Radius), style.Align(style.Center), style.Hover(style.Background(bg), style.TextColor(fg)))
		if tk, scale := skinOf(c); tk != nil && tk.RowHeight > 0 {
			a = style.Of(a, style.MinHeight(tk.RowHeight*scale), style.PaddingY(0))
		}
		if lit() {
			a = style.Of(a, style.Background(bg), style.TextColor(fg))
		}
		return a
	}))
	ui.Effect(func() {
		if lit() {
			in.ActiveDescendant(e)
		}
	})
	e.OnPress(pressed(c)).OnClick(pick) // a click on a row the window showed: the records a setter just gave first
	d.cells(i)
}
