package widget

import (
	"cmp"
	"fmt"
	"hash/maphash"
	"slices"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"

	"github.com/egoist/mygo/ui"
)

// treeItem is what ui's tree holds for a node: its key, or, with head
// waitRow, the Loading row below the node of that key.
type treeItem[K comparable] = lineKey[K]

// waitRow is the head of the Loading row of a node whose children load.
const waitRow = 1

// treeNode is a node of a TreeView: its data, where it hangs, and what is
// known of its children.
type treeNode[T any, K comparable] struct {
	data   T
	parent K
	child  bool // not a root: parent is its parent's key
	kids   []treeItem[K]
	// loaded is set by SetChildren; has by SetHasChildren, for a node whose
	// children are not loaded yet; pending once OnExpand asked for them.
	loaded, has, pending bool
	// wait is the one row below the node while its children load.
	wait []treeItem[K]
}

// TreeViewWidget shows nodes in a tree, as WinForms' TreeView: roots, and
// below each node open its children, indented, with an arrow that opens
// and closes it; optionally a check box before each node. A node is told
// apart by a key of type K, so that its place, its choice, its checks and
// whether it is open follow it as nodes open and close above it. The
// children of a node can be set when the user opens it (OnExpand,
// SetChildren), and a tree of a million nodes costs no more to click than
// the rows it shows.
//
// The functions the tree calls back (key, text, SetImage's, and UpdateNode's)
// run under the package's lock: they call no widget method.
type TreeViewWidget[T any, K comparable] struct {
	common[TreeViewWidget[T, K]]
	key       func(*T) K
	text      func(*T) string
	image     func(*T) *ui.Bitmap
	imageSize float32          // the side the image is drawn at, 16 unless SetImageList
	images    *ImageListWidget // the list SetImageList gave, whose generation versions the rows

	nodes   map[K]*treeNode[T, K]
	roots   []treeItem[K]
	loading string
	checks  bool

	// open, chosen and checked hold the items open, chosen (at most one)
	// and checked: value is the tree's, and ui's copy of each is committed
	// from at the start of the next build, which reports what the user
	// changed.
	open, chosen, checked keys[K]

	onExpand, onCollapse func(K)
	onSelect             func(K, bool)
	onCheck              func(K, bool)
	onActivate           func(K)

	// gens versions the nodes by key for RowVersion: a node put or updated
	// has a generation of its own. look versions how nodes look (images,
	// check boxes, the Loading row's text), and builds every row again.
	// Under mu.
	gens rowGens[K]
	look uint64

	// inColumns, set by SetColumns, builds the tree in columns (tree_columns.go);
	// nil without columns, so that a tree never given any links none of it.
	inColumns func(f *treeFrame[T, K]) ui.Element

	// Set by SetSort, SetFilter and SetLabelEdit (tree_ops.go), nil until one
	// is called, so that a tree never given any links none of it: shown gives
	// the children shown of a node (the roots when root), sorted and filtered;
	// reshape says the nodes changed; prepare runs at the start of a build,
	// after the user's changes are taken; labelRow builds the text of a row,
	// reporting false to leave it to row. opsAny holds their state. Under mu.
	shown    func(parent K, root bool, kids []treeItem[K]) []treeItem[K]
	reshape  func()
	prepare  func()
	labelRow func(f *treeFrame[T, K], ln *gridLine[T, K], text func() string) bool
	opsAny   any

	// made counts the setters that change what the rows are made of, and
	// shapes those that change which nodes show where: ui walks the nodes
	// shown again only for the latter. Under mu.
	made   int
	shapes uint64

	// cursor is the node ui shows chosen, noLine for none: ui's, on the main
	// thread. frame is what the window built last shows.
	cursor *ui.Signal[lineKey[K]]
	frame  *treeFrame[T, K]
}

// TreeView makes a tree whose nodes, of type T, key tells apart by a key of
// type K, and text shows. key and text run under the package's lock.
func TreeView[T any, K comparable](key func(*T) K, text func(*T) string) *TreeViewWidget[T, K] {
	t := &TreeViewWidget[T, K]{key: key, text: text, nodes: map[K]*treeNode[T, K]{}, cursor: ui.NewSignal(noLine[K]())}
	t.init(t)
	t.fills, t.names = true, true // it stretches across, and names its own element
	return t
}

// SetImage shows an image before the text of each node, 16 DIPs square;
// nil, or a nil image, for none. fn runs under the package's lock.
func (t *TreeViewWidget[T, K]) SetImage(fn func(*T) *ui.Bitmap) *TreeViewWidget[T, K] {
	t.change(func() { t.image, t.imageSize, t.images = fn, 0, nil; t.look++; t.made++ })
	return t
}

// SetImageList shows before the text of each node the image of the list under
// key(node), drawn at the list's Size; no image for a key the list lacks. key
// runs under the package's lock.
func (t *TreeViewWidget[T, K]) SetImageList(il *ImageListWidget, key func(*T) string) *TreeViewWidget[T, K] {
	t.change(func() { t.image, t.imageSize, t.images = ImagesBy(il, key), float32(il.Size()), il; t.look++; t.made++ })
	return t
}

// SetLoadingText sets the text of the row that shows below a node the user
// opened while its children load, "Loading…" in the app's language by default. That row can be
// neither chosen nor checked.
func (t *TreeViewWidget[T, K]) SetLoadingText(s string) *TreeViewWidget[T, K] {
	t.change(func() { t.loading = s; t.look++ })
	return t
}

// CheckBoxes shows a check box before each node. Checks are the node's own:
// checking a node checks no other (an app that wants that does it in OnCheck
// with SetChecked).
func (t *TreeViewWidget[T, K]) CheckBoxes() *TreeViewWidget[T, K] {
	t.change(func() { t.checks = true; t.look++; t.made++ })
	return t
}

// panics names a key a tree was given twice.
func dupKey[K comparable](k K) string {
	return fmt.Sprintf("widget: TreeView: duplicate key %v: a key stands for one node, in one place", k)
}

// claim panics unless keys can be the children of parent, or the roots:
// none repeats, and none is the key of a node elsewhere. Under mu, before
// anything changes.
func (t *TreeViewWidget[T, K]) claim(keys []K, parent K, root bool) {
	seen := make(map[K]struct{}, len(keys))
	for _, k := range keys {
		if _, ok := seen[k]; ok {
			panic(dupKey(k))
		}
		seen[k] = struct{}{}
		if n := t.nodes[k]; n != nil && (n.child == root || !root && n.parent != parent) {
			panic(dupKey(k))
		}
	}
}

// put makes the node of key k hold data, keeping what it has if it is
// there. Under mu.
func (t *TreeViewWidget[T, K]) put(k K, data T, parent K, child bool) {
	t.gens.bump(k)
	if n := t.nodes[k]; n != nil {
		n.data = data
		return
	}
	t.nodes[k] = &treeNode[T, K]{data: data, parent: parent, child: child}
}

// items returns the items of keys, and drops those of old that are not
// among them. Under mu.
func (t *TreeViewWidget[T, K]) replace(old []treeItem[K], keys []K) []treeItem[K] {
	keep := make(map[K]struct{}, len(keys))
	items := make([]treeItem[K], len(keys))
	for i, k := range keys {
		keep[k] = struct{}{}
		items[i] = treeItem[K]{k: k}
	}
	for _, it := range old {
		if _, ok := keep[it.k]; !ok {
			t.drop(it)
		}
	}
	return items
}

// SetRoots shows roots at the top of the tree, instead of those shown: a
// root of a key shown stays, with what it holds (its children, whether it is
// open, checked or chosen), and its data replaced; one that goes takes its
// subtree with it. It panics, naming the key, if a key repeats or is that of
// a node below another, and changes nothing then.
func (t *TreeViewWidget[T, K]) SetRoots(roots []T) *TreeViewWidget[T, K] {
	t.change(func() {
		keys := make([]K, len(roots))
		for i := range roots {
			keys[i] = t.key(&roots[i])
		}
		var zero K
		t.claim(keys, zero, true)
		for i := range roots {
			t.put(keys[i], roots[i], zero, false)
		}
		t.roots = t.replace(t.roots, keys)
		t.reshaped()
	})
	return t
}

// reshaped tells the sort and the filter that the nodes changed. Under mu.
func (t *TreeViewWidget[T, K]) reshaped() {
	t.shapes++
	if h := t.reshape; h != nil {
		h()
	}
}

// shownRoots returns the roots as they show, sorted and filtered. Under mu.
func (t *TreeViewWidget[T, K]) shownRoots() []treeItem[K] {
	if h := t.shown; h != nil {
		var zero K
		return h(zero, true, t.roots)
	}
	return t.roots
}

// SetChildren sets the children of the node of key parent, and marks them
// loaded: the Loading row goes, and a node left without children is a
// leaf. A child of a key that is among the children stays, with what it
// holds, and its data replaced; one that goes takes its subtree with it, and
// its place in the open, checked and chosen nodes. It does nothing for a key
// that is not a node. It panics, naming the key, if a key repeats or is
// that of a node elsewhere, and changes nothing then.
func (t *TreeViewWidget[T, K]) SetChildren(parent K, kids []T) *TreeViewWidget[T, K] {
	t.change(func() {
		p := t.nodes[parent]
		if p == nil {
			return
		}
		keys := make([]K, len(kids))
		for i := range kids {
			keys[i] = t.key(&kids[i])
		}
		t.claim(keys, parent, false)
		for i := range kids {
			t.put(keys[i], kids[i], parent, true)
		}
		p.kids = t.replace(p.kids, keys)
		p.loaded = true
		t.reshaped()
	})
	return t
}

// SetHasChildren says whether the node of key k has children that are not
// loaded, so that its arrow shows: opening it by the user calls OnExpand, and
// the Loading row shows until SetChildren. It does nothing for a key that is
// not a node.
//
// Called with true on a node that is open, whose children are not loaded and
// whose load is not pending, it is a request to load, and the one setter that
// fires an event: OnExpand runs once with the key, and the load is pending
// until SetChildren or LoadFailed. While it is pending, more calls ask nothing,
// so refreshing the parent and saying the node has children again cannot start
// a second load. Called with false on a node whose children are not loaded, it
// makes the node a leaf and closes it if it was open, firing nothing.
func (t *TreeViewWidget[T, K]) SetHasChildren(k K, has bool) *TreeViewWidget[T, K] {
	t.change(func() {
		n := t.nodes[k]
		if n == nil {
			return
		}
		n.has = has
		if n.loaded {
			return
		}
		t.shapes++ // its arrow, and its Loading row
		switch {
		case !has:
			n.pending = false
			if t.open.value.Has(k) {
				t.open.set(k, false)
			}
		case t.open.value.Has(k) && !n.pending:
			n.pending = true
			if h := t.onExpand; h != nil {
				Post(func() { h(k) })
			}
		}
	})
	return t
}

// LoadFailed says the load of the children of the node of key k, asked for by
// OnExpand, failed: the load is no longer pending. The node stays as it is, open
// on its Loading row if it was open, and nothing fires. The app can ask again
// with SetHasChildren(k, true), or the user by closing and opening the node,
// which asks again now that nothing is pending. It does nothing for a key that
// is not a node, and for a node whose children are loaded.
func (t *TreeViewWidget[T, K]) LoadFailed(k K) *TreeViewWidget[T, K] {
	t.change(func() {
		if n := t.nodes[k]; n != nil && !n.loaded {
			n.pending = false
		}
	})
	return t
}

// UpdateNode runs fn on the node of key k, if there is one, to change its
// data in place. fn runs under the package's lock: it changes the data but
// not the key, and calls no widget method.
func (t *TreeViewWidget[T, K]) UpdateNode(k K, fn func(*T)) *TreeViewWidget[T, K] {
	t.change(func() {
		if n := t.nodes[k]; n != nil {
			fn(&n.data)
			t.gens.bump(k)
			if t.reshape != nil { // a sort or a filter may place it elsewhere
				t.reshaped()
			}
		}
	})
	return t
}

// RemoveNodes removes the nodes of keys ks, each with its subtree. The
// subtree leaves the open, checked and chosen nodes too, and no event fires,
// so that a key added again starts clean. A key that is not a node is
// ignored.
func (t *TreeViewWidget[T, K]) RemoveNodes(ks ...K) *TreeViewWidget[T, K] {
	t.change(func() {
		for _, k := range ks {
			n := t.nodes[k]
			if n == nil {
				continue
			}
			gone := func(it treeItem[K]) bool { return it.k == k }
			if n.child {
				p := t.nodes[n.parent]
				p.kids = slices.DeleteFunc(slices.Clone(p.kids), gone) // never in place: ui may be reading them
			} else {
				t.roots = slices.DeleteFunc(slices.Clone(t.roots), gone)
			}
			t.drop(treeItem[K]{k: k})
		}
		t.reshaped()
	})
	return t
}

// drop removes the node of it and its subtree, and forgets them in the
// sets. Under mu.
func (t *TreeViewWidget[T, K]) drop(it treeItem[K]) {
	n := t.nodes[it.k]
	if n == nil {
		return
	}
	for _, kid := range n.kids {
		t.drop(kid)
	}
	delete(t.nodes, it.k)
	t.gens.drop(it.k)
	for _, s := range []*keys[K]{&t.open, &t.chosen, &t.checked} {
		if s.value.Has(it.k) {
			s.set(it.k, false)
		}
	}
}

// Node returns the data of the node of key k.
func (t *TreeViewWidget[T, K]) Node(k K) (T, bool) {
	mu.Lock()
	defer mu.Unlock()
	if n := t.nodes[k]; n != nil {
		return n.data, true
	}
	var zero T
	return zero, false
}

// Parent returns the key of the parent of the node of key k; false for a
// root, and for a key that is not a node.
func (t *TreeViewWidget[T, K]) Parent(k K) (K, bool) {
	mu.Lock()
	defer mu.Unlock()
	if n := t.nodes[k]; n != nil && n.child {
		return n.parent, true
	}
	var zero K
	return zero, false
}

// Children returns the keys of the children of the node of key k, in order:
// none for a leaf, for a node whose children are not loaded, and for a key
// that is not a node.
func (t *TreeViewWidget[T, K]) Children(k K) []K {
	mu.Lock()
	defer mu.Unlock()
	n := t.nodes[k]
	if n == nil {
		return nil
	}
	ks := make([]K, len(n.kids))
	for i, kid := range n.kids {
		ks[i] = kid.k
	}
	return ks
}

// IsLoaded reports whether the children of the node of key k were set with
// SetChildren.
func (t *TreeViewWidget[T, K]) IsLoaded(k K) bool {
	mu.Lock()
	defer mu.Unlock()
	n := t.nodes[k]
	return n != nil && n.loaded
}

// branch reports whether a node has an arrow. Under mu.
func (n *treeNode[T, K]) branch() bool { return len(n.kids) > 0 || !n.loaded && n.has }

// Expand opens the nodes of keys ks that have children. It fires neither
// OnExpand nor OnCollapse: an app opening a node whose children are not
// loaded loads them itself. A key that is not a node is ignored.
func (t *TreeViewWidget[T, K]) Expand(ks ...K) *TreeViewWidget[T, K] {
	t.change(func() {
		for _, k := range ks {
			if n := t.nodes[k]; n != nil && n.branch() {
				t.open.set(k, true)
			}
		}
	})
	return t
}

// Collapse closes the nodes of keys ks, firing no event. A key that is not
// a node is ignored.
func (t *TreeViewWidget[T, K]) Collapse(ks ...K) *TreeViewWidget[T, K] {
	t.change(func() {
		for _, k := range ks {
			if t.nodes[k] != nil && t.open.value.Has(k) {
				t.open.set(k, false)
			}
		}
	})
	return t
}

// ExpandAll opens every node that has children, firing no event.
func (t *TreeViewWidget[T, K]) ExpandAll() *TreeViewWidget[T, K] {
	t.change(func() {
		for k, n := range t.nodes {
			if n.branch() {
				t.open.set(k, true)
			}
		}
	})
	return t
}

// CollapseAll closes every node, firing no event.
func (t *TreeViewWidget[T, K]) CollapseAll() *TreeViewWidget[T, K] {
	t.change(func() {
		for _, k := range slices.Collect(t.open.value.All()) {
			t.open.set(k, false)
		}
	})
	return t
}

// IsExpanded reports whether the node of key k is open.
func (t *TreeViewWidget[T, K]) IsExpanded(k K) bool {
	mu.Lock()
	defer mu.Unlock()
	return t.open.value.Has(k)
}

// Expanded returns the keys of the nodes open, in the order of the tree.
func (t *TreeViewWidget[T, K]) Expanded() []K {
	mu.Lock()
	defer mu.Unlock()
	return t.inOrder(&t.open.value)
}

// inOrder returns the keys of the nodes of in, depth first. Under mu.
func (t *TreeViewWidget[T, K]) inOrder(in *keySet[K]) []K {
	if in.Len() == 0 {
		return nil
	}
	var ks []K
	var walk func(items []treeItem[K])
	walk = func(items []treeItem[K]) {
		for _, it := range items {
			if in.Has(it.k) {
				ks = append(ks, it.k)
			}
			if n := t.nodes[it.k]; n != nil {
				walk(n.kids)
			}
		}
	}
	walk(t.roots)
	return ks
}

// Selected returns the key of the node chosen.
func (t *TreeViewWidget[T, K]) Selected() (K, bool) {
	mu.Lock()
	defer mu.Unlock()
	return t.selection()
}

// selection returns the key of the node chosen. Under mu.
func (t *TreeViewWidget[T, K]) selection() (K, bool) {
	for k := range t.chosen.value.All() {
		return k, true
	}
	var zero K
	return zero, false
}

// SetSelected chooses the node of key k, and opens its ancestors so that it
// shows, firing no event. A key that is not a node is ignored.
func (t *TreeViewWidget[T, K]) SetSelected(k K) *TreeViewWidget[T, K] {
	t.change(func() {
		n := t.nodes[k]
		if n == nil {
			return
		}
		for p := n; p.child; p = t.nodes[p.parent] {
			t.open.set(p.parent, true)
		}
		t.clearChosen()
		t.chosen.set(k, true)
	})
	return t
}

// ClearSelection chooses no node, firing no event.
func (t *TreeViewWidget[T, K]) ClearSelection() *TreeViewWidget[T, K] {
	t.change(t.clearChosen)
	return t
}

// clearChosen takes every node out of the choice. Under mu.
func (t *TreeViewWidget[T, K]) clearChosen() {
	for _, k := range slices.Collect(t.chosen.value.All()) {
		t.chosen.set(k, false)
	}
}

// Checked returns the keys of the nodes checked, in the order of the tree.
func (t *TreeViewWidget[T, K]) Checked() []K {
	mu.Lock()
	defer mu.Unlock()
	return t.inOrder(&t.checked.value)
}

// IsChecked reports whether the node of key k is checked.
func (t *TreeViewWidget[T, K]) IsChecked(k K) bool {
	mu.Lock()
	defer mu.Unlock()
	return t.checked.value.Has(k)
}

// SetChecked checks, or unchecks, the nodes of keys ks, firing no event. A
// key that is not a node is ignored.
func (t *TreeViewWidget[T, K]) SetChecked(ks []K, on bool) *TreeViewWidget[T, K] {
	t.change(func() {
		for _, k := range ks {
			if t.nodes[k] != nil {
				t.checked.set(k, on)
			}
		}
	})
	return t
}

// OnExpand runs fn on the event goroutine with the key of a node the user
// opened (with the arrow, the keys or assistive technology). For a node whose
// children are not loaded (SetHasChildren), it is the call to load them,
// off the event goroutine if that takes time, then SetChildren: it fires
// once until then, however often the user closes and opens the node. A
// program's Expand fires nothing.
func (t *TreeViewWidget[T, K]) OnExpand(fn func(k K)) *TreeViewWidget[T, K] {
	t.change(func() { t.onExpand = fn })
	return t
}

// OnCollapse runs fn on the event goroutine with the key of a node the user
// closed.
func (t *TreeViewWidget[T, K]) OnCollapse(fn func(k K)) *TreeViewWidget[T, K] {
	t.change(func() { t.onCollapse = fn })
	return t
}

// OnSelect runs fn on the event goroutine when the user changes the node
// chosen: its key and true, or false when no node is chosen.
func (t *TreeViewWidget[T, K]) OnSelect(fn func(k K, ok bool)) *TreeViewWidget[T, K] {
	t.change(func() { t.onSelect = fn })
	return t
}

// OnCheck runs fn on the event goroutine with the key of a node the user
// checked or unchecked, and whether it is checked.
func (t *TreeViewWidget[T, K]) OnCheck(fn func(k K, on bool)) *TreeViewWidget[T, K] {
	t.change(func() { t.onCheck = fn })
	return t
}

// OnActivate runs fn on the event goroutine with the key of a node the user
// double-clicked, or chose with Enter.
func (t *TreeViewWidget[T, K]) OnActivate(fn func(k K)) *TreeViewWidget[T, K] {
	t.change(func() {
		if (fn == nil) != (t.onActivate == nil) {
			t.made++ // Enter is the form's in a tree that does nothing with it
		}
		t.onActivate = fn
	})
	return t
}

// takeUser takes what the user changed in ui, which expanded or collapsed
// nodes, or moved the choice, and posts the events. What setters changed and
// ui does not show yet stays as they made it. Under mu, on the main thread.
func (t *TreeViewWidget[T, K]) takeUser() {
	on, off := t.foldOpen()
	for _, k := range on {
		n := t.nodes[k]
		fire := n.loaded || !n.pending
		if !n.loaded && n.has {
			n.pending = true
		}
		if h := t.onExpand; h != nil && fire {
			Post(func() { h(k) })
		}
	}
	if h := t.onCollapse; h != nil {
		for _, k := range off {
			Post(func() { h(k) })
		}
	}
	at := t.cursor.Peek()
	if at == noLine[K]() && t.chosen.value.Len() > 0 && len(t.chosen.changed) == 0 && !t.chosen.dirty {
		// The user chose none (a Cmd-click on the node chosen), not a setter
		// the window has yet to show.
		t.clearChosen()
		t.chosen.changed, t.chosen.dirty = nil, false // ui holds cursor alone
		t.changed()
		if h := t.onSelect; h != nil {
			var zero K
			Post(func() { h(zero, false) })
		}
		return
	}
	if n := t.nodes[at.k]; n == nil || at.head != 0 || t.chosen.value.Has(at.k) {
		return
	}
	t.chosen.value.Clear()
	t.chosen.set(at.k, true)
	t.chosen.changed, t.chosen.dirty = nil, false // ui holds cursor alone
	t.changed()
	if h := t.onSelect; h != nil {
		k := at.k
		Post(func() { h(k, true) })
	}
}

// foldOpen brings the nodes open up to date with ui's set, which the user
// changed, and returns those the user opened and closed. A key that is no
// node with children is taken back out of ui's set. Under mu.
func (t *TreeViewWidget[T, K]) foldOpen() (on, off []K) {
	s := &t.open
	if reactive.SetRevision(s.shown.keys()) == s.shown.rev {
		return nil, nil
	}
	pending := map[K]bool{}
	for _, k := range s.changed {
		pending[k] = true
	}
	var bad []K
	for k := range s.shown.All() {
		if n := t.nodes[k]; n == nil || !n.branch() {
			bad = append(bad, k)
		} else if !s.value.Has(k) && !pending[k] && !s.dirty {
			on = append(on, k)
		}
	}
	for k := range s.value.All() {
		if !s.shown.Has(k) && !pending[k] && !s.dirty {
			off = append(off, k)
		}
	}
	for _, k := range bad {
		s.shown.keys().Delete(lineKey[K]{k: k})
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
		t.changed()
	}
	return on, off
}

// check checks the node of key k, or unchecks it, as the user did, and posts
// the event. Under mu.
func (t *TreeViewWidget[T, K]) check(k K, on bool) {
	if t.nodes[k] == nil || t.checked.value.Has(k) == on {
		return // gone since, or it is
	}
	t.checked.set(k, on)
	if h := t.onCheck; h != nil {
		Post(func() { h(k, on) })
	}
	t.changed()
}

// toggleCheck is Space: it checks the node chosen, or unchecks it.
func (t *TreeViewWidget[T, K]) toggleCheck() {
	locked(func() {
		if k, ok := t.selection(); ok {
			t.check(k, !t.checked.value.Has(k))
		}
	})
}

// kidsOf is ui's children: nil for a leaf, the children of a node that has
// them, and for a node whose children are not loaded the one Loading row.
// Under mu. The slices it returns are never changed in place.
func (t *TreeViewWidget[T, K]) kidsOf(it treeItem[K]) []treeItem[K] {
	n := t.nodes[it.k]
	switch {
	case it.head != 0 || n == nil:
		return nil
	case n.loaded:
		kids := n.kids
		if h := t.shown; h != nil {
			kids = h(it.k, false, kids)
		}
		if len(kids) == 0 {
			return nil
		}
		return kids
	case n.has:
		if n.wait == nil {
			n.wait = []treeItem[K]{{k: it.k, head: waitRow}}
		}
		return n.wait
	}
	return nil
}

// labelOf is the label of an item: typing finds it, except the Loading row,
// which cannot be chosen, and assistive technology reads it as the row's name.
func (t *TreeViewWidget[T, K]) labelOf(it treeItem[K]) string {
	mu.Lock()
	defer mu.Unlock()
	if it.head == waitRow {
		return t.loadingText()
	}
	if n := t.nodes[it.k]; n != nil {
		return t.text(&n.data)
	}
	return ""
}

// localeSeed seeds the hash of the app's language in the version of the wait row.
var localeSeed = maphash.MakeSeed()

// itemVersion is the version of what the row of it shows: the generation of
// its node, and how nodes look. Under mu.
func (t *TreeViewWidget[T, K]) itemVersion(it treeItem[K]) uint64 {
	if it.head == waitRow {
		// The row says Loading in the app's language.
		return versionOf(1<<62, t.look, 0) ^ maphash.String(localeSeed, i18n.Locale())
	}
	return versionOf(t.gens.of(it.k), foldLook(t.look, t.images.generation()), 0)
}

// treeFrame is the tree as a window shows it, on the window's thread; what
// reads a node, which UpdateNode changes in place, is under mu.
type treeFrame[T any, K comparable] struct {
	t         *TreeViewWidget[T, K]
	c         *ui.Context
	el        ui.Element
	measuring bool // made for a measure: a fitted window counts a few rows
	// name, place and setPlace are those of ui's list of the rows, whose
	// items are ui's own, Tree's or OutlineTable's.
	name     func(it treeItem[K], name string)
	place    func() any
	setPlace func(any)
	// draft and resume are ui's ChosenDraft and EditChosenFrom: an edit of a
	// label open as the tree moves opens again where it goes.
	draft  func() (string, bool)
	resume func(string) bool

	// shapes is the tree's that the window walked the nodes for, and shape
	// wakes ui's walk.
	shapes uint64
	shape  *ui.Signal[int]

	lines map[treeItem[K]]*gridLine[T, K] // the rows made
	press func(bool)
}

// treeShape is what the elements of a tree are made for: a change of it makes
// them again, where any other change only moves what they follow.
type treeShape struct {
	made, skin int
	scale      float32 // the OS's text scale, which sizes the rows and the images
}

func (t *TreeViewWidget[T, K]) remake(c *ui.Context, place func()) {
	shape := read(&t.core, func() treeShape { return treeShape{made: t.made} })
	win := windowOf(c)
	ui.DynamicOn(func() treeShape {
		s := shape()
		s.skin, s.scale = win.skin.Get(), c.Preferences().TextScale
		return s
	}, func(treeShape) { place() })
}

func (t *TreeViewWidget[T, K]) build(c *ui.Context) ui.Element {
	// It fills the room it is given, as a ListBox does, unless it has a
	// height of its own.
	fill := style.Grow(read(&t.core, func() float32 {
		if t.style.set&pHeight != 0 {
			return 0
		}
		return 1
	}))
	return t.show(c, fill).el
}

// roots is ui's roots: the roots as they show, read again as the nodes change.
func (f *treeFrame[T, K]) roots() []treeItem[K] {
	f.shape.Get()
	mu.Lock()
	defer mu.Unlock()
	r := f.t.shownRoots()
	if f.measuring { // a window fitted to its content counts a few rows
		r = r[:min(len(r), fitRows)]
	}
	return r
}

// children is ui's children.
func (f *treeFrame[T, K]) children(it treeItem[K]) []treeItem[K] {
	mu.Lock()
	defer mu.Unlock()
	return f.t.kidsOf(it)
}

// show makes the tree, which grows as grow says, and what goes with it.
func (t *TreeViewWidget[T, K]) show(c *ui.Context, grow style.Attr) *treeFrame[T, K] {
	f := &treeFrame[T, K]{t: t, c: c, shape: ui.NewSignal(0), lines: map[treeItem[K]]*gridLine[T, K]{}, press: pressed(c)}
	p := t.follow(c)
	mu.Lock()
	t.frame = f
	f.shapes = t.shapes
	checks, activate, columns := t.checks, t.onActivate != nil, t.inColumns
	f.measuring = windows[c].measuring
	mu.Unlock()
	f.update()

	var look func(...style.Attr)
	if columns != nil {
		f.el = columns(f)
	} else {
		same := func(it treeItem[K]) treeItem[K] { return it }
		tr := ui.Tree(f.roots, same, f.children, f.row).Expanded(t.open.shown.keys()).Select(t.cursor)
		// Its check box and text are read, as on the fork, where ui reads a tree
		// item alone.
		// Indented as the fork's rows, whose gap also spaced the indentation
		// and the arrow apart.
		tr.RowLabel(t.labelOf).Skip(func(it treeItem[K]) bool { return it.head == waitRow }).ReadInside().IndentGap(c.Theme().Space(1))
		tr.BeforePress(func() { f.press(true) }) // a click on what the window shows chosen is no change to ui
		tr.ChooseOneAsMany(noLine[K]())          // Shift, Cmd+A and Cmd-click as the fork's tree
		tr.EditOnTheText()                       // a slow click edits on the node's text, as the fork's
		tr.AltOpensAll()                         // Shift-click on an arrow opens the node alone, as the fork's
		tr.PageByTheBox()                        // Page Down off the Mac as the fork's
		tr.KeepLookInactive()                    // not gray in an inactive window, as the fork's
		if activate {
			tr.OnActivate(t.activated)
		}
		// Not KeepRows: ui makes a row again as its node gains or loses its
		// arrow, and keeps it otherwise, as its key is all its item holds.
		f.el, f.name, f.draft, f.resume = tr.Element, tr.SetRowName, tr.ChosenDraft, tr.EditChosenFrom
		f.place = func() any { return tr.Place() }
		f.setPlace = func(v any) {
			if p, ok := v.(ui.ListPlace); ok { // not a place in columns
				tr.SetPlace(p)
			}
		}
		look = func(a ...style.Attr) {
			tr.SelectionLook(a...)
			// The skin's row height is the row's, as the fork's, not that
			// of what the row holds with ui's padding around it. After
			// SelectionLook, which sets the rows' style again.
			if tk, scale := skinOf(c); tk.RowHeight > 0 {
				tr.RowStyle(style.Of(style.PaddingY(0), style.MinHeight(tk.RowHeight*scale)))
			}
		}
	}
	e := f.el
	e.KeepScrollbars(true) // as the fork's lists: also with the pointer elsewhere
	if tk, _ := skinOf(c); tk != nil && look != nil {
		// The skin's chosen row while the tree has the focus, light or dark as
		// the theme turns; without the focus, ui's gray, as a ListBox's.
		light, dark := skinhook.Get(false), skinhook.Get(true)
		if light == nil || dark == nil {
			light, dark = tk, tk
		}
		look(style.Background(style.LightDark(light.RowSelected, dark.RowSelected)),
			style.TextColor(style.LightDark(skinhook.RowText(light), skinhook.RowText(dark))))
	}
	e.Style(grow)
	t.frameList(c, e)
	// The name and the tooltip are the tree's, not a box's around it.
	ui.Watch(read(&t.core, func() string { return t.accName }), func(name, was string) {
		if name != was {
			e.Label(name)
		}
	})
	e.Description(read(&t.core, t.tip))
	if checks {
		e.OnShortcut(0, ui.KeySpace, t.toggleCheck)
	}
	type user struct {
		at   treeItem[K]
		open uint64
	}
	take := func() { locked(t.takeUser) }
	e.OnChange(take)
	ui.Watch(func() user {
		set := t.open.shown.keys()
		set.Len() // follows the whole set
		return user{t.cursor.Get(), reactive.SetRevision(set)}
	}, func(_, _ user) { take() })
	ui.Watch(followImages(c, p, func() bool { return t.images != nil }), func(_, _ [2]int) { f.update() })
	keep(t, "place", f.place, f.setPlace)
	// The draft of the node chosen, which opens again only on that node.
	type draft struct {
		at   treeItem[K]
		text string
	}
	keep(t, "edit", func() any {
		if s, ok := f.draft(); ok {
			return draft{t.cursor.Peek(), s}
		}
		return nil
	}, func(v any) {
		if d := v.(draft); t.cursor.Peek() == d.at {
			f.resume(d.text)
		}
	})
	return f
}

// activated posts OnActivate for the node of it, double-clicked or chosen
// with Enter.
func (t *TreeViewWidget[T, K]) activated(it treeItem[K]) {
	if it.head != 0 {
		return
	}
	mu.Lock()
	fn := t.onActivate
	mu.Unlock()
	if fn != nil {
		k := it.k
		Post(func() { fn(k) })
	}
}

// update takes the changes made to the tree since it last ran: which nodes
// show where, what the rows made show, and what setters chose, opened and
// checked.
func (f *treeFrame[T, K]) update() {
	t := f.t
	var (
		reshaped bool
		changed  []*gridLine[T, K]
		names    []string          // theirs
		checks   []*gridLine[T, K] // whose check is not what they show
		at       = noLine[K]()
	)
	func() {
		mu.Lock()
		defer mu.Unlock() // the program's functions may panic
		if h := t.prepare; h != nil {
			h()
		}
		if reshaped = f.shapes != t.shapes; reshaped {
			f.shapes = t.shapes
		}
		for it, ln := range f.lines {
			n := t.nodes[it.k]
			if n == nil {
				continue // ui drops it as it walks the nodes again
			}
			if it.head == 0 {
				ln.r = &n.data
			}
			if v := t.itemVersion(it); v != ln.ver {
				name := t.loadingText()
				if it.head == 0 {
					name = t.text(ln.r)
				}
				ln.ver, changed, names = v, append(changed, ln), append(names, name)
			}
			if ln.checked != nil && ln.checked.Peek() != t.checked.value.Has(it.k) {
				checks = append(checks, ln)
			}
		}
		if k, ok := t.selection(); ok {
			at = treeItem[K]{k: k}
		}
		t.chosen.changed, t.chosen.dirty = nil, false   // ui holds cursor alone
		t.checked.changed, t.checked.dirty = nil, false // the rows read value
	}()
	reactive.Batch(func() {
		t.cursor.Set(at)
		t.open.bind()
		if reshaped {
			bump(f.shape)
		}
	})
	for i, ln := range changed {
		bump(ln.tick)
		if f.name != nil {
			f.name(ln.key, names[i])
		}
	}
	for _, ln := range checks {
		ln.checked.Set(!ln.checked.Peek())
	}
}

// row makes the row of it, after its arrow.
func (f *treeFrame[T, K]) row(it treeItem[K], _ ui.TreeRow) {
	f.content(it)
}

// lineOf returns the line of the row of it, made with the first of its cells,
// which goes on showing it as it changes; nil for a node gone.
func (f *treeFrame[T, K]) lineOf(it treeItem[K]) *gridLine[T, K] {
	if ln := f.lines[it]; ln != nil {
		return ln
	}
	t := f.t
	ln := &gridLine[T, K]{key: it, tick: ui.NewSignal(0)}
	mu.Lock()
	defer mu.Unlock()
	n := t.nodes[it.k]
	if n == nil {
		return nil
	}
	if it.head == 0 {
		ln.r = &n.data
	}
	ln.ver = t.itemVersion(it)
	if t.checks && it.head == 0 {
		ln.checked = ui.NewSignal(t.checked.value.Has(it.k))
	}
	f.lines[it] = ln
	ui.OnCleanup(func() {
		if f.lines[it] == ln {
			delete(f.lines, it)
		}
	})
	return ln
}

// content makes the content of the row of it: its check box, its image and
// its text, or the Loading text.
func (f *treeFrame[T, K]) content(it treeItem[K]) {
	t, c := f.t, f.c
	ln := f.lineOf(it)
	if ln == nil {
		return
	}
	mu.Lock()
	image, side, label := t.image, t.imageSize, t.labelRow
	mu.Unlock()
	if it.head == waitRow {
		ui.Text(func() string {
			ln.tick.Get()
			mu.Lock()
			defer mu.Unlock()
			return t.loadingText()
		}).Style(style.SingleLine(true), style.TextColor(c.Theme().TextMuted))
		return
	}
	side = cmp.Or(side, iconSide(c))
	text := follow(ln, t.text)
	ui.Row().Style(style.Dynamic(func() style.Attr {
		out := []style.Attr{style.Align(style.Center), style.Gap(c.Theme().Space(1)), style.Grow(1)}
		if tk, scale := skinOf(c); tk != nil && tk.RowHeight > 0 {
			out = append(out, style.MinHeight(tk.RowHeight*scale))
		}
		return style.Of(out...)
	})).Children(func() {
		if ln.checked != nil {
			// It takes no focus: Space checks the node chosen.
			k := it.k
			checkSized(c, ui.Checkbox(ln.checked, ""), ln.checked.Get).Label(text).TabStop(false).KeepFocus().OnChange(func() {
				locked(func() { t.check(k, !t.checked.value.Has(k)) })
			})
		}
		if image != nil {
			ui.Dynamic(func() {
				if b := follow(ln, image)(); b != nil {
					ui.Image(b).Style(style.Size(side))
				}
			})
		}
		if label != nil && label(f, ln, text) {
			return
		}
		ui.Text(text).Style(style.SingleLine(true))
	})
}

func (t *TreeViewWidget[T, K]) fillsAcross() bool { return true }

// loadingText is the text of the Loading row: the app's, else the language's.
func (t *TreeViewWidget[T, K]) loadingText() string {
	if t.loading != "" {
		return t.loading
	}
	return l10n.Loading()
}
