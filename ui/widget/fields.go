package widget

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// FieldsWidget lays out a form: rows of a label and the control it names.
type FieldsWidget struct {
	common[FieldsWidget]
	rows           []*fieldRow
	heads          []*fieldHead
	stacked        bool
	settings       bool
	rowGap, colGap float32
	gapSet         bool
}

// fieldRow is a row of a Fields. Under mu.
type fieldRow struct {
	form  *FieldsWidget
	label *LabelWidget
	w     Control
	key   rune // the label's mnemonic: Alt+key focuses w
	desc  string
	wide  bool // the control under the label, across the form (Wide)
	// action ends the label's line of a wide row, or follows the control (Action).
	action Control
	seen   fieldSeen
}

// fieldSeen is what a row goes by of its label, its control and its action.
type fieldSeen struct {
	text                  string // the label's
	noLabel, offLabel     bool
	hidden, off, noAction bool
}

// fieldHead is a section's heading, shown before row at.
type fieldHead struct {
	label *LabelWidget
	title bool // it has a text: Section("") is a group break
	at    int
}

// Fields makes a form with no rows. Row adds them; by default the labels
// make a column as wide as the widest of them, the controls fill a second
// column, and each label sits at the middle of its control's height, as
// WinForms and GTK's grids lay out a form.
func Fields() *FieldsWidget {
	f := &FieldsWidget{}
	f.init(f)
	return f
}

// Row adds a row after the others: a label showing label, and c. A row
// without a control, or with one already in the form, is not added. The
// label is a Label of its own: Label(i) returns it to style it.
func (f *FieldsWidget) Row(label string, c Control) *FieldsWidget {
	return f.addRow(label, c, false)
}

// Add adds a wide row with no label: c across the form (in SettingsRows,
// across the card's inside), as Row("", c).Wide() does. Describe and Action
// then apply to it as to any row.
func (f *FieldsWidget) Add(c Control) *FieldsWidget { return f.addRow("", c, true) }

// addRow is Row, the row made wide (Wide) when wide is true, in one change.
func (f *FieldsWidget) addRow(label string, c Control, wide bool) *FieldsWidget {
	if c == nil {
		return f
	}
	display, key, at := parseMnemonic(label)
	l := Label(display)
	f.change(func() {
		if f.has(c, -1) {
			return
		}
		r := &fieldRow{form: f, label: l, w: c, key: key, wide: wide}
		w := c.base()
		if key != 0 {
			l.marked = at + 1
		}
		l.hiddenBy = func() bool { return w.hidden }
		l.disabledBy = func() bool { return w.disabled }
		r.seen = r.look()
		l.row, w.row = r, r
		f.rows = append(f.rows, r)
		adopt(&f.core, c)
		f.relay()
	})
	return f
}

// look returns what the row goes by now. Under mu.
func (r *fieldRow) look() fieldSeen {
	return fieldSeen{
		text: r.label.text, noLabel: r.label.hidden, offLabel: r.label.disabled,
		hidden: r.w.base().hidden, off: r.w.base().disabled,
		noAction: r.action != nil && r.action.base().hidden,
	}
}

// follow tells the form, the label and the control that the row changed, where
// what changed of one of them is what the others go by. Under mu.
func (r *fieldRow) follow() {
	now := r.look()
	if now == r.seen {
		return
	}
	r.seen = now
	r.label.changed()
	r.w.base().changed()
	r.form.relay()
}

// relay tells the form that it changed, and its headings, which hide with their
// rows. Under mu.
func (f *FieldsWidget) relay() {
	f.changed()
	for _, h := range f.heads {
		h.label.changed()
	}
}

// rowName is the name the row of a Fields gives the control: its label's text,
// "" for none. Under mu.
func (b *core) rowName() string {
	if b.row == nil || b.row.label.hidden {
		return ""
	}
	return b.row.label.text
}

// Section adds a heading, in bold, across the form's width before the rows
// that follow it, up to the next Section. The rows of all sections share one
// label column, and a section after the first has more room above it than a
// row has. A section whose rows are all hidden hides its heading and its room.
// In SettingsRows each section is a card, the heading above it, and each card
// has its own columns. An empty title makes a group break: the room a section
// has above it and no heading, so no node for assistive technology; there is
// none first, nor where the section's rows are all hidden. In SettingsRows it
// starts a card.
func (f *FieldsWidget) Section(title string) *FieldsWidget {
	l := Label(title)
	l.role = &headingText
	f.change(func() {
		h := &fieldHead{l, title != "", len(f.rows)}
		l.hiddenBy = func() bool { return !anyShown(f.section(h)) }
		f.heads = append(f.heads, h)
		f.relay()
	})
	return f
}

// section returns the rows of the section h starts, or those before the first
// for nil. Under mu.
func (f *FieldsWidget) section(h *fieldHead) []*fieldRow {
	start, end := 0, len(f.rows)
	for i, o := range f.heads {
		if o == h {
			start = h.at
			if i+1 < len(f.heads) {
				end = f.heads[i+1].at
			}
			break
		}
		if h == nil {
			end = o.at
			break
		}
	}
	return f.rows[start:end]
}

// anyShown reports whether one of rows shows. Under mu.
func anyShown(rows []*fieldRow) bool {
	for _, r := range rows {
		if !r.w.base().hidden {
			return true
		}
	}
	return false
}

// spaced reports whether h has the room of a section above it: it shows, and a
// row above it does. Under mu.
func (f *FieldsWidget) spaced(h *fieldHead) bool {
	return h != nil && anyShown(f.rows[:h.at]) && anyShown(f.section(h))
}

// Describe sets the description of the last row added: a line in TextMuted
// under its label, which wraps, read as its control's description. "" removes
// it. Before any row it does nothing.
func (f *FieldsWidget) Describe(text string) *FieldsWidget {
	f.change(func() {
		if n := len(f.rows); n > 0 {
			f.rows[n-1].desc = text
			f.rows[n-1].w.base().changed() // it reads it
		}
	})
	return f
}

// Wide makes the last row added a wide one: its label, and its description,
// across the form's width, and its control under them, as wide as the form
// (in SettingsRows, as the card's inside) unless its Align says otherwise.
// A wide row with an empty label has no label. Stacked rows are all wide.
// Before any row it does nothing.
func (f *FieldsWidget) Wide() *FieldsWidget {
	f.change(func() {
		if n := len(f.rows); n > 0 {
			f.rows[n-1].wide = true
		}
	})
	return f
}

// Action gives the last row added an action control, such as a LinkLabel:
// at the right end of its label's line when the row is wide (Wide, Stacked),
// after its control otherwise. A second call replaces it; nil removes it.
// A control already in the form, but this row's own action, is not taken.
// Before any row it does nothing.
func (f *FieldsWidget) Action(c Control) *FieldsWidget {
	f.change(func() {
		if n := len(f.rows); n > 0 && (c == nil || !f.has(c, n-1)) {
			r := f.rows[n-1]
			if r.action != nil {
				r.action.base().row = nil
			}
			if r.action = c; c != nil {
				c.base().row = r
			}
			r.seen = r.look()
		}
	})
	return f
}

// has reports whether c is a control or an action of a row, but the action
// of row skip. Under mu.
func (f *FieldsWidget) has(c Control, skip int) bool {
	for i, r := range f.rows {
		if r.w == c || i != skip && r.action == c {
			return true
		}
	}
	return false
}

// says is what assistive technology reads of the control beside its name: its
// error, the row's description, and its tooltip after it. "" leaves it its
// tooltip. Under mu.
func (r *fieldRow) says() string {
	if r.desc == "" {
		return ""
	}
	b, s := r.w.base(), r.desc
	if b.tooltip != "" {
		// A description that ends a sentence takes a space, others ". ".
		sep := ". "
		if last, _ := utf8.DecodeLastRuneInString(s); strings.ContainsRune(".!?…:", last) {
			sep = " "
		}
		s += sep + b.tooltip
	}
	if b.errMsg != "" {
		s = b.errMsg + "\n" + s
	}
	return s
}

// Stacked puts each label above its control, over the form's width, as a
// VBox of a label and a control does, instead of in a column of their own.
func (f *FieldsWidget) Stacked() *FieldsWidget {
	f.change(func() { f.stacked, f.settings = true, false })
	return f
}

// SettingsRows lays the form out as a page of settings: each section is a
// card (the skin's SettingsCard look, else its Card look), its heading above
// it, and rows before the first Section make a card with no heading. In a
// card each label takes the width the control leaves and wraps, the control
// sits at the right edge in its own size (a control's Align overrides), and a
// divider separates one row from the next. A hidden control takes its label
// and its divider away, and a section whose rows are all hidden its card. Of
// Stacked and SettingsRows, the last call wins. A ProgressBar and an empty
// ListBox have no width in the fit column, and a ListBox with items or a
// table a narrow one: give them SetSize, or make their row Wide. The label column is
// no narrower than its longest word, so in a narrow window the controls are
// pushed toward or past the right edge (a ComboBox beside "Notifications"
// needs about 229 DIPs): give the window a SetMinimumSize wide enough. In a
// ScrollPanel use Vertical, or the form gets no width to wrap at.
func (f *FieldsWidget) SettingsRows() *FieldsWidget {
	f.change(func() { f.settings, f.stacked, buildCards = true, false, (*FieldsWidget).cards })
	return f
}

// buildCards builds a form of SettingsRows (cards), set by SettingsRows: an
// app that lays out no settings page does not link the cards.
var buildCards func(f *FieldsWidget, c *ui.Context, gaps func() fieldGaps) ui.Element

// Gap sets the space between rows, and between the label column and the
// control column, in DIPs; stacked, between a label and its control. The
// default is the theme's: 2 units between rows and 3 between the columns,
// or 1 between a stacked label and its control. In SettingsRows the row gap
// applies on each side of a divider.
func (f *FieldsWidget) Gap(row, col int) *FieldsWidget {
	f.change(func() { f.rowGap, f.colGap, f.gapSet = float32(max(row, 0)), float32(max(col, 0)), true })
	return f
}

// Label returns the label of row i, from 0, or nil if there is no such row.
func (f *FieldsWidget) Label(i int) *LabelWidget {
	mu.Lock()
	defer mu.Unlock()
	if i < 0 || i >= len(f.rows) {
		return nil
	}
	return f.rows[i].label
}

// fieldGaps are the spaces of a form, in DIPs.
type fieldGaps struct {
	row, col float32 // between the rows, and the columns or a label and its action
	under    float32 // between a label and its control under it
	section  float32 // above a section after the first
}

// gaps returns the spaces of the form, for a binding.
func (f *FieldsWidget) gaps(c *ui.Context) func() fieldGaps {
	type given struct {
		set      bool
		row, col float32
	}
	own := read(&f.core, func() given { return given{f.gapSet, f.rowGap, f.colGap} })
	return func() fieldGaps {
		t, g := c.Theme(), own()
		if g.set {
			return fieldGaps{g.row, g.col, g.col, t.Space(4)}
		}
		return fieldGaps{t.Space(2), t.Space(3), t.Space(1), t.Space(4)}
	}
}

// remake lays the form out anew as Stacked or SettingsRows changes it.
func (f *FieldsWidget) remake(c *ui.Context, place func()) {
	ui.DynamicOn(read(&f.core, func() [2]bool { return [2]bool{f.stacked, f.settings} }), func([2]bool) { place() })
}

// fieldLine is a line of a form: a heading, or a row.
type fieldLine struct {
	head *fieldHead
	row  *fieldRow
}

// lines returns the lines of the form, in order. Under mu.
func (f *FieldsWidget) lines() []fieldLine {
	ls := make([]fieldLine, 0, len(f.rows)+len(f.heads))
	heads := f.heads
	for i, r := range f.rows {
		for len(heads) > 0 && heads[0].at == i {
			ls, heads = append(ls, fieldLine{head: heads[0]}), heads[1:]
		}
		ls = append(ls, fieldLine{row: r})
	}
	return ls
}

func (f *FieldsWidget) build(c *ui.Context) ui.Element {
	mu.Lock()
	stacked, settings := f.stacked, f.settings
	mu.Unlock()
	gaps := f.gaps(c)
	if settings {
		return buildCards(f, c, gaps)
	}
	var e ui.Element
	if stacked {
		e = ui.Column().Style(style.Gap(func() float32 { return gaps().row }))
	} else {
		e = ui.Box().Style(style.Columns(style.Tracks(style.FitContent(), style.Fr(1))),
			style.GapX(func() float32 { return gaps().col }), style.GapY(func() float32 { return gaps().row }))
	}
	return e.Children(func() {
		ui.For(read(&f.core, f.lines), func(l fieldLine) fieldLine { return l }, func(l fieldLine) {
			switch {
			case l.row == nil:
				f.heading(l.head, gaps)
			case stacked:
				f.stack(c, l.row, gaps)
			default:
				f.cells(c, l.row, gaps)
			}
		})
	})
}

// heading makes the heading h across the form: its title, or for a group break
// the room a section has above it, in a row of its own between two row gaps.
func (f *FieldsWidget) heading(h *fieldHead, gaps func() fieldGaps) {
	spaced := read(&f.core, func() bool { return f.spaced(h) })
	if !h.title {
		room := func() float32 {
			g := gaps()
			return max(g.section-g.row, 0)
		}
		ui.Box().Style(style.ColumnSpan(2), style.Height(room)).Hidden(func() bool { return !spaced() || room() == 0 })
		return
	}
	renderCell(h.label, horizontal, nil, func(e ui.Element) {
		e.Role(ui.RoleHeading).Style(style.ColumnSpan(2), style.MarginTop(func() float32 {
			if !spaced() {
				return 0
			}
			return gaps().section
		}))
	})
}

// cards makes the form of SettingsRows: the rows of each section in a card, its
// title above it, outside the card. A section whose rows are all hidden has
// neither.
func (f *FieldsWidget) cards(c *ui.Context, gaps func() fieldGaps) ui.Element {
	return ui.Column().Children(func() {
		ui.For(read(&f.core, func() []*fieldHead {
			return append([]*fieldHead{nil}, f.heads...) // nil: the rows before the first Section
		}), func(h *fieldHead) *fieldHead { return h }, func(h *fieldHead) { f.card(c, h, gaps) })
	})
}

// card makes the card of the section of h, as Card draws one: the grid of its
// rows.
func (f *FieldsWidget) card(c *ui.Context, h *fieldHead, gaps func() fieldGaps) {
	space := func(n float32) func() float32 { return func() float32 { return c.Theme().Space(n) } }
	spaced := read(&f.core, func() bool { return f.spaced(h) })
	above := func() float32 {
		if !spaced() {
			return 0
		}
		return gaps().section
	}
	titled := h != nil && h.title
	if titled {
		renderCell(h.label, vertical, nil, func(e ui.Element) {
			e.Role(ui.RoleHeading).Style(style.MarginTop(above), style.MarginBottom(space(1.5)))
		})
	}
	win, own := windowOf(c), &core{}
	own.lookAs(skinhook.KindSettingsCard)
	// shown is whether each row of the section shows, for the tracks.
	shown := read(&f.core, func() (n int) {
		for _, r := range f.section(h) {
			if !r.w.base().hidden {
				n++
			}
		}
		return n
	})
	g := ui.Box()
	g.Hidden(func() bool { return shown() == 0 })
	g.Style(style.Columns(style.Tracks(style.Fr(1).MinContent(), style.FitContent())),
		style.GapX(func() float32 { return gaps().col }), style.GapY(func() float32 { return gaps().row }),
		style.Dynamic(func() style.Attr {
			t := c.Theme()
			a := []style.Attr{style.Padding(t.Space(1), t.Space(3)), style.BorderWidth(1), style.BorderColor(t.Border),
				style.Radius(t.Radius), style.Background(t.Surface)}
			if !titled {
				a = append(a, style.MarginTop(above()))
			}
			tk, scale := skinOf(c)
			if tk == nil {
				return style.Of(a...)
			}
			a = append(a, style.Radius(tk.RadiusCard))
			if sh := tk.CardShadow; sh.Color.A != 0 {
				a = append(a, style.Shadow(style.BoxShadow{Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread, Color: sh.Color}))
			}
			if least := tk.SettingsRowHeight * scale; least > 0 {
				// A row is at least its SettingsRowHeight: the grid's rows, one
				// track each, those of the fields at least that high.
				var rows []style.Track
				for i := range shown() {
					if i > 0 {
						rows = append(rows, style.FitContent()) // the divider
					}
					rows = append(rows, style.FitContent().Min(least))
				}
				a = append(a, style.Rows(style.Tracks(rows...)))
			}
			return style.Of(a...)
		}))
	g.Style(style.Dynamic(func() style.Attr {
		win.skin.Get()
		t, hc := c.Theme(), c.Preferences().HighContrast
		edges := ownEdges{g.BorderWidths(), g.Radii()}
		mu.Lock()
		defer mu.Unlock()
		return own.styleAttrs(t, hc, edges, false)
	}))
	g.Children(func() {
		ui.For(read(&f.core, func() []*fieldRow { return slices.Clone(f.section(h)) }), func(r *fieldRow) *fieldRow { return r }, func(r *fieldRow) {
			ui.Divider().Style(style.ColumnSpan(2)).Hidden(read(&f.core, func() bool {
				rows := f.section(h)
				return r.w.base().hidden || !anyShown(rows[:max(slices.Index(rows, r), 0)])
			}))
			f.cells(c, r, gaps)
		})
	})
}

// fieldShape is what the elements of a row are made by.
type fieldShape struct {
	wide, bare, described, settings bool
	action                          *Control
	align                           Align // the label's, with an action
}

// shaped makes the elements of r with fn, anew as its shape changes: the
// control keeps what it does across it (keep).
func (f *FieldsWidget) shaped(r *fieldRow, fn func(s fieldShape)) {
	ui.DynamicOn(read(&f.core, func() fieldShape {
		s := fieldShape{wide: r.wide, described: r.desc != "", settings: f.settings}
		s.bare = r.wide && r.label.text == ""
		if r.action != nil && !r.action.base().hidden { // a hidden action leaves the row as with none
			s.action, s.align = r.action.base().boxed(r.action), r.label.place.align
		}
		return s
	}), fn)
}

// control makes the control of r laid out along d: the row's label names it, its
// description describes it, and the label's key focuses it, or the first
// control in it that takes the focus.
func (r *fieldRow) control(d direction, cell func(e ui.Element)) {
	b := r.w.base()
	renderCell(r.w, d, nil, func(e ui.Element) {
		e.FormLabel(read(b, b.rowName))
		e.FormSays(read(b, r.says))
		if r.key != 0 {
			registerMnemonic(read(b, func() rune {
				if r.label.disabled {
					return 0
				}
				return r.key
			}), e, false, nil)
		}
		if cell != nil {
			cell(e)
		}
	})
}

// describe makes the description of r, where its label shows.
func (r *fieldRow) describe(c *ui.Context) {
	ui.Text(read(&r.form.core, func() string { return r.desc })).
		Style(style.TextColor(func() style.Color { return c.Theme().TextMuted })).
		Hidden(read(&r.form.core, r.label.isHidden)).
		Disabled(read(&r.form.core, func() bool { return r.w.base().disabled }))
}

// stack makes r as one element: a column of its label, with its action at the
// end of the line, its description and its control, stretched unless its Align
// says otherwise. In a grid it is across both columns, and a label with no text
// has no element.
func (f *FieldsWidget) stack(c *ui.Context, r *fieldRow, gaps func() fieldGaps) {
	f.shaped(r, func(s fieldShape) { f.stacked1(c, r, s, gaps) })
}

func (f *FieldsWidget) stacked1(c *ui.Context, r *fieldRow, s fieldShape, gaps func() fieldGaps) {
	col := ui.Column().Style(style.ColumnSpan(2), style.Gap(func() float32 { return gaps().under }))
	col.Hidden(read(&f.core, func() bool { return r.w.base().hidden }))
	if s.settings {
		// A control wider than the card is the card's to clip: the columns
		// do not make room for it, which would shrink the other rows' controls.
		col.Style(style.MaxWidth(style.Percent(100)))
		if s.bare {
			col.Style(style.AlignSelf(style.Center)) // no label line: the control in the middle of its band, as a row's is
		}
	}
	col.Children(func() {
		f.labelLine(r, s, gaps)
		if s.described && !s.bare {
			r.describe(c)
		}
		r.control(vertical, nil)
	})
}

// labelLine makes the label of a row over its control, and its action at the end
// of the label's line: a row of the two, the label growing, both at its middle.
// A label with an Align of its own sits by it in the room left of the action.
func (f *FieldsWidget) labelLine(r *fieldRow, s fieldShape, gaps func() fieldGaps) {
	if s.action == nil {
		if !s.bare {
			renderCell(r.label, vertical, nil, func(e ui.Element) {
				e.Style(style.Dynamic(read(&r.label.core, func() style.Attr {
					if r.label.place.align == 0 {
						return style.AlignSelf(style.Start)
					}
					return style.Attr{}
				})))
			})
		}
		return
	}
	line := ui.Row().Style(style.Gap(func() float32 { return gaps().col }), style.Justify(style.End), style.Align(style.Center))
	line.Children(func() {
		middle := func(e ui.Element) { e.Style(style.AlignSelf(style.Center)) }
		switch {
		case s.bare:
		case s.align != 0:
			// The label fills the line, so a box of that room places it.
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Justify(s.align.ui())).
				Children(func() { renderCell(r.label, horizontal, nil, middle) })
		default:
			renderCell(r.label, horizontal, nil, func(e ui.Element) {
				middle(e)
				e.Style(style.Grow(1), style.MinWidth(0)) // a long word clips, not push the action out
			})
		}
		render(*s.action, horizontal, nil)
	})
}

// cells makes r in a grid: its label, with its description under it, and its
// control, across its column where it asks, else stretched or, in SettingsRows,
// at its end. A wide row is one cell (stacked1).
func (f *FieldsWidget) cells(c *ui.Context, r *fieldRow, gaps func() fieldGaps) {
	f.shaped(r, func(s fieldShape) {
		if s.wide {
			f.stacked1(c, r, s, gaps)
			return
		}
		label := func(e ui.Element) {
			e.Style(style.Dynamic(read(&r.label.core, func() style.Attr {
				p := r.label.place
				across := style.JustifySelf(style.Start)
				if p.align != 0 {
					across = style.JustifySelf(p.align.ui())
				}
				if p.valign != 0 {
					return across
				}
				return style.Of(across, style.AlignSelf(style.Center))
			})))
		}
		if s.described {
			col := ui.Column()
			label(col)
			col.Hidden(read(&r.label.core, r.label.isHidden)).Children(func() {
				render(r.label, horizontal, nil)
				r.describe(c)
			})
		} else {
			renderCell(r.label, horizontal, nil, label)
		}
		// Where the label is hidden its cell stays, or the control is in it.
		ui.Box().Hidden(read(&f.core, func() bool { return !r.label.hidden || r.w.base().hidden }))
		// cell places the control's cell: the control, or a row of it and the action.
		cell := func(e ui.Element) {
			e.Style(style.Dynamic(read(r.w.base(), func() style.Attr {
				b := r.w.base()
				var as []style.Attr
				if b.place.align != 0 {
					as = append(as, style.JustifySelf(b.place.align.ui()))
				} else if s.settings && s.action == nil {
					as = append(as, style.JustifySelf(style.End))
				} else if s.settings {
					as = append(as, style.Justify(style.End), style.MaxWidth(style.Percent(100))) // as wide as its column, which may be narrower than the two
				}
				// A control keeps its own height next to a wrapped label, and sits
				// at its middle, as the label does.
				if s.settings && b.place.valign == 0 && !b.fills {
					as = append(as, style.AlignSelf(style.Center))
				}
				return style.Of(as...)
			})))
		}
		if s.action == nil {
			r.control(horizontal, cell)
			return
		}
		row := ui.Row().Style(style.Gap(func() float32 { return gaps().col }), style.Align(style.Center))
		cell(row)
		row.Hidden(read(&f.core, func() bool { return r.w.base().hidden })).Children(func() {
			r.control(horizontal, func(e ui.Element) {
				e.Style(style.Dynamic(read(r.w.base(), func() style.Attr {
					p := r.w.base().place
					var as []style.Attr
					if _, text := r.w.(*TextBoxWidget); text && s.settings && r.w.base().style.set&(pWidth|pMinWidth) == 0 {
						// As wide as a text box alone (80, the least of ui's inputs), it
						// gives the action its room where there is less.
						as = append(as, style.Width(80), style.MinWidth(0))
					}
					if p.align == 0 && !s.settings {
						as = append(as, style.Grow(1)) // fills the cell, as the control alone does
					}
					if !s.settings && p.valign == 0 {
						as = append(as, style.AlignSelf(style.Stretch)) // down the cell too, as the control alone does
					}
					return style.Of(as...)
				})))
			})
			render(*s.action, horizontal, nil)
		})
	})
}

func (f *FieldsWidget) children() []Control {
	var cs []Control
	for _, r := range f.rows {
		cs = append(cs, r.label, r.w)
		if r.action != nil {
			cs = append(cs, r.action)
		}
	}
	return cs
}
