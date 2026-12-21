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
	"slices"
	"weak"

	"github.com/egoist/mygo/internal/reactive"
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
	id  int
	ctl *Control // the control, boxed once for the rows of containers (boxed)
	// views are the windows that show the widget or read it.
	views     map[*ui.Context]*place
	hidden    bool
	disabled  bool
	wantFocus int  // Focus asked for the keyboard focus: the focusTurn then, 0 for no (focus.go)
	still     bool // it takes no focus but where it has a click: no window follows its focus
	names     bool // its build names the element, accName first
	isGroup   bool // a group: SetAccessibleName names the element, not what takes the focus in it
	control   bool // at least the skin's ControlHeight high (controlHeight)
	tooltip   string
	accName   string  // SetAccessibleName's
	ownStyle  Style   // what the control's own methods set
	applied   []Style // Apply's styles
	style     Style   // applied merged, ownStyle last: what shows
	styled    bool    // style sets anything
	skinKind  uint8   // 1 + the skinhook.Kind of the skin's look the control takes, 0 for none (lookAs)
	status    Status  // the status a Badge or an InfoBar shows, which the status roles resolve to (styling)
	place     layout
	// hiddenBy and disabledBy say whether the widget is hidden or disabled with
	// another, as the label of a row of Fields with its control: nil is never.
	hiddenBy, disabledBy func() bool
	row                  *fieldRow // the row of a Fields it is in: its label, its control or its action
	// selected says whether the control shows the Selected variant of its styles,
	// under mu, as a toggle that is on does: the family of one sets it, from what
	// it keeps itself, and nil is never.
	selected func() bool
	// fills is whether the control stretches across the box that holds it
	// (setFills), which a container with fillsAsHeld does while one of the
	// fillers it holds does. holders are the containers holding it, weakly: a
	// control that lives on does not keep those the program dropped.
	fills, fillsAsHeld bool
	fillers            int
	// viewport is whether the control scrolls or virtualizes itself though it
	// does not fill (scrolls), and so is not put in a scroller as a page: a
	// container with viewsAsHeld is one while viewports of those it holds that
	// show are.
	viewport, viewsAsHeld bool
	viewports             int
	holders               []weak.Pointer[core]
	kept                  map[keptKey]*kept // by part and window, on the windows' thread (keep)
	onFocusOut            func()
	click                 func()
	menu                  []MenuItem // ContextMenu's
	errMsg                string     // ErrorProvider's
	errBy                 *ErrorProviderWidget
	validating            func() bool // OnValidating's
	rules                 *ruleList   // Rule's
	bound                 binding     // Bind's
	group                 *radioGroup // the radio buttons added to the widget, a container
	// after styles e, the element of the widget, once the styles of every widget
	// are on it, as a text box makes room for its icon beside the padding they
	// set. Set when made.
	after func(c *ui.Context, e ui.Element)
	// superTip is SetSuperTip's, nil for none, and buildTip gives an element
	// its look, set with it: an app that sets none does not link the builder.
	superTip *superTipState
	buildTip func(c *ui.Context, b *core, e ui.Element)
	dnd      dragDrop // drag sources and drop targets (dnd.go)
}

func (c *common[W]) init(self *W) {
	c.self, c.id = self, newID()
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
	c.change(func() { c.setHidden(!v) })
	return c.self
}

// OnClick runs fn when the widget is clicked: gota's EventBox, on any
// widget. Buttons have their own OnClick.
func (c *common[W]) OnClick(fn func()) *W { c.change(func() { c.click = fn }); return c.self }

// Focus moves the keyboard focus to the widget when it next draws, or once it
// can take it: shown, enabled, and in a window. The user moving the focus, or a
// Focus of another widget, cancels one that waits.
func (c *common[W]) Focus() *W { c.change(c.askFocus); return c.self }

func (b *core) base() *core { return b }

// boxed returns w, whose core is b, by the same pointer each time. The rows of
// a container hold it, as ui.For compares rows: a Control may have no ==, and
// be unequal to itself, as a struct of the program's with a function in it,
// whose row each change of the container would make anew. Under mu.
func (b *core) boxed(w Control) *Control {
	if b.ctl == nil {
		b.ctl = &w
	}
	return b.ctl
}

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

// SetDisabled disables the widget, or enables it again. A widget disabled
// with the focus in it gives the focus to the next tab stop, as WinForms does.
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

// grow says whether a widget grows along the box that holds it.
type grow uint8

const (
	asStyled grow = iota // as its HExpand or VExpand says
	always
	never
)

// growths are the attributes of each grow.
var growths = [...]style.Attr{always: style.Grow(1), never: style.Grow(0)}

// remaker is a control that makes its element anew as it changes, in place
// of binding what changed: place makes it, and what render binds on it, in
// the Dynamic remake runs it in.
type remaker interface {
	remake(c *ui.Context, place func())
}

// render makes w's element in the current view, in a box laid out along d,
// and binds what every widget has: shown, enabled, named, described and
// styled. grows, which may be nil, is what the box makes of its growing. The
// place counts in its window, so that changes reach it, until the view goes.
func render(w Control, d direction, grows func() grow) { renderCell(w, d, grows, nil) }

// renderCell is render, with cell run on the element each time it is made, its
// style over the widget's.
func renderCell(w Control, d direction, grows func() grow, cell func(e ui.Element)) {
	b := w.base()
	c := ui.Current()
	p := b.follow(c)
	mu.Lock()
	follows := !b.still || b.click != nil
	mu.Unlock()
	var e ui.Element
	var focus *ui.FocusPlace
	place := func() {
		if e = w.build(c); e != (ui.Element{}) {
			if follows {
				focus = e.FocusPlace()
			}
			b.bind(c, p, e, d, grows)
			if c.Inspecting() {
				b.leaveNote(c, w, e)
			}
			if cell != nil {
				cell(e)
			}
		}
	}
	// Before the build, whose bindings may make what has the focus anew as
	// the widget changes, as BreadCrumb's links: the element hides with it.
	ui.Watch(read(b, b.isHidden), func(now, _ bool) {
		if now && e != (ui.Element{}) {
			p.win.hides(e)
		}
	})
	if follows {
		// Out of what remake makes anew, where ui itself keeps the focus.
		b.keepFocus(w, p.win, func() (ui.Element, *ui.FocusPlace) { return e, focus })
	}
	if r, ok := w.(remaker); ok {
		r.remake(c, place)
	} else {
		place()
	}
}

// bind binds on e, the element of w, what every widget has.
func (b *core) bind(c *ui.Context, p *place, e ui.Element, d direction, grows func() grow) {
	field := e // what takes the focus
	p.d = d
	if p.field != (ui.Element{}) {
		field, p.field = p.field, ui.Element{}
	}
	e.Hidden(read(b, b.isHidden))
	disabled := read(b, func() bool { return b.disabled || b.disabledBy != nil && b.disabledBy() })
	// A control that turns disabled with the focus in it gives the focus to
	// the next tab stop, as WinForms does, where ui would drop it: before
	// e.Disabled's binding, while the focus is still in it.
	ui.Watch(disabled, func(now, _ bool) {
		if now && e.FocusWithin() {
			if next := nextTabStop(c, e); next != (ui.Element{}) {
				next.Focus()
			}
		}
	})
	e.Disabled(disabled)
	// No tooltip until the widget has one: an empty one would take the place
	// of the element's own description, as a color well's hex color.
	tip, tipped := read(b, b.tip), false
	ui.Watch(tip, func(s, _ string) {
		if tipped = tipped || s != ""; tipped {
			e.Tooltip(s)
		}
	})
	if field != e {
		// The tip shows over the whole control, and describes the field
		// that takes the focus, which assistive technology reads, as the
		// fork's: e is no access node of its own.
		field.Description(tip)
	}
	if b.control {
		e.Style(style.Dynamic(func() style.Attr { p.ver.Get(); return b.controlHeight(c) }))
	}
	e.Style(style.Dynamic(read(b, b.stretch))) // under the widget's own alignment, which wins
	e.Style(style.Dynamic(func() style.Attr {
		p.ver.Get()
		p.win.skin.Get()
		t, hc := c.Theme(), c.Preferences().HighContrast
		own := ownEdges{e.BorderWidths(), e.Radii()}
		mu.Lock()
		focused := b.shows(vFocused)
		mu.Unlock()
		focused = focused && field.Focused() // followed only where it shows
		mu.Lock()
		defer mu.Unlock()
		return style.Of(append(b.place.attrs(d), b.styleAttrs(t, hc, own, focused))...)
	}))
	if grows != nil {
		e.Style(style.Dynamic(func() style.Attr { return growths[grows()] }))
	}
	if b.after != nil {
		b.after(c, e)
	}
	// What an element takes whole, and not by a binding, it takes as the
	// widget first asks for it: an element with a click is a control, and one
	// asked for its focus has to take it.
	has := lateParts{scope: reactive.CurrentOwner(), field: field}
	ui.Watch(p.ver.Get, func(int, int) { b.late(p, e, &has) })
}

// nextTabStop returns the first tab stop after e, outside it, round to the
// first of the window; the zero Element for none.
func nextTabStop(c *ui.Context, e ui.Element) ui.Element {
	var first ui.Element
	for _, x := range c.TabOrder() {
		if e.Contains(x) {
			continue
		}
		if e.Precedes(x) {
			return x
		}
		if first == (ui.Element{}) {
			first = x
		}
	}
	return first
}

// isHidden reports whether the widget is hidden, itself or with another. Under mu.
func (b *core) isHidden() bool { return b.hidden || b.hiddenBy != nil && b.hiddenBy() }

// lateParts says what an element has already of what late gives it.
type lateParts struct {
	name, click, focusOut, follow, menu, mark, tip bool
	// scope is the view's: what late makes in its own goes as it runs again.
	scope *reactive.Owner
	field ui.Element // the element, or what inside it takes the focus for it
	dnd   *dndParts  // what it has of drag and drop, nil for none yet
}

// late gives e the name, the click and the focus the widget was asked for.
func (b *core) late(p *place, e ui.Element, has *lateParts) {
	mu.Lock()
	name := !has.name && !b.names && b.accName != ""
	named := has.field
	if b.isGroup {
		named = e
	}
	click := !has.click && b.click != nil
	track := !has.focusOut && (b.onFocusOut != nil || b.rules != nil)
	follow := !has.follow && (!b.still || b.click != nil || b.wantFocus != 0)
	focus := b.wantFocus != 0
	var menu func(*core, ui.Element)
	if !has.menu && len(b.menu) > 0 {
		menu = contextMenu
	}
	tip := b.buildTip
	if has.tip {
		tip = nil
	}
	dnd := applyDnD
	if d := &b.dnd; dnd != nil && !d.hasValue && d.data == nil && len(d.targets) == 0 && d.files == nil && d.dropped == nil {
		dnd = nil
	}
	var mark func(*core, *place, ui.Element)
	if !has.mark && b.errMsg != "" {
		mark = errorMark
	}
	mu.Unlock()
	if name {
		has.name = true
		has.scope.Run(func() {
			// The field that takes the focus, as the fork's: a date picker's
			// date field, not the row around it; a group itself. "" is the
			// name of what it shows.
			named.Label(read(b, func() string { return b.accName }))
		})
	}
	if click {
		has.click = true
		e.OnClick(func() { b.postHandler(&b.click) })
	}
	if menu != nil {
		has.menu = true
		has.scope.Run(func() { menu(b, e) })
	}
	if dnd != nil {
		if has.dnd == nil {
			has.dnd = &dndParts{}
		}
		has.scope.Run(func() { dnd(b, e, has.dnd) })
	}
	if tip != nil {
		has.tip = true
		has.scope.Run(func() { tip(ui.Current(), b, e) })
	}
	if mark != nil {
		has.mark = true
		has.scope.Run(func() { mark(b, p, e) })
	}
	if track {
		has.focusOut = true
		moved := func(on bool) {
			if !on {
				p.win.leaves()
				mu.Lock()
				own := b.hidden || b.disabled
				mu.Unlock()
				if !own && !has.field.Available() {
					// It went with what holds it, hidden or disabled: the user did
					// not leave it, and a form that closes tells it still. One
					// hidden itself left it, as on the fork.
					return
				}
			}
			b.focusMoved(p.win, on)
		}
		if p.focusAt != nil { // the focus is in the field, not on it
			has.scope.Run(func() {
				ui.Watch(has.field.FocusWithin, func(on, was bool) {
					f := &p.win.focus
					if !on && f.back != (ui.Element{}) && f.back == p.focusAt() {
						return // the one that had it went, and the field has it back
					}
					if f.tabs != nil && &f.tabs.core == b {
						if on { // ui gave it to the strip made anew
							f.tabs = nil
						}
						return
					}
					if on != was {
						moved(on)
					}
				})
			})
		} else {
			if has.field.Focused() { // the handler came after the focus
				b.focusMoved(p.win, true)
			}
			has.field.WatchFocus(moved) // beside the element's own OnFocus
		}
	}
	if follow {
		has.follow = true
		has.scope.Run(func() { p.followFocus(has.field) })
	}
	if focus {
		p.win.want(b)
	}
}

// focusMoved notes that the keyboard focus came to the widget in win, or left
// it, and then posts its OnFocusOut: a form that closes tells the control that
// has the focus, and waits for its handler (leaveFocus).
func (b *core) focusMoved(win *window, on bool) {
	mu.Lock()
	defer mu.Unlock()
	f := win.form
	if f != nil {
		if on {
			f.focused = b
		} else if f.focused == b { // not yet another control, told first
			f.focused = nil
		}
	}
	if !on && b.onFocusOut != nil {
		f.postFocusOut(b.onFocusOut)
	}
	if !on && b.rules != nil {
		Post(b.rules.leave) // after OnFocusOut: SetValidateOnLeave's providers check
	}
}

// tip is the text of the widget's tooltip: its error, then its own. Under mu.
func (b *core) tip() string {
	own := b.ownTip()
	if b.errMsg == "" || own == "" {
		return b.errMsg + own
	}
	return b.errMsg + "\n" + own
}

// ownTip is the text of the widget's own tooltip: its SuperTip's, or
// SetTooltip's. Under mu.
func (b *core) ownTip() string {
	if b.superTip != nil {
		return b.superTip.said
	}
	return b.tooltip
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
		ui.Column().Style(style.Size(style.Fill)).Children(func() { render(w, vertical, nil) })
	}
}

// stretch is the alignment of a control that stretches across the box that
// holds it (setFills). Under mu.
func (b *core) stretch() style.Attr {
	if b.fills {
		return style.AlignSelf(style.Stretch)
	}
	return style.Attr{}
}

// overs are what draws over each element of the widgets that more than one part
// draws over, as a text box's icon and the error mark: ui's DrawOver takes one
// function. On the windows' threads.
var overs = map[ui.Element][]*func(*ui.Painter, ui.Rect){}

// drawOver has fn draw over e after what drew over it before, until the scope
// being made goes.
func drawOver(e ui.Element, fn func(*ui.Painter, ui.Rect)) {
	f := &fn
	overs[e] = append(overs[e], f)
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		for _, f := range overs[e] {
			(*f)(p, r)
		}
	})
	ui.OnCleanup(func() {
		if left := slices.DeleteFunc(overs[e], func(o *func(*ui.Painter, ui.Rect)) bool { return o == f }); len(left) > 0 {
			overs[e] = left
		} else {
			delete(overs, e)
		}
	})
}
