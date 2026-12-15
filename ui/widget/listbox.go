package widget

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// ListBoxWidget shows items in a scrolling list, as WinForms' ListBox, and
// with check boxes as its CheckedListBox. An item, of type T, is told apart
// by a key of type K, so that its choice and its check follow it as items
// are added, removed and replaced above it. The list builds only the rows in
// view, and a click costs what the rows shown cost, not the number of items.
//
// The functions the list calls back (key, text, SetImage's, and
// UpdateItem's) run under the package's lock: they call no widget method.
type ListBoxWidget[T any, K comparable] struct {
	common[ListBoxWidget[T, K]]
	key       func(*T) K
	text      func(*T) string
	image     func(*T) *ui.Bitmap
	imageSize float32 // the side the image is drawn at, 16 unless SetImageList

	// items are never moved or removed in place: a setter that does makes
	// a new slice, so that the items the window shows stay as ui lays them
	// out until it takes the new ones. moves counts the changes of which
	// items there are and where.
	items []T
	index map[K]int // an item's place in items
	moves uint64
	frame *listFrame[T, K] // what the window shows, nil before it does

	checks, multi bool
	// chosen and checked hold the keys chosen and checked: value is the
	// list's, and chosen.shown ui's copy in a list that chooses several, which
	// takeUser reads what the user changed from.
	chosen, checked keys[K]
	// anchor is the item the keys move from: the last one chosen.
	anchor    K
	hasAnchor bool
	// cursor is the key ui moves from, and in a list that chooses one the
	// choice: ui's, on the main thread.
	cursor *ui.Signal[lineKey[K]]

	// reveal is an item to scroll into view (EnsureVisible).
	reveal    K
	hasReveal bool
	// follows is FollowEnd, and toEnd a ScrollToEnd to make: the list is ui's,
	// on the main thread, so the setters keep them here.
	follows, toEnd bool

	onSelect   func([]K)
	onCheck    func(K, bool)
	onActivate func(K)

	// gens versions the items by key for RowVersion: an item added or
	// updated has a generation of its own. look versions how items look
	// (a new set of items), and has every row read its item again. made counts
	// the setters that change what the rows are made of. Under mu.
	gens rowGens[K]
	look uint64
	made int
	// images is the list SetImageList gave, whose generation is part of the
	// version of each row.
	images *ImageListWidget

	// overlay, set by SetEmptyState, makes the empty state over the list, and
	// overlays counts its changes. Under mu.
	overlay  func(f *listFrame[T, K])
	overlays int
}

// noLine is the key of no item: what cursor holds while there is none.
func noLine[K comparable]() lineKey[K] { return lineKey[K]{head: -1} }

// ListBox makes a list of items, of type T, that key tells apart by a key of
// type K, and text shows. key and text run under the package's lock.
func ListBox[T any, K comparable](key func(*T) K, text func(*T) string) *ListBoxWidget[T, K] {
	l := &ListBoxWidget[T, K]{key: key, text: text, index: map[K]int{}, cursor: ui.NewSignal(noLine[K]())}
	l.init(l)
	l.fills, l.names = true, true
	return l
}

// CheckedListBox makes a ListBox with a check box before each item.
func CheckedListBox[T any, K comparable](key func(*T) K, text func(*T) string) *ListBoxWidget[T, K] {
	return ListBox(key, text).CheckBoxes()
}

// CheckBoxes shows a check box before each item: a CheckedListBox is a
// ListBox that has it.
func (l *ListBoxWidget[T, K]) CheckBoxes() *ListBoxWidget[T, K] {
	l.change(func() { l.checks = true; l.made++ })
	return l
}

// Multi lets the user choose several items: a click chooses one, Cmd-click
// (Ctrl-click on Linux and Windows) adds an item or takes it out, and
// Shift-click chooses the items from the last one chosen. Without it one
// item is chosen, the one clicked last.
func (l *ListBoxWidget[T, K]) Multi() *ListBoxWidget[T, K] {
	l.change(func() { l.multi = true; l.made++ })
	return l
}

// SetImage shows an image before the text of each item, 16 DIPs square; nil,
// or a nil image, for none. fn runs under the package's lock.
func (l *ListBoxWidget[T, K]) SetImage(fn func(*T) *ui.Bitmap) *ListBoxWidget[T, K] {
	l.change(func() { l.image, l.imageSize, l.images = fn, 0, nil; l.made++ })
	return l
}

// SetImageList shows before the text of each item the image of the list under
// key(item), drawn at the list's Size, as WinForms' ImageList.ImageSize says; no
// image for a key the list lacks. key runs under the package's lock.
func (l *ListBoxWidget[T, K]) SetImageList(il *ImageListWidget, key func(*T) string) *ListBoxWidget[T, K] {
	l.change(func() { l.image, l.imageSize, l.images = ImagesBy(il, key), float32(il.Size()), il; l.made++ })
	return l
}

// dedupe returns a copy of items of which, for the same key, the last stays,
// where the first was, with each item's place. Under mu.
func (l *ListBoxWidget[T, K]) dedupe(items []T) ([]T, map[K]int) {
	out := make([]T, 0, len(items))
	index := make(map[K]int, len(items))
	for i := range items {
		k := l.key(&items[i])
		if j, ok := index[k]; ok {
			out[j] = items[i]
			continue
		}
		index[k] = len(out)
		out = append(out, items[i])
	}
	return out, index
}

// set makes items the items, a new slice, and drops the keys of those gone
// from the choice and the checks. Under mu.
func (l *ListBoxWidget[T, K]) set(items []T, index map[K]int) {
	l.items, l.index = items, index
	l.look++
	l.moves++
	l.chosen.keep(index)
	l.checked.keep(index)
	if _, ok := index[l.anchor]; !ok {
		l.hasAnchor = false
	}
}

// SetItems shows a copy of items instead of the items shown. Of items with
// the same key, the last stays, where the first was. An item whose key is
// among the new ones keeps its choice and its check; the others lose them,
// silently, so that a key added again starts clean.
func (l *ListBoxWidget[T, K]) SetItems(items []T) *ListBoxWidget[T, K] {
	l.change(func() { l.set(l.dedupe(items)) })
	return l
}

// FollowEnd, when on, starts the list at its end and keeps the end in view as
// items are added or grow while it shows it, as a log does: scrolling away from
// the end stops following it, and scrolling back to it follows again. It
// starts the list at its end only before its first frame; one already shown
// stays where it is, and ScrollToEnd takes it to the end.
func (l *ListBoxWidget[T, K]) FollowEnd(on bool) *ListBoxWidget[T, K] {
	l.change(func() { l.follows = on })
	return l
}

// ScrollToEnd scrolls the list to its last item, at the next frame, where
// FollowEnd follows it again.
func (l *ListBoxWidget[T, K]) ScrollToEnd() *ListBoxWidget[T, K] {
	l.change(func() { l.toEnd = true })
	return l
}

// AddItem shows item after the others, or instead of the item of its key.
func (l *ListBoxWidget[T, K]) AddItem(item T) *ListBoxWidget[T, K] { return l.AddItems([]T{item}) }

// AddItems shows items after the others, each instead of the item of its key
// if one shows, where it was.
func (l *ListBoxWidget[T, K]) AddItems(items []T) *ListBoxWidget[T, K] {
	l.change(func() {
		for i := range items {
			k := l.key(&items[i])
			l.gens.bump(k)
			if j, ok := l.index[k]; ok {
				l.items[j] = items[i]
				continue
			}
			l.index[k] = len(l.items)
			l.items = append(l.items, items[i])
			l.moves++
		}
	})
	return l
}

// UpdateItem runs fn on the item of key k, if one shows, to change it in
// place. fn runs under the package's lock: it changes the item but not its
// key, and calls no widget method.
func (l *ListBoxWidget[T, K]) UpdateItem(k K, fn func(*T)) *ListBoxWidget[T, K] {
	l.change(func() {
		if i, ok := l.index[k]; ok {
			fn(&l.items[i])
			l.gens.bump(k)
		}
	})
	return l
}

// RemoveItems removes the items of keys ks, with their choice and check and
// without an event. A key that is not an item is ignored.
func (l *ListBoxWidget[T, K]) RemoveItems(ks ...K) *ListBoxWidget[T, K] {
	l.change(func() {
		gone := make(map[K]struct{}, len(ks))
		for _, k := range ks {
			if _, ok := l.index[k]; ok {
				gone[k] = struct{}{}
			}
		}
		if len(gone) == 0 {
			return
		}
		out := make([]T, 0, len(l.items)-len(gone))
		index := make(map[K]int, len(l.items)-len(gone))
		for i := range l.items {
			k := l.key(&l.items[i])
			if _, ok := gone[k]; ok {
				continue
			}
			index[k] = len(out)
			out = append(out, l.items[i])
		}
		l.set(out, index)
	})
	return l
}

// Clear removes every item.
func (l *ListBoxWidget[T, K]) Clear() *ListBoxWidget[T, K] { return l.SetItems(nil) }

// Item returns the item of key k.
func (l *ListBoxWidget[T, K]) Item(k K) (T, bool) {
	mu.Lock()
	defer mu.Unlock()
	if i, ok := l.index[k]; ok {
		return l.items[i], true
	}
	var zero T
	return zero, false
}

// Len returns how many items the list has.
func (l *ListBoxWidget[T, K]) Len() int {
	mu.Lock()
	defer mu.Unlock()
	return len(l.items)
}

// inOrder returns the keys of in, in the order of the list. Under mu.
func (l *ListBoxWidget[T, K]) inOrder(in *keySet[K]) []K {
	n := in.Len()
	if n == 0 {
		return nil
	}
	ks := make([]K, 0, n)
	if n <= len(l.items)/8 {
		// Few keys: look each one's place up, instead of walking the list.
		for k := range in.All() {
			if _, ok := l.index[k]; ok {
				ks = append(ks, k)
			}
		}
		slices.SortFunc(ks, func(a, b K) int { return l.index[a] - l.index[b] })
		return ks
	}
	for i := range l.items {
		if k := l.key(&l.items[i]); in.Has(k) {
			if ks = append(ks, k); len(ks) == n {
				break
			}
		}
	}
	return ks
}

// Selected returns the keys of the items chosen, in the order of the list.
func (l *ListBoxWidget[T, K]) Selected() []K {
	mu.Lock()
	defer mu.Unlock()
	return l.inOrder(&l.chosen.value)
}

// CountSelected returns how many items are chosen.
func (l *ListBoxWidget[T, K]) CountSelected() int {
	mu.Lock()
	defer mu.Unlock()
	return l.chosen.value.Len()
}

// SetSelected chooses the items of keys ks, instead of those chosen, firing
// no event: the last, if the list is not Multi. A key that is not an item is
// ignored.
func (l *ListBoxWidget[T, K]) SetSelected(ks ...K) *ListBoxWidget[T, K] {
	l.change(func() {
		var known []K
		for _, k := range ks {
			if _, ok := l.index[k]; ok {
				known = append(known, k)
			}
		}
		if !l.multi && len(known) > 1 {
			known = known[len(known)-1:]
		}
		l.clearChosen()
		for _, k := range known {
			l.chosen.set(k, true)
		}
		if len(known) > 0 {
			l.anchor, l.hasAnchor = known[len(known)-1], true
		}
	})
	return l
}

// EnsureVisible scrolls the list as little as shows the item of key k whole,
// as WinForms' EnsureVisible does, at the next frame: not at all if it is in
// view. It chooses nothing. A key that is not an item is ignored.
func (l *ListBoxWidget[T, K]) EnsureVisible(k K) *ListBoxWidget[T, K] {
	l.change(func() { l.reveal, l.hasReveal = k, true })
	return l
}

// ClearSelection chooses no item, firing no event.
func (l *ListBoxWidget[T, K]) ClearSelection() *ListBoxWidget[T, K] {
	l.change(func() {
		l.clearChosen()
		l.hasAnchor = false
	})
	return l
}

// clearChosen takes every item out of the choice. Under mu.
func (l *ListBoxWidget[T, K]) clearChosen() {
	for _, k := range slices.Collect(l.chosen.value.All()) {
		l.chosen.set(k, false)
	}
}

// Checked returns the keys of the items checked (a CheckedListBox's
// CheckedItems), in the order of the list.
func (l *ListBoxWidget[T, K]) Checked() []K {
	mu.Lock()
	defer mu.Unlock()
	return l.inOrder(&l.checked.value)
}

// IsChecked reports whether the item of key k is checked.
func (l *ListBoxWidget[T, K]) IsChecked(k K) bool {
	mu.Lock()
	defer mu.Unlock()
	return l.checked.value.Has(k)
}

// SetChecked checks, or unchecks, the items of keys ks, firing no event. A
// key that is not an item is ignored.
func (l *ListBoxWidget[T, K]) SetChecked(ks []K, on bool) *ListBoxWidget[T, K] {
	l.change(func() {
		for _, k := range ks {
			if _, ok := l.index[k]; ok {
				l.checked.set(k, on)
			}
		}
	})
	return l
}

// OnSelect runs fn on the event goroutine with the keys of the items chosen,
// in the order of the list, when the user changes the choice (WinForms'
// SelectedIndexChanged). A setter does not run it.
func (l *ListBoxWidget[T, K]) OnSelect(fn func(selected []K)) *ListBoxWidget[T, K] {
	l.change(func() { l.onSelect = fn })
	return l
}

// OnCheck runs fn on the event goroutine with the key of an item the user
// checked or unchecked (WinForms' ItemCheck), and whether it is checked. A
// setter does not run it.
func (l *ListBoxWidget[T, K]) OnCheck(fn func(k K, on bool)) *ListBoxWidget[T, K] {
	l.change(func() { l.onCheck = fn })
	return l
}

// OnActivate runs fn on the event goroutine with the key of an item the user
// double-clicked, or chose with Enter.
func (l *ListBoxWidget[T, K]) OnActivate(fn func(k K)) *ListBoxWidget[T, K] {
	l.change(func() {
		if (fn == nil) != (l.onActivate == nil) {
			l.made++ // Enter is the form's in a list that does nothing with it
		}
		l.onActivate = fn
	})
	return l
}

// takeUser takes what the user chose in ui, which moved the cursor or changed
// its set of a list that chooses several, and posts the event. An item removed
// since is not chosen. Under mu, on the main thread.
func (l *ListBoxWidget[T, K]) takeUser() {
	at := l.cursor.Peek()
	_, known := l.index[at.k]
	known = known && at.head == 0
	if !l.multi {
		if !known || l.chosen.value.Has(at.k) {
			return
		}
		l.chosen.value.Clear()
		l.chosen.set(at.k, true)
		l.anchor, l.hasAnchor = at.k, true
		l.fireSelect()
		return
	}
	if known {
		l.anchor, l.hasAnchor = at.k, true
	}
	s := &l.chosen
	if reactive.SetRevision(s.shown.keys()) == s.shown.rev {
		return
	}
	// What setters changed and ui does not show yet stays as they made it.
	// shortcut: it walks the items chosen; take only what ui changed, as
	// DataGridView does, if a click among many thousands chosen is slow.
	pending := map[K]bool{}
	for _, k := range s.changed {
		pending[k] = true
	}
	var on, off []K
	for k := range s.shown.All() {
		if _, ok := l.index[k]; !ok {
			s.shown.keys().Delete(lineKey[K]{k: k})
		} else if !s.value.Has(k) && !pending[k] && !s.dirty {
			on = append(on, k)
		}
	}
	for k := range s.value.All() {
		if !s.shown.Has(k) && !pending[k] && !s.dirty {
			off = append(off, k)
		}
	}
	for _, k := range on {
		s.value.Add(k)
	}
	for _, k := range off {
		s.value.Remove(k)
	}
	s.shown.seen()
	if len(on)+len(off) > 0 {
		s.gen++
		l.fireSelect()
	}
}

// fireSelect posts OnSelect, and has the windows follow. Under mu.
func (l *ListBoxWidget[T, K]) fireSelect() {
	l.changed()
	if h := l.onSelect; h != nil {
		ks := l.inOrder(&l.chosen.value)
		Post(func() { h(ks) })
	}
}

// check checks the items of keys ks, or unchecks them, as the user did, and
// posts the events. Under mu.
func (l *ListBoxWidget[T, K]) check(ks []K, on bool) {
	for _, k := range ks {
		if _, ok := l.index[k]; !ok || l.checked.value.Has(k) == on {
			continue // gone since, or it is
		}
		l.checked.set(k, on)
		if h := l.onCheck; h != nil {
			Post(func() { h(k, on) })
		}
	}
	l.changed()
}

// toggleChecks checks the items chosen, or unchecks them when all are checked.
func (l *ListBoxWidget[T, K]) toggleChecks() {
	locked(func() {
		ks := slices.Collect(l.chosen.value.All())
		l.check(ks, slices.ContainsFunc(ks, func(k K) bool { return !l.checked.value.Has(k) }))
	})
}

// rowVersion is the version of what the row of the item of key k shows: the
// generation of the item, and how items look. Under mu.
func (l *ListBoxWidget[T, K]) rowVersion(k K) uint64 {
	return versionOf(l.gens.of(k), foldLook(l.look, l.images.generation()), 0)
}

// listFrame is the list as a window shows it, on the window's thread; what
// reads an item, which UpdateItem changes in place, is under mu.
type listFrame[T any, K comparable] struct {
	l    *ListBoxWidget[T, K]
	c    *ui.Context
	list *ui.ListElement[int, lineKey[K]]

	// rows are the items, and order their places, the items of ui's list;
	// moves are the list's moves they are of, and moved wakes ui.
	rows  []T
	order []int
	moves uint64
	moved *ui.Signal[int]

	lines   map[lineKey[K]]*gridLine[T, K] // the rows made
	press   func(bool)
	follows bool
}

// listShape is what the elements of a list are made for: a change of it makes
// them again, where any other change only moves what they follow.
type listShape struct {
	made, skin int
	scale      float32 // the OS's text scale, which sizes the rows and the images
	boxed      bool
}

func (l *ListBoxWidget[T, K]) remake(c *ui.Context, place func()) {
	shape := read(&l.core, func() listShape { return listShape{made: l.made, boxed: l.overlays > 0} })
	win := windowOf(c)
	ui.DynamicOn(func() listShape {
		s := shape()
		s.skin, s.scale = win.skin.Get(), c.Preferences().TextScale
		return s
	}, func(listShape) { place() })
}

func (l *ListBoxWidget[T, K]) build(c *ui.Context) ui.Element {
	mu.Lock()
	boxed := l.overlays > 0
	mu.Unlock()
	// It fills the room it is given, as DataGridView does, unless it has a
	// height of its own.
	fill := style.Grow(read(&l.core, func() float32 {
		if l.style.set&pHeight != 0 {
			return 0
		}
		return 1
	}))
	if !boxed {
		return l.show(c, fill).list.Element
	}
	// The list is in a box of its own from its first empty state on, with one
	// or not: a box that came and went would make the list anew.
	return ui.Column().Style(fill).Children(func() {
		f := l.show(c, style.Grow(1))
		l.takesFocus(f.list.Element)
		ui.DynamicOn(read(&l.core, func() int { return l.overlays }), func(int) {
			mu.Lock()
			over := l.overlay
			mu.Unlock()
			if over != nil {
				over(f)
			}
		})
	})
}

// show makes the list, which grows as grow says, and what goes with it.
func (l *ListBoxWidget[T, K]) show(c *ui.Context, grow style.Attr) *listFrame[T, K] {
	f := &listFrame[T, K]{l: l, c: c, moved: ui.NewSignal(0), lines: map[lineKey[K]]*gridLine[T, K]{}, press: pressed(c)}
	p := l.follow(c)
	mu.Lock()
	l.frame = f
	multi, checks, activate := l.multi, l.checks, l.onActivate != nil
	f.follows = l.follows
	mu.Unlock()
	f.update()

	e := ui.List(func() []int { f.moved.Get(); return f.order }, f.keyOf, f.row)
	f.list = e
	e.KeepRows().RowLabel(f.labelOf).Select(l.cursor)
	e.KeepScrollbars(true) // as the fork's lists: also with the pointer elsewhere
	if multi {
		e.SelectMany(l.chosen.shown.keys()).ExtendWithCmd()
	}
	if f.follows {
		e.FollowEnd()
	}
	if tk, _ := skinOf(c); tk != nil {
		// The skin's chosen row while the list has the focus, light or
		// dark as the theme turns; without the focus, ui's gray, as the
		// fork's.
		light, dark := skinhook.Get(false), skinhook.Get(true)
		if light == nil || dark == nil {
			light, dark = tk, tk
		}
		e.SelectionLook(style.Background(style.LightDark(light.RowSelected, dark.RowSelected)),
			style.TextColor(style.LightDark(skinhook.RowText(light), skinhook.RowText(dark))))
	}
	e.Style(grow)
	l.frameList(c, e.Element)
	// The name and the tooltip are the list's, not a box's around it.
	ui.Watch(read(&l.core, func() string { return l.accName }), func(name, was string) {
		if name != was {
			e.Label(name)
		}
	})
	e.Description(read(&l.core, l.tip))
	if checks {
		e.OnShortcut(0, ui.KeySpace, l.toggleChecks)
	}
	if !multi {
		// A single list's choice moves with Shift too, as WinForms'.
		e.OnShortcut(ui.Shift, ui.KeyDown, func() { f.step(1) })
		e.OnShortcut(ui.Shift, ui.KeyUp, func() { f.step(-1) })
	}
	if activate {
		e.OnActivate(func(item int) {
			k := f.keyOf(item).k
			mu.Lock()
			fn := l.onActivate
			mu.Unlock()
			if fn != nil {
				Post(func() { fn(k) })
			}
		})
	}
	type chosen struct {
		at  lineKey[K]
		rev uint64
	}
	take := func() { locked(l.takeUser) }
	e.OnChange(take) // also of what was chosen before a setter chose another, which the Watch below sees no change of
	ui.Watch(func() chosen {
		set := l.chosen.shown.keys()
		set.Len() // follows the whole set
		return chosen{l.cursor.Get(), reactive.SetRevision(set)}
	}, func(_, _ chosen) { take() })
	ui.Watch(followImages(c, p, func() bool { return l.images != nil }), func(_, _ [2]int) { f.update() })
	keep(l, "place", func() any { return e.Place() }, func(v any) { e.SetPlace(v.(ui.ListPlace)) })
	return f
}

// update takes the changes made to the list since it last ran: which items it
// has, what the rows made show of theirs, and what setters chose.
func (f *listFrame[T, K]) update() {
	l := f.l
	var (
		moved   bool
		changed []*gridLine[T, K]
		names   []string          // theirs
		checks  []*gridLine[T, K] // whose check is not what they show
		at      = noLine[K]()
		end     bool
		reveal  = -1
	)
	func() {
		mu.Lock()
		defer mu.Unlock() // the program's functions may panic
		f.rows = l.items
		if moved = f.order == nil || f.moves != l.moves; moved {
			f.moves = l.moves
			// ui reads the places as it did: those it holds never change.
			f.order = f.order[:min(len(f.order), len(f.rows))]
			for len(f.order) < len(f.rows) {
				f.order = append(f.order, len(f.order))
			}
		}
		for k, ln := range f.lines {
			i, ok := l.index[k.k]
			if !ok {
				continue // ui drops it as it places the rows
			}
			ln.r = &f.rows[i]
			if v := l.rowVersion(k.k); v != ln.ver {
				ln.ver, changed, names = v, append(changed, ln), append(names, l.text(ln.r))
			}
			if ln.checked != nil && ln.checked.Peek() != l.checked.value.Has(k.k) {
				checks = append(checks, ln)
			}
		}
		if l.multi {
			if l.hasAnchor {
				at = lineKey[K]{k: l.anchor}
			}
		} else {
			for k := range l.chosen.value.All() {
				at = lineKey[K]{k: k}
			}
			l.chosen.changed, l.chosen.dirty = nil, false // ui holds cursor alone
		}
		l.checked.changed, l.checked.dirty = nil, false // the rows read value
		if f.list != nil && !windows[f.c].measuring {   // the requests are for the real window
			end, l.toEnd = l.toEnd, false
			if l.hasReveal {
				l.hasReveal = false
				if i, ok := l.index[l.reveal]; ok {
					reveal = i
				}
			}
		}
		if f.list != nil && f.follows != l.follows {
			f.follows = l.follows
			defer f.list.FollowsEnd(f.follows)
		}
	}()
	if l.cursor.Set(at); l.multi {
		l.chosen.bind()
	}
	if moved {
		bump(f.moved)
	}
	for i, ln := range changed {
		bump(ln.tick)
		f.list.SetRowName(ln.key, names[i])
	}
	for _, ln := range checks {
		ln.checked.Set(!ln.checked.Peek())
	}
	if end {
		f.list.ScrollToEnd()
	}
	if reveal >= 0 {
		// Made once: ui keeps the request until the row is measured and shows,
		// however far it is, and a row in view moves nothing.
		f.list.ScrollTo(reveal, 0)
	}
}

// keyOf is ui's key of an item.
func (f *listFrame[T, K]) keyOf(item int) lineKey[K] {
	mu.Lock()
	defer mu.Unlock()
	return lineKey[K]{k: f.l.key(&f.rows[item])}
}

// labelOf is ui's RowLabel: typing the first letters of an item's text chooses
// it.
func (f *listFrame[T, K]) labelOf(item int) string {
	mu.Lock()
	defer mu.Unlock()
	return f.l.text(&f.rows[item])
}

// step moves a single list's choice d rows, to the first or the last row when
// there is none, and stays at the ends.
func (f *listFrame[T, K]) step(d int) {
	n := len(f.order)
	if n == 0 {
		return
	}
	to := 0
	if at := f.l.cursor.Peek(); at.head == 0 {
		mu.Lock()
		to = f.l.index[at.k] + d
		mu.Unlock()
	} else if d < 0 {
		to = n - 1
	}
	to = min(max(to, 0), n-1)
	f.l.cursor.Set(f.keyOf(to))
	f.list.ScrollTo(to, 0)
}

// row makes the row of item, which goes on showing it as it changes.
func (f *listFrame[T, K]) row(item int, r ui.ListRow) {
	r.Element().OnPress(f.press) // a click on what the window shows chosen is no change to ui
	l, c, k := f.l, f.c, f.keyOf(item)
	ln := &gridLine[T, K]{key: k, tick: ui.NewSignal(0)}
	mu.Lock()
	ln.r, ln.ver = &f.rows[item], l.rowVersion(k.k)
	if l.checks {
		ln.checked = ui.NewSignal(l.checked.value.Has(k.k))
	}
	image, side := l.image, l.imageSize
	mu.Unlock()
	side = cmp.Or(side, iconSide(c))
	f.lines[k] = ln
	ui.OnCleanup(func() {
		if f.lines[k] == ln {
			delete(f.lines, k)
		}
	})
	text := follow(ln, l.text)
	ui.Row().Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		out := []style.Attr{style.Align(style.Center), style.Gap(t.Space(1)), style.Padding(t.Space(1), t.Space(2))}
		if tk, scale := skinOf(c); tk != nil && tk.RowHeight > 0 {
			out = append(out, style.MinHeight(tk.RowHeight*scale), style.PaddingY(0)) // exactly that while its content fits, on every platform
		}
		return style.Of(out...)
	})).Children(func() {
		if ln.checked != nil {
			// It takes no focus: Space checks the items chosen.
			checkSized(c, ui.Checkbox(ln.checked, ""), ln.checked.Get).Label(text).TabStop(false).KeepFocus().OnChange(func() {
				locked(func() { l.check([]K{k.k}, !l.checked.value.Has(k.k)) })
			})
		}
		if image != nil {
			ui.Dynamic(func() {
				if b := follow(ln, image)(); b != nil {
					ui.Image(b).Style(style.Size(side))
				}
			})
		}
		e := ui.Text(text).Style(style.SingleLine(true))
		if ln.checked != nil {
			e.AccessHidden(true) // the item, not its text, is the node
		}
	})
}

func (l *ListBoxWidget[T, K]) fillsAcross() bool { return true }
