package widget

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// LookUpEditWidget is a field that picks one record of a list by its key:
// its drop-down shows the records in columns, which typing filters, and
// the field shows the chosen record's text (DevExpress's LookUpEdit).
type LookUpEditWidget[T any, K comparable] struct {
	common[LookUpEditWidget[T, K]]
	key      func(*T) K
	text     func(*T) string
	cols     []Column[T] // the columns shown: those not Hidden
	heads    bool        // a column has a title: the header shows
	items    []T
	gen      int // how many times the items were set: a choice made among those before is stale
	sel      int // the index of the chosen record, -1 for none
	input    mirror[string]
	onSelect func(k K, ok bool)
	search   bool         // the search panel is on
	open     mirror[bool] // the search panel's drop-down shows
	drop     searchDrop
}

// LookUpEdit creates a LookUpEdit: key names a record, text is what the
// field shows of the chosen one, and cols are the drop-down's columns, of
// which it reads Title, Text, Width, MinWidth, Align and Hidden. With no
// column the drop-down shows text alone.
func LookUpEdit[T any, K comparable](key func(*T) K, text func(*T) string, cols ...Column[T]) *LookUpEditWidget[T, K] {
	l := &LookUpEditWidget[T, K]{key: key, text: text, sel: -1}
	for _, c := range cols {
		if !c.Hidden {
			l.cols = append(l.cols, c)
			l.heads = l.heads || c.Title != ""
		}
	}
	l.drop = searchDrop{
		b: &l.core, open: &l.open,
		value: func() string {
			if l.sel < 0 {
				return ""
			}
			return l.text(&l.items[l.sel])
		},
		ver:   func() int { return l.gen },
		match: l.searchMatching,
		first: func(string, []int) int { return -1 },
		pick: func(v, i int) func() {
			if v != l.gen || i >= len(l.items) { // the records changed under the list
				return nil
			}
			l.input.set(l.text(&l.items[i]))
			return l.choose(i)
		},
		header: l.header,
		cells:  l.liveCells,
		width:  func(c *ui.Context) float32 { return max(l.panelWidth(c), c.Theme().Space(60)) },
	}
	l.init(l)
	l.lookAs(skinhook.KindField) // typed into, as a TextBox
	return l
}

// SetItems sets the records, keeping the selection if its key is still
// one of them.
func (l *LookUpEditWidget[T, K]) SetItems(items []T) *LookUpEditWidget[T, K] {
	items = slices.Clone(items) // the caller's slice may change
	l.change(func() {
		was, had := "", l.sel >= 0
		var k K
		if had {
			k, was = l.key(&l.items[l.sel]), l.text(&l.items[l.sel])
		}
		l.items, l.sel = items, -1
		l.gen++
		if had {
			l.sel = l.index(k)
		}
		switch {
		case l.sel >= 0:
			if now := l.text(&l.items[l.sel]); now != was && l.input.value == was {
				l.input.set(now)
			}
		case had:
			l.input.set("")
		}
	})
	return l
}

// index returns the index of the record of key k, -1 for none. Under mu.
func (l *LookUpEditWidget[T, K]) index(k K) int {
	for i := range l.items {
		if l.key(&l.items[i]) == k {
			return i
		}
	}
	return -1
}

// Selected returns the key of the chosen record, and whether one is.
func (l *LookUpEditWidget[T, K]) Selected() (K, bool) {
	mu.Lock()
	defer mu.Unlock()
	var k K
	if l.sel < 0 {
		return k, false
	}
	return l.key(&l.items[l.sel]), true
}

// SetSelected chooses the record of key k, firing no event; a key that is
// not a record is ignored.
func (l *LookUpEditWidget[T, K]) SetSelected(k K) *LookUpEditWidget[T, K] {
	l.change(func() {
		if i := l.index(k); i >= 0 {
			l.sel = i
			l.input.set(l.text(&l.items[i]))
		}
	})
	return l
}

// Unselect chooses no record, firing no event.
func (l *LookUpEditWidget[T, K]) Unselect() *LookUpEditWidget[T, K] {
	l.change(func() {
		l.sel = -1
		l.input.set("")
	})
	return l
}

// OnSelect runs fn on the event goroutine when the user chooses a record
// (ok true) or empties the field (ok false). A setter does not run it.
func (l *LookUpEditWidget[T, K]) OnSelect(fn func(k K, ok bool)) *LookUpEditWidget[T, K] {
	l.change(func() { l.onSelect = fn })
	return l
}

// SetSearchPanel turns the search panel on or off (off by default). On, the
// field takes no typing and shows the chosen record's text; its drop-down
// has a search box over the records, which shows those of which a column
// shown (the text, with no column) holds what is typed, case ignored, as
// the DataGridView's search does. Up and Down in the search box move the
// highlighted record, Enter chooses it, Escape closes the drop-down. Only
// the records in view are built, however many there are (DevExpress's
// SearchLookUpEdit).
func (l *LookUpEditWidget[T, K]) SetSearchPanel(on bool) *LookUpEditWidget[T, K] {
	l.change(func() {
		if l.search && !on {
			l.open.set(false) // the drop-down goes with the panel
		}
		l.search = on
	})
	return l
}

// choose makes record i the choice, as the user did, or none for -1, and
// returns OnSelect's run if that changed the choice. Under mu.
func (l *LookUpEditWidget[T, K]) choose(i int) func() {
	if i == l.sel {
		return nil
	}
	l.sel = i
	l.changed()
	fn := l.onSelect
	if fn == nil {
		return nil
	}
	var k K
	if i >= 0 {
		k = l.key(&l.items[i])
	}
	return func() { fn(k, i >= 0) }
}

// texts returns record i's text and its cells' texts. Under mu.
func (l *LookUpEditWidget[T, K]) texts(i int) (string, []string) {
	r := &l.items[i]
	if len(l.cols) == 0 {
		s := l.text(r)
		return s, []string{s}
	}
	cells := make([]string, len(l.cols))
	for j, col := range l.cols {
		cells[j] = col.Text(r)
	}
	return l.text(r), cells
}

func (l *LookUpEditWidget[T, K]) build(c *ui.Context) ui.Element {
	frame := ui.Row().Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(t.Border), style.Background(t.Surface),
			style.Align(style.Center), style.MinWidth(t.Space(35)), partHeight(c))
	}))
	fieldLook(c, frame, true)
	return frame.Children(func() {
		ui.DynamicOn(read(&l.core, func() bool { return l.search }), func(on bool) {
			if on {
				l.drop.build(c)
			} else {
				l.buildField(c)
			}
		})
	})
}

// buildField makes the input, its drop-down and the chevron.
func (l *LookUpEditWidget[T, K]) buildField(c *ui.Context) {
	s := l.input.signal(&l.core, "text")
	cb := ui.ComboboxBase(s)
	l.takesFocus(cb.Input.Element)
	cb.Input.Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Grow(1), style.Padding(t.Space(1.5), t.Space(3)), style.BorderWidth(0), style.Background(style.Color{}))
	}))
	cb.Input.ContentWidth(inputWidth)
	cb.Input.AutoComplete(ui.AutoCompleteList)
	cb.Input.OnChange(func() { locked(func() { l.input.commit(&l.core, s) }) })
	win := windowOf(c)
	cb.Input.OnSubmit(func() { acceptForm(win) }) // Enter clicks the form's accept button
	// Leaving the field closes the options, as ui's own OnFocus, which this
	// one replaces, and puts the chosen record's text back: a free text is
	// never a value. Leaving it emptied chooses none.
	cb.Input.OnFocus(func(in bool) {
		if !in {
			cb.Close()
			win.catchUp() // a pointer leaving it skips BeforeInput: put back what a setter just chose
			l.left(s)
		}
	})
	gen := read(&l.core, func() int { return l.gen })
	cb.Popup(func(panel ui.Element) {
		comboPanel(c, panel)
		panel.Style(style.Dynamic(func() style.Attr { return style.MaxHeight(c.Theme().Space(70)) })) // as ui's combo box before 1.0
		if len(l.cols) > 0 {
			// A long text clips in its cell, rather than widening every row.
			panel.Style(style.Dynamic(func() style.Attr { return style.Width(l.panelWidth(c)) }))
		}
		type key struct {
			q string
			v int
		}
		ui.DynamicOn(func() key {
			q := ""
			if cb.Filtering() {
				q = strings.ToLower(strings.TrimSpace(s.Get()))
			}
			return key{q, gen()}
		}, func(k key) {
			type row struct {
				i     int
				text  string
				cells []string
			}
			var rows []row
			mu.Lock()
			if k.v == l.gen {
				for _, i := range l.matching(k.q) {
					text, cells := l.texts(i)
					rows = append(rows, row{i, text, cells})
				}
			}
			mu.Unlock()
			if len(rows) == 0 {
				return
			}
			l.header()
			for _, r := range rows {
				item := cb.Item(r.text)
				item.OnPress(pressed(c)) // a click on what the window showed: the options a setter just gave first
				item.Style(style.Dynamic(func() style.Attr {
					t := c.Theme()
					bg, fg := highlightOf(t)
					a := style.Of(style.Direction(style.Horizontal), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5)),
						style.Radius(t.Radius), style.Checked(style.Background(bg), style.TextColor(fg)))
					if tk, scale := skinOf(c); tk != nil && tk.RowHeight > 0 {
						a = style.Of(a, style.MinHeight(tk.RowHeight*scale), style.PaddingY(0), style.Align(style.Center))
					}
					return a
				}))
				item.OnClick(func() {
					var after func()
					locked(func() {
						// ui may choose among the options of the last frame: one of
						// items set since names a record that moved or went.
						if k.v == l.gen && r.i < len(l.items) {
							l.input.commit(&l.core, s)
							after = l.choose(r.i)
						}
					})
					if after != nil {
						Post(after)
					}
				})
				item.Children(func() { l.cells(r.cells) })
			}
		})
		cb.Empty(func() {
			ui.Text(l10n.NoResults()).Style(style.Dynamic(func() style.Attr {
				t := c.Theme()
				return style.Of(style.TextColor(t.TextMuted), style.Padding(t.Space(1.5), t.Space(2.5)))
			}))
		})
	})
	chevron(c, false)
	ui.Box().Style(style.Dynamic(func() style.Attr { return style.Width(c.Theme().Space(1)) })) // the chevron's margin at the end
}

// left puts the chosen record's text back in s as the focus leaves the
// field, or chooses none if it was emptied.
func (l *LookUpEditWidget[T, K]) left(s *ui.Signal[string]) {
	var (
		after func()
		v     string
	)
	locked(func() {
		switch {
		case strings.TrimSpace(s.Peek()) == "":
			after = l.choose(-1)
		case l.sel >= 0:
			v = l.text(&l.items[l.sel])
		}
	})
	s.Set(v)
	locked(func() { l.input.commit(&l.core, s) })
	if after != nil {
		Post(after)
	}
}

// cells makes a row's cells, of texts: the record's text alone with no
// column.
func (l *LookUpEditWidget[T, K]) cells(texts []string) {
	if len(l.cols) == 0 {
		for _, s := range texts {
			ui.Text(s).Style(style.SingleLine(true))
		}
		return
	}
	for j, col := range l.cols {
		s := ""
		if j < len(texts) {
			s = texts[j]
		}
		l.cell(col, func() { ui.Text(s).Style(style.SingleLine(true)) })
	}
}

// liveCells makes the cells of record i, which follow the records: a row of
// the search panel's list stays while its index matches.
func (l *LookUpEditWidget[T, K]) liveCells(i int) {
	text := func(col *Column[T]) func() string {
		return read(&l.core, func() string {
			switch {
			case i >= len(l.items):
				return ""
			case col == nil:
				return l.text(&l.items[i])
			}
			return col.Text(&l.items[i])
		})
	}
	if len(l.cols) == 0 {
		ui.Text(text(nil)).Style(style.SingleLine(true))
		return
	}
	for j := range l.cols {
		col := &l.cols[j]
		l.cell(*col, func() { ui.Text(text(col)).Style(style.SingleLine(true)) })
	}
}

// cell makes a cell of col, of its width, holding what fn makes: the
// header's and every row's alike, so that they line up.
func (l *LookUpEditWidget[T, K]) cell(col Column[T], fn func()) {
	c := ui.Current()
	box := ui.Row().Style(style.Dynamic(func() style.Attr {
		a := style.Of(style.Align(style.Center), style.Overflow(style.Clip))
		if col.Width > 0 {
			a = style.Of(a, style.Width(col.Width*c.Preferences().TextScale), style.NoShrink(true))
		} else {
			a = style.Of(a, style.Grow(1), style.MinWidth(0)) // the panel's width holds its MinWidth
		}
		switch col.Align {
		case Center:
			a = style.Of(a, style.Justify(style.Center))
		case End:
			a = style.Of(a, style.Justify(style.End))
		}
		return a
	}))
	box.Children(fn)
}

// panelWidth is how wide the drop-down's columns need it: at least as the
// field, which ui's MinWidth gives.
func (l *LookUpEditWidget[T, K]) panelWidth(c *ui.Context) float32 {
	t, scale := c.Theme(), c.Preferences().TextScale
	pad, gap, flexMin := t.Space(2.5), t.Space(2), t.Space(15) // flexMin: the grid's least width of a shared column
	need := 2*(t.Space(1)+pad) + 2
	for i, col := range l.cols {
		if i > 0 {
			need += gap
		}
		if col.Width > 0 {
			need += col.Width * scale
		} else {
			need += max(col.MinWidth*scale, flexMin)
		}
	}
	return need
}

// header makes the drop-down's header, when a column has a title.
func (l *LookUpEditWidget[T, K]) header() {
	if !l.heads {
		return
	}
	c := ui.Current()
	ui.Row().Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5)))
	})).Children(func() {
		for _, col := range l.cols {
			l.cell(col, func() { ui.Text(col.Title).Style(style.SingleLine(true), style.FontWeight(style.Semibold)) })
		}
	})
}

// matching returns the indexes of the records of which text or a shown
// column holds q (lower case), those whose text starts with it first; all
// of them for an empty q. Under mu.
func (l *LookUpEditWidget[T, K]) matching(q string) []int {
	var starts, holds []int
	has := func(s string) bool { return strings.Contains(strings.ToLower(s), q) }
	for i := range l.items {
		r := &l.items[i]
		text := strings.ToLower(l.text(r))
		if strings.HasPrefix(text, q) {
			starts = append(starts, i)
			continue
		}
		ok := strings.Contains(text, q)
		for _, col := range l.cols {
			ok = ok || has(col.Text(r))
		}
		if ok {
			holds = append(holds, i)
		}
	}
	return append(starts, holds...)
}

// searchMatching returns the indexes of the records of which a column shown
// (the text, with no column) holds q, case ignored, in their order; all of
// them for an empty q. Under mu.
func (l *LookUpEditWidget[T, K]) searchMatching(q string) []int {
	q = strings.ToLower(q)
	has := func(s string) bool { return strings.Contains(strings.ToLower(s), q) }
	var out []int
	for i := range l.items {
		r := &l.items[i]
		ok := q == ""
		if !ok && len(l.cols) == 0 {
			ok = has(l.text(r))
		}
		for _, col := range l.cols {
			ok = ok || has(col.Text(r))
		}
		if ok {
			out = append(out, i)
		}
	}
	return out
}
