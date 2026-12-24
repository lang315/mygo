package widget

import (
	"maps"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Folding the groups of a grid: the rows of a folded group are left out of
// the lines the window shows (gridFrame.order), and of nothing else.

// gridFold is what a grid keeps of its folding, made at the first call that
// asks for it (enableFolding), through whose functions alone the grid reaches
// it, so that a grid that never folds links none of it. Under mu.
type gridFold[T any, K comparable] struct {
	on     bool
	view   *ViewMode       // the grid's: a ListView's icon views fold nothing
	closed map[string]bool // the titles of the groups folded
	gen    uint64          // counts the changes of on and closed

	// head makes the header of the line ln.
	head func(f *gridFrame[T, K], ln *gridLine[T, K])
	// toggle folds the group titled title, or unfolds it, as the user did.
	toggle func(title string)
	// line returns the line of the row at position pos among those of the
	// groups gs, -1 when its group is folded.
	line func(gs ui.TableGroups, pos int) int
	// pos returns the position, among the rows of the view, of the row at
	// line of f.
	pos func(f *gridFrame[T, K], line int) int
	// unfolded returns the keys of ks, of rows shown, but those folded away.
	unfolded func(ks []K) []K
	// checkState is the header's check box, of the rows f shows.
	checkState func(f *gridFrame[T, K]) ui.CheckState
	// took runs as f has taken its lines, before the edit is looked at.
	took func(f *gridFrame[T, K])
}

// SetGroupsCollapsible lets the user fold the groups (SetGroupBy), or not: a
// click on a group's header folds its rows away, leaving the header, and
// another brings them back. Folding is a view, not a filter: the group's
// count and its totals, the columns' Summary and ShownCells still give every
// row, and Selected and Checked keep the rows chosen or checked before. Rows
// folded away are not copied, pasted in or filled (SelectCells), though Undo
// takes back what was written in them, and what the user chooses or checks next
// leaves them out.
func (t *DataGridViewWidget[T, K]) SetGroupsCollapsible(on bool) *DataGridViewWidget[T, K] {
	t.change(func() {
		if d := t.folding(); d.on != on {
			d.on = on
			d.gen++
			t.remade()
		}
	})
	return t
}

// CollapsedGroups returns the titles of the groups folded, sorted. A title
// stays folded while no row has it.
func (t *DataGridViewWidget[T, K]) CollapsedGroups() []string {
	mu.Lock()
	defer mu.Unlock()
	if t.fold == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(t.fold.closed))
}

// SetCollapsedGroups folds the groups titled names, of a grid whose groups
// fold (SetGroupsCollapsible), and unfolds the others.
func (t *DataGridViewWidget[T, K]) SetCollapsedGroups(names ...string) *DataGridViewWidget[T, K] {
	t.change(func() {
		d := t.folding()
		clear(d.closed)
		for _, n := range names {
			d.closed[n] = true
		}
		d.gen++
	})
	return t
}

// shut reports whether the group titled title is folded. Under mu.
func (d *gridFold[T, K]) shut(title string) bool {
	return d.on && *d.view == ViewDetails && d.closed[title]
}

// folding returns the grid's folding, made now if it has none. Under mu.
func (t *DataGridViewWidget[T, K]) folding() *gridFold[T, K] {
	if t.fold != nil {
		return t.fold
	}
	d := &gridFold[T, K]{view: &t.mode, closed: map[string]bool{}}
	d.head = t.foldHead
	d.toggle = t.toggleGroup
	d.line = func(gs ui.TableGroups, pos int) int {
		line := gs.PlaceOf(pos)
		if !d.on || len(d.closed) == 0 || len(gs) == 0 {
			return line
		}
		g := line - pos - 1 // the headers before the line, but its group's
		if d.shut(gs[g].Title) {
			return -1
		}
		for _, gr := range gs[:g] {
			if d.shut(gr.Title) {
				line -= gr.Len
			}
		}
		return line
	}
	d.pos = func(f *gridFrame[T, K], line int) int {
		for g, gr := range f.groups {
			n := gr.Len
			if f.shut[g] {
				n = 0
			}
			if line <= n {
				return gr.Start + line - 1
			}
			line -= n + 1
		}
		return -1
	}
	d.unfolded = func(ks []K) []K {
		gs := t.view.Groups()
		return slices.DeleteFunc(ks, func(k K) bool {
			pos := t.positionOf(k)
			return pos >= 0 && d.line(gs, pos) < 0
		})
	}
	d.checkState = func(f *gridFrame[T, K]) ui.CheckState {
		rows, on := 0, 0
		for _, i := range f.order {
			if i >= 0 {
				rows++
				if t.checked.value.Has(t.key(&f.rows[i])) {
					on++
				}
			}
		}
		switch on {
		case 0:
			return ui.CheckOff
		case rows:
			return ui.CheckOn
		}
		return ui.CheckMixed
	}
	d.took = func(f *gridFrame[T, K]) {
		// The editor of a row folded away is gone: what it held would be
		// written unseen, as that of a row a search hides.
		if ed := t.ed(); ed != nil && ed.edit != nil && t.lineOf(ed.edit.key) < 0 {
			t.closeEdit()
		}
	}
	t.fold = d
	return d
}

// toggleGroup folds the group titled title, or unfolds it, as the user did. A
// cell of the group that is edited is written first, and a refusal keeps the
// group open.
func (t *DataGridViewWidget[T, K]) toggleGroup(title string) {
	t.change(func() {
		d := t.fold
		if ed := t.ed(); ed != nil && ed.edit != nil && !d.closed[title] {
			if i, ok := t.src.index[ed.edit.key]; ok && t.groupBy != nil && t.groupBy(&t.src.rows[i]) == title {
				if old := ed.edit; t.commitEditLocked(nil) != nil {
					old.fresh = old.focused // it takes the focus back, if it had it
					return
				}
			}
		}
		if d.closed[title] {
			delete(d.closed, title)
		} else {
			d.closed[title] = true
		}
		d.gen++
	})
	t.flushEdit() // the end of the edit it wrote
}

// foldHead makes the header of a group that folds: an arrow before its text,
// pointing to where the rows are, down while they show.
func (t *DataGridViewWidget[T, K]) foldHead(f *gridFrame[T, K], ln *gridLine[T, K]) {
	title := func() string {
		for _, g := range f.groups {
			if f.titles[g.Title] == ln.key.head {
				return g.Title
			}
		}
		return ""
	}
	open := func() bool {
		ln.tick.Get()
		mu.Lock()
		defer mu.Unlock()
		return !t.fold.shut(title())
	}
	text := func() string { ln.tick.Get(); return f.headText(ln.key) }
	var head ui.Element
	head = groupHeader(text, func() {
		rtl := f.c.Direction() == ui.RightToLeft
		arrow := ui.Box().Style(style.Width(16), style.Height(16), style.NoShrink(true))
		down := false
		arrow.Draw(func(p *ui.Painter, r ui.Rect) {
			// A chevron, as ui.Tree's, pointing along the text while folded.
			cx, cy, d := r.X+r.W/2, r.Y+r.H/2, r.W/8
			var path ui.Path
			switch {
			case down:
				path.MoveTo(cx-2*d, cy-d).LineTo(cx, cy+d).LineTo(cx+2*d, cy-d)
			case rtl:
				path.MoveTo(cx+d, cy-2*d).LineTo(cx-d, cy).LineTo(cx+d, cy+2*d)
			default:
				path.MoveTo(cx-d, cy-2*d).LineTo(cx+d, cy).LineTo(cx-d, cy+2*d)
			}
			p.StrokePath(&path, 1.5, style.Palette.TextMuted)
		})
		ui.Effect(func() {
			down = open()
			arrow.Repaint()
		})
	})
	head.Role(ui.RoleDisclosure).Label(text).Expanded(open).OnClick(func() { t.toggleGroup(title()) })
}
