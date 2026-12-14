// Package widget builds user interfaces from widgets that live on: make a
// widget once, keep it, and change it from any goroutine; the windows
// showing it follow. It is ui, the retained toolkit, wrapped in the style of
// GTK wrappers such as gota:
//
//	var name *widget.TextBoxWidget
//	box := widget.VBox(8).Add(
//		widget.Label("Name").Bold(),
//		widget.TextBox().SetPlaceholder("Ann").AssignTo(&name),
//		widget.Button("Greet").OnClick(func() {
//			greeting.SetText("Hello, " + name.Text())
//		}),
//	)
//
// Handlers run one at a time on a goroutine of the package, never on the
// main thread, so they may block, as on a dialog.
package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// Control is a part of a user interface: a label, a box of controls, a
// table. The package's constructors make them, and Custom makes one of
// your own.
type Control interface {
	base() *core
	// build makes the control's element, in a view: once for each place it
	// shows in. What can change it binds to functions that read the widget
	// with read; it holds no lock while it calls ui.
	build(c *ui.Context) ui.Element
}

// core is the state every widget has. Its fields are guarded by mu.
type core struct {
	id int
	// ver moves on the threads of the windows showing the widget as it
	// changes (change): the bindings reading the widget follow it.
	ver *ui.Signal[int]
	// views counts the places the widget shows in, by window.
	views      map[*ui.Context]int
	hidden     bool
	disabled   bool
	wantFocus  bool // Focus asked for the keyboard focus
	names      bool // its build names the element, accName first
	control    bool // at least the skin's ControlHeight high (controlHeight)
	tooltip    string
	accName    string  // SetAccessibleName's
	ownStyle   Style   // what the control's own methods set
	applied    []Style // Apply's styles
	style      Style   // applied merged, ownStyle last: what shows
	styled     bool    // style sets anything
	skinKind   uint8   // 1 + the skinhook.Kind of the skin's look the control takes, 0 for none (lookAs)
	status     Status  // the status a Badge or an InfoBar shows, which the status roles resolve to (styling)
	place      layout
	onFocusOut func()
	click      func()
}

func (c *common[W]) init(self *W) {
	c.self, c.id = self, newID()
	c.ver = ui.NewSignal(0)
}

// restyle merges the control's styles, its own last. Under mu.
func (b *core) restyle() {
	var s Style
	for _, a := range b.applied {
		s = s.Merge(a)
	}
	b.style = s.Merge(b.ownStyle)
	b.place = b.style.layout()
	// A control that only places itself has nothing else to style.
	rest := b.style
	rest.set &^= pLayout
	b.styled = !rest.empty()
}

// SetVisible shows or hides the widget. A hidden widget keeps its values,
// caret, selection and scroll position; an open popup closes, and hiding
// it takes its keyboard focus.
func (c *common[W]) SetVisible(v bool) *W {
	c.change(func() { c.hidden = !v })
	return c.self
}

// OnClick runs fn when the widget is clicked: gota's EventBox, on any
// widget. Buttons have their own OnClick.
func (c *common[W]) OnClick(fn func()) *W { c.change(func() { c.click = fn }); return c.self }

// Focus moves the keyboard focus to the widget when it next draws.
func (c *common[W]) Focus() *W { c.change(func() { c.wantFocus = true }); return c.self }

func (b *core) base() *core { return b }

// lookAs makes the control take the skin's look of kind k.
func (b *core) lookAs(k skinhook.Kind) { b.skinKind = uint8(k) + 1 }

// lookStyle returns the skin's look of the control's kind, nil for none.
func (b *core) lookStyle() *Style {
	if b.skinKind == 0 {
		return nil
	}
	return lookOf(skinhook.Kind(b.skinKind - 1))
}

// lookOf returns the skin's look of kind k, nil for none. It allocates
// nothing: the skin boxed it once.
func lookOf(k skinhook.Kind) *Style {
	s, _ := skinhook.Look(k).(*Style)
	return s
}

// common gives the widget type W the methods every widget has. They
// return W, so calls chain.
type common[W any] struct {
	core
	self *W
}

// AssignTo stores the widget in *p, to keep a widget made inside a chain.
func (c *common[W]) AssignTo(p **W) *W { *p = c.self; return c.self }

// Visible reports whether the widget is shown.
func (c *common[W]) Visible() bool { mu.Lock(); defer mu.Unlock(); return !c.hidden }

// SetDisabled disables the widget, or enables it again.
func (c *common[W]) SetDisabled(d bool) *W { c.change(func() { c.disabled = d }); return c.self }

// SetTooltip sets the text shown while the pointer rests on the widget.
func (c *common[W]) SetTooltip(s string) *W { c.change(func() { c.tooltip = s }); return c.self }

// SetAccessibleName names the widget for assistive technology and a Tester
// (ByLabel), in place of the name it takes from its text, its tooltip or the
// label of its Fields row: an icon-only button, say. "" gives that name back.
func (c *common[W]) SetAccessibleName(s string) *W {
	c.change(func() { c.accName = s })
	return c.self
}

// OnFocusOut runs fn when the widget loses the keyboard focus, and when
// its form closes with the focus in it (before a dialog's Run returns;
// the app quitting does not wait for it).
func (c *common[W]) OnFocusOut(fn func()) *W { c.change(func() { c.onFocusOut = fn }); return c.self }

// direction is how a box lays out its children.
type direction uint8

const (
	vertical direction = iota
	horizontal
)

// remaker is a control that makes its element anew as it changes, in place
// of binding what changed: place makes it, and what render binds on it, in
// the Dynamic remake runs it in.
type remaker interface {
	remake(c *ui.Context, place func())
}

// render makes w's element in the current view, in a box laid out along d,
// and binds what every widget has: shown, enabled, named, described and
// styled, over is what the box sets on the element over all of it. The place
// counts in its window, so that changes reach it, until the view goes.
func render(w Control, d direction, over ...style.Attr) {
	b := w.base()
	c := ui.Current()
	mu.Lock()
	if b.views == nil {
		b.views = map[*ui.Context]int{}
	}
	b.views[c]++
	mu.Unlock()
	ui.OnCleanup(func() {
		mu.Lock()
		defer mu.Unlock()
		if b.views[c]--; b.views[c] == 0 {
			delete(b.views, c)
		}
	})
	place := func() {
		if e := w.build(c); e != (ui.Element{}) {
			b.bind(c, w, e, d)
			e.Style(over...)
		}
	}
	if r, ok := w.(remaker); ok {
		r.remake(c, place)
	} else {
		place()
	}
}

// bind binds on e, the element of w, what every widget has.
func (b *core) bind(c *ui.Context, w Control, e ui.Element, d direction) {
	e.Hidden(read(b, func() bool { return b.hidden }))
	e.Disabled(read(b, func() bool { return b.disabled }))
	e.Tooltip(read(b, func() string { return b.tooltip }))
	if b.control {
		e.Style(style.Dynamic(func() style.Attr { return b.controlHeight(c) }))
	}
	e.Style(style.Dynamic(func() style.Attr {
		if fillsAcross(w) {
			return style.AlignSelf(style.Stretch) // under the widget's own alignment, which wins
		}
		return style.Attr{}
	}))
	win := windowOf(c)
	e.Style(style.Dynamic(func() style.Attr {
		b.ver.Get()
		win.skin.Get()
		t, hc := c.Theme(), c.Preferences().HighContrast
		own := ownEdges{e.BorderWidths(), e.Radii()}
		mu.Lock()
		defer mu.Unlock()
		return style.Of(append(b.place.attrs(d), b.styleAttrs(t, hc, own))...)
	}))
	// What an element takes whole, and not by a binding, it takes as the
	// widget first asks for it: an element with a click is a control, and one
	// asked for its focus has to take it.
	var named, clicks, tracks bool
	ui.Watch(b.ver.Get, func(int, int) { b.late(e, &named, &clicks, &tracks) })
	b.late(e, &named, &clicks, &tracks)
}

// late gives e the name, the click and the focus the widget was asked for;
// the flags say what e has already.
func (b *core) late(e ui.Element, named, clicks, tracks *bool) {
	mu.Lock()
	name := !*named && !b.names && b.accName != ""
	click := !*clicks && b.click != nil
	track := !*tracks && b.onFocusOut != nil
	focus := b.wantFocus
	b.wantFocus = false
	mu.Unlock()
	if name {
		*named = true
		e.Label(read(b, func() string { return b.accName })) // "" is the name of what it shows
	}
	if click {
		*clicks = true
		e.OnClick(func() { b.postHandler(&b.click) })
	}
	if track {
		*tracks = true
		e.OnFocus(func(on bool) {
			if !on {
				b.postHandler(&b.onFocusOut)
			}
		})
	}
	if focus {
		e.Focus()
	}
}

// postHandler posts the handler *h holds now, if any.
func (b *core) postHandler(h *func()) {
	mu.Lock()
	fn := *h
	mu.Unlock()
	if fn != nil {
		Post(fn)
	}
}

// View returns a ui view showing w alone, for a ui.Tester or a window of
// your own: mygo.WindowOptions{Content: ui.View(widget.View(w))}.
func View(w Control) func() {
	return func() {
		enterWindow(ui.Current())
		ui.Column().Style(style.Size(style.Fill)).Children(func() { render(w, vertical) })
	}
}

// acrossFiller is a control that may stretch across the box that holds it.
type acrossFiller interface{ fillsAcross() bool }

// fillsAcross reports whether w stretches across the box that holds it: the
// controls that scroll or virtualize their rows (viewports: a list, table,
// tree, multi-line text, split, tab control, scroll panel) always do, as a
// row would otherwise center them at the height of all their content; the
// boxes and group boxes do when what they hold does, so that a box of labels
// stays centred and a box with a list passes the height down to it. The
// widget's own Align and VAlign still win (bind). A binding that asks follows
// w, and what it holds.
func fillsAcross(w Control) bool {
	f, ok := w.(acrossFiller)
	if !ok {
		return false
	}
	w.base().ver.Get()
	return f.fillsAcross()
}
