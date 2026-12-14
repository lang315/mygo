package widget

import (
	"math"
	"slices"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// Form is a top-level window showing a widget. Make it with NewForm,
// set it up, then Show it.
type Form struct {
	core          // its window follows it, as it does a control's
	title         string
	width, height int
	resizable     bool
	hideDisabled  bool // SetHideDisabledButtons
	minW, minH    int  // SetMinimumSize
	maximized     bool
	icon          []byte
	root          Control
	header        *HeaderBarWidget
	onClose       func() bool
	menu          []MenuItem
	strip         *MenuStrip
	status        Control       // StatusStrip's
	tools         Control       // ToolStrip's
	parent        *Form         // a dialog's; nil for a top-level window
	dialog        bool          // made by NewDialog: Escape asks to close it
	fixedFrame    bool          // a message dialog's: close button only, as a WinForms MessageBox
	deletable     bool          // the user may close it
	win           *mygo.Window  // nil until shown, and again once closed
	showing       bool          // shown, or being made, and not closed yet
	closing       bool          // Close is closing it: OnClose is not asked
	asking        bool          // OnClose is asking the user
	done          chan struct{} // closed when the shown window closes
	headless      chan struct{} // a DialogTester's: closed by Close, instead of a window
	shows         int           // a DialogTester's Runs after a Run: each is a new show, its view made anew
	focusOut      chan struct{} // closed once the last OnFocusOut its view posted ran
	bars          []*barView    // the MenuBars shown, where the form answers their keys
	focused       *core         // the control with an OnFocusOut that has the keyboard focus
	shortcuts     []formShortcut
	accept        *ButtonWidget     // Enter clicks it
	cancel        *ButtonWidget     // Escape clicks it
	fit           bool              // a dialog of height 0: Show measures its content
	fitScroll     bool              // the content is higher than the screen: it scrolls
	refit         int               // SetSize(width, 0) on a shown form: the width to fit the height at, on the next frame
	sizes         uint64            // SetSize calls so far: a refit measured before a later one does not resize
	tester        *Tester           // TestForm's: a refit resizes its viewport
	announce      string            // a validation message for the view to announce
	toasts        []toastOp         // ShowToast and CloseToast since the window last took its changes, to hand to ui
	wait          *waitText         // ShowWait's, nil when not waiting
	titleTabs     *TabControlWidget // SetTitleTabs's: the header bar shows its tabs (tabform.go)
	onShown       func()            // SplashScreen.CloseWhenShown's: run once, when the window next shows
}

// quit quits the app; tests replace it.
var quit = mygo.App.Quit

var (
	watchQuit sync.Once
	// quitAsked is set while the app runs its quit sequence, which asks
	// every window to close. Only the main thread touches it.
	quitAsked bool
)

func onBeforeQuit(e *mygo.QuitEvent) {
	quitAsked = true
	// The quit sequence runs on the main thread, and WhenReady queues
	// there once ready: the flag clears right after the sequence, whether
	// it quit or a window kept it from quitting.
	mygo.App.WhenReady(func() { quitAsked = false })
}

// NewForm makes a window, not shown yet.
func NewForm(title string, width, height int) *Form {
	return &Form{core: core{id: newID()}, title: title, width: width, height: height, resizable: true, deletable: true}
}

// Run runs an app with one window titled name: fn sets the window up on
// the event goroutine, then the window shows. Run returns when the app
// quits; call it from main.
func Run(name string, fn func(w *Form)) error {
	mygo.App.SetName(name)
	mygo.App.WhenReady(func() {
		w := NewForm(name, 1000, 700)
		Post(func() { fn(w); w.Show() })
	})
	return mygo.App.Run()
}

// do runs fn with the native window, if shown.
func (w *Form) do(fn func(n *mygo.Window)) {
	mu.Lock()
	n := w.win
	mu.Unlock()
	if n != nil {
		fn(n)
	}
}

func (w *Form) SetTitle(s string) *Form {
	w.change(func() { w.title = s })
	w.do(func(n *mygo.Window) { n.SetTitle(s) })
	return w
}

// SetSize sizes the window, in DIPs. On a form that is shown, a height of 0
// fits the window, once, to its content laid out at width (as a dialog of
// height 0 is at Show, and no higher than the work area less a margin,
// where the content scrolls): call it after SetContent when the content
// changed. Later changes of the content do not resize the window again, a
// later SetSize wins, and a maximized or minimized window is left alone. A
// dialog with a height of 0 fits again at its next Show.
func (w *Form) SetSize(width, height int) *Form {
	refit := false
	var n *mygo.Window
	w.change(func() {
		w.width, w.height, w.fit = width, height, height == 0 && w.dialog
		w.sizes++
		refit = height == 0 && (w.win != nil || w.tester != nil)
		w.refit = 0
		if refit {
			w.refit = width
		}
		n = w.win
	})
	if !refit {
		w.do(func(n *mygo.Window) { n.SetSize(width, height) })
	} else if n != nil { // after what the caller posted or set, the content is built
		Post(func() { w.refitWindow(n) })
	}
	return w
}

// refitWindow fits the shown window n to the content at the width SetSize
// asked, once. A headless form's Tester does it on its next frame.
func (w *Form) refitWindow(n *mygo.Window) {
	mu.Lock()
	width, sizes := w.refit, w.sizes
	w.refit = 0
	live := w.win == n
	mu.Unlock()
	if width == 0 || !live || n.IsMaximized() || n.IsMinimized() {
		return
	}
	h, scroll := w.measureOnMain(width, n)
	w.change(func() { w.fitScroll = scroll })
	// One resize, which moves the window up if it would end below the work
	// area, but not above the work area's top.
	b, cb := n.Bounds(), n.ContentBounds()
	r := mygo.Rectangle{X: cb.X, Y: cb.Y, Width: width, Height: h}
	if wa := mygo.Screen.DisplayMatching(b).WorkArea; r.Y+h > wa.Y+wa.Height {
		r.Y = max(wa.Y+wa.Height-h, wa.Y+cb.Y-b.Y)
	}
	// A SetSize made while the content was measured wins: its resize runs
	// on main, so checking there orders the two.
	mygo.RunOnMain(func() {
		mu.Lock()
		later := w.sizes != sizes
		mu.Unlock()
		if !later {
			n.SetContentBounds(r)
		}
	})
}

// SetIcon sets the window's icon from a PNG. macOS shows no window icons:
// there it does nothing (set the Dock's with mygo.App.Dock.SetIcon).
func (w *Form) SetIcon(png []byte) *Form {
	w.change(func() { w.icon = png })
	w.do(func(n *mygo.Window) { n.SetIcon(png) })
	return w
}

func (w *Form) SetResizable(on bool) *Form {
	w.change(func() { w.resizable = on })
	w.do(func(n *mygo.Window) { n.SetResizable(on) })
	return w
}

// SetHideDisabledButtons drops the minimize or maximize button while it is
// disabled (a form that is not resizable cannot be maximized), instead of
// drawing it greyed: for a small fixed-size window such as a login or key
// screen. The close button always stays. It applies at the next Show (see
// mygo.WindowOptions.HideDisabledButtons for the platforms it reaches).
func (w *Form) SetHideDisabledButtons(on bool) *Form {
	w.change(func() { w.hideDisabled = on })
	return w
}

// SetMinimumSize limits how small the user can resize the window, in DIPs; 0
// means no limit on that side. It applies at Show, on a window that is shown,
// and again at each later Show.
func (w *Form) SetMinimumSize(width, height int) *Form {
	w.change(func() { w.minW, w.minH = width, height })
	w.do(func(n *mygo.Window) { n.SetMinimumSize(width, height) })
	return w
}

// Maximize maximizes the window, or makes it maximized when shown.
func (w *Form) Maximize() *Form {
	w.change(func() { w.maximized = true })
	w.do((*mygo.Window).Maximize)
	return w
}

func (w *Form) Unmaximize() *Form {
	w.change(func() { w.maximized = false })
	w.do((*mygo.Window).Unmaximize)
	return w
}

// SetMenuBar sets the window's menu bar, on Linux and Windows. On macOS
// the menu bar is the app's, set with mygo.App.SetMenu; there it does
// nothing.
func (w *Form) SetMenuBar(items ...MenuItem) *Form {
	w.change(func() {
		w.menu = items
		if !macMenus {
			w.strip = nil // the bar is the last of SetMenuBar and MenuStrip
		}
	})
	w.do(func(n *mygo.Window) { n.SetMenu(mygo.NewMenu(nativeMenu(items))) })
	return w
}

// SetContent shows root in the window, replacing what it showed.
func (w *Form) SetContent(root Control) *Form { w.change(func() { w.root = root }); return w }

// UseHeaderBar draws the title bar with ui: the title, subtitle and
// widgets packed at its ends. Call it before Show.
func (w *Form) UseHeaderBar(subtitle string) *HeaderBarWidget {
	h := &HeaderBarWidget{subtitle: subtitle, win: w}
	h.init(h)
	h.lookAs(skinhook.KindHeaderBar)
	w.change(func() { w.header = h })
	return h
}

// HeaderBar returns the header bar, nil without UseHeaderBar.
func (w *Form) HeaderBar() *HeaderBarWidget { mu.Lock(); defer mu.Unlock(); return w.header }

// OnClose runs fn when the user asks to close the window, on the event
// goroutine; fn returning false keeps the window open. nil removes it.
func (w *Form) OnClose(fn func() bool) *Form { w.change(func() { w.onClose = fn }); return w }

// Native returns the mygo window, nil before Show and after the window
// closed.
func (w *Form) Native() *mygo.Window {
	if w == nil {
		return nil
	}
	mu.Lock()
	defer mu.Unlock()
	return w.win
}

// Show makes the window and shows it. It does nothing while the window is
// shown; a window that closed shows again.
func (w *Form) Show() { w.show(false) }

// show shows the window, as Show does; with cancel, a Close since Dialog.Run
// began keeps it hidden, and show reports false.
func (w *Form) show(cancel bool) bool {
	mu.Lock()
	if w.showing {
		mu.Unlock()
		return true
	}
	if cancel && w.closing {
		mu.Unlock()
		return false
	}
	w.showing, w.closing = true, false
	done := make(chan struct{})
	w.done = done
	opts := mygo.WindowOptions{
		Title: w.title, Width: w.width, Height: w.height,
		Maximized: w.maximized, MinWidth: w.minW, MinHeight: w.minH,
		Content: ui.View(w.view),
		// A dialog asks to close on Escape, as its close button does.
		CloseOnEscape:       w.dialog,
		HideDisabledButtons: w.hideDisabled,
	}
	if w.header != nil {
		opts.TitleBarStyle = mygo.TitleBarHidden
		opts.ClientDecorations = w.header.clientDecorations
	}
	if p := w.parent; p != nil && p.win != nil {
		opts.Parent, opts.Modal = p.win, true
	}
	icon, resizable, menu, strip := w.icon, w.resizable, w.menu, w.strip
	opts.DisableResize = !resizable
	opts.DisableMinimize, opts.DisableMaximize = w.fixedFrame, w.fixedFrame
	fit := w.fit
	mu.Unlock()
	if fit {
		w.fitWindow(&opts)
	}
	watchQuit.Do(func() { mygo.App.OnBeforeQuit(onBeforeQuit) })
	n := mygo.NewWindow(opts)
	if icon != nil {
		n.SetIcon(icon)
	}
	if !resizable {
		n.SetResizable(false)
	}
	if menu != nil {
		n.SetMenu(mygo.NewMenu(nativeMenu(menu)))
	}
	if strip != nil && !macMenus {
		n.SetMenu(strip.native())
	}
	if macMenus { // the app's menu bar is the strip of the form with the focus
		n.OnFocus(func() { claimAppMenu(w) })
	}
	closed := func() {
		mu.Lock()
		delete(shown, n)
		w.win, w.showing, w.asking = nil, false, false
		w.leaveFocus()
		mu.Unlock()
		close(done)
		releaseAppMenu(w)
	}
	// The window closes on the main thread: watched there, a close that
	// came since NewWindow returned is seen too, which Run would wait out.
	mygo.RunOnMain(func() {
		n.OnClose(w.closeAsked)
		n.OnClosed(closed)
		if n.IsDestroyed() {
			closed()
		}
	})
	closeNow := false
	var onShown func()
	w.change(func() {
		select {
		case <-done: // it closed already
		default:
			w.win = n
			shown[n] = w
			closeNow = w.closing // Close ran while the window was being made
			if !closeNow {
				onShown, w.onShown = w.onShown, nil
			}
		}
	})
	if closeNow {
		n.Close()
	} else if macMenus {
		claimAppMenuIfFree(w)
	}
	if onShown != nil {
		onShown()
	}
	return true
}

// closeAsked answers a request to close the window, on the main thread.
func (w *Form) closeAsked(e *mygo.CloseEvent) {
	if w.closeRequest() {
		e.PreventDefault()
	}
}

// closeRequest answers a request to close the window, as a click on its
// close button or Escape in a dialog makes, and reports whether to keep
// the window open.
func (w *Form) closeRequest() (keep bool) {
	mu.Lock()
	h, closing, asking, deletable := w.onClose, w.closing, w.asking, w.deletable
	if h != nil && !closing && deletable {
		w.asking = true
	}
	mu.Unlock()
	if closing {
		return false
	}
	if !deletable && !quitAsked { // the app quitting closes it anyway
		return true
	}
	if h == nil {
		return false
	}
	// The user's answer comes from the event goroutine: keep the window,
	// ask, and close it if the answer is yes. Keeping it stops a quit too,
	// so a yes then quits again. A request while asking is dropped.
	if asking {
		return true
	}
	quitting := quitAsked
	Post(func() {
		yes := h()
		mu.Lock()
		w.asking = false
		mu.Unlock()
		if yes {
			w.closeAnyway()
			if quitting {
				quit()
			}
		}
	})
	return true
}

// Close closes the window without asking OnClose.
func (w *Form) Close() { w.closeAnyway() }

func (w *Form) closeAnyway() {
	mu.Lock()
	n := w.win
	w.closing = true
	if h := w.headless; h != nil {
		select {
		case <-h:
		default:
			w.leaveFocus()
			close(h)
		}
	}
	mu.Unlock()
	if n != nil {
		n.Close()
		mu.Lock()
		delete(shown, n)
		mu.Unlock()
	}
}

// leaveFocus posts the OnFocusOut of the control that has the keyboard
// focus as the form closes, as GTK and WinForms tell it: ui tells nothing of a
// window that goes. Called under mu.
func (w *Form) leaveFocus() {
	c := w.focused
	w.focused = nil
	if c != nil && c.onFocusOut != nil {
		w.postFocusOut(c.onFocusOut)
	}
}

// postFocusOut posts fn, an OnFocusOut, and has w.focusOut close once it
// ran, for Run to wait on. w is nil for a view that is no form's. Called
// under mu.
func (w *Form) postFocusOut(fn func()) {
	if w == nil {
		Post(fn)
		return
	}
	ran := make(chan struct{})
	w.focusOut = ran
	Post(func() { defer close(ran); fn() })
}

// formPart is a part of a form's view, from its top.
type formPart uint8

const (
	headerPart formPart = iota
	toolsPart
	contentPart
	scrolledPart // the content, in a scroll view
	roomPart     // of a form with no content, which keeps the status strip at the bottom
	statusPart
)

// formRow is a row of a form's view.
type formRow struct {
	part formPart
	w    *Control // nil for the room
}

// rows returns the rows the form shows. Under mu.
func (w *Form) rows() []formRow {
	var rows []formRow
	add := func(p formPart, c Control) {
		rows = append(rows, formRow{p, c.base().boxed(c)})
	}
	if w.header != nil {
		add(headerPart, w.header)
	}
	if w.tools != nil {
		add(toolsPart, w.tools)
	}
	switch {
	case w.root != nil && w.fitScroll:
		add(scrolledPart, w.root)
	case w.root != nil:
		add(contentPart, w.root)
	case w.status != nil:
		rows = append(rows, formRow{part: roomPart})
	}
	if w.status != nil {
		add(statusPart, w.status)
	}
	return rows
}

// view is the form's view, in its window or in a Tester.
func (w *Form) view() {
	c := ui.Current()
	win := enterWindow(c)
	mu.Lock()
	win.form = w
	mu.Unlock()
	p := w.follow(c)
	// A DialogTester's Run after a Run is a new show: the view is made anew,
	// its drop-downs closed, as in a window shown again.
	ui.DynamicOn(read(&w.core, func() int { return w.shows }), func(int) {
		ui.Column().Style(style.Size(style.Fill)).Children(func() {
			ui.For(read(&w.core, w.rows), func(r formRow) formRow { return r }, func(r formRow) {
				switch r.part {
				case roomPart:
					ui.Spacer()
				case contentPart:
					render(*r.w, vertical, func() grow { return always })
				case scrolledPart:
					// Vertical only: the content keeps the window's width, so its labels
					// wrap there, as when it fits. (Content wider than the window is cut
					// at its edge, as it is when it fits.)
					ui.ScrollView().Style(style.Grow(1)).Children(func() { render(*r.w, vertical, nil) })
				default:
					render(*r.w, vertical, nil)
				}
			})
		})
	})
	w.formKeys(win)
	if win.measuring {
		return // a measure leaves it to the window
	}
	for _, hook := range []*func(*ui.Context, *Form){&toastHook, &waitHook} {
		ui.Show(func() bool {
			win.state.Get()
			p.ver.Get()
			mu.Lock()
			defer mu.Unlock()
			return *hook != nil
		}, func() { (*hook)(c, w) })
	}
	ui.Watch(p.ver.Get, func(int, int) {
		mu.Lock()
		s := w.announce
		w.announce = ""
		mu.Unlock()
		if s != "" {
			c.Announce(s)
		}
	})
}

// measured is view for a measure, made in no window: it takes nothing that
// waits for the window, as what a control keeps or its focus.
func (w *Form) measured() {
	enterWindow(ui.Current()).measuring = true
	w.view()
}

// HeaderBarWidget is a title bar drawn with ui, holding widgets at its
// ends. The platform keeps its window buttons.
type HeaderBarWidget struct {
	common[HeaderBarWidget]
	win        *Form
	subtitle   string
	start, end []Control
	// clientDecorations: the header bar is the only title bar on Wayland.
	clientDecorations bool
}

func (h *HeaderBarWidget) SetTitle(s string) *HeaderBarWidget { h.win.SetTitle(s); return h }
func (h *HeaderBarWidget) SetSubtitle(s string) *HeaderBarWidget {
	h.change(func() { h.subtitle = s })
	return h
}
func (h *HeaderBarWidget) PackStart(ws ...Control) *HeaderBarWidget {
	h.change(func() { h.start = h.add(h.start, ws) })
	return h
}
func (h *HeaderBarWidget) PackEnd(ws ...Control) *HeaderBarWidget {
	h.change(func() { h.end = h.add(h.end, ws) })
	return h
}

// ClientDecorations makes the window draw the only title bar under a
// Wayland compositor that decorates windows, with the desktop's window
// buttons (see mygo.WindowOptions.ClientDecorations). It applies at the
// next Show.
func (h *HeaderBarWidget) ClientDecorations(on bool) *HeaderBarWidget {
	h.change(func() { h.clientDecorations = on })
	return h
}

func (h *HeaderBarWidget) build(c *ui.Context) ui.Element {
	bar := c.TitleBar()
	space := func(n float32) func() float32 { return func() float32 { return c.Theme().Space(n) } }
	// The start and end items each take an equal share of what the title
	// leaves, the side with the smaller inset starting from the difference:
	// so the title is centred on the window, not on what the buttons and
	// items leave. Items wider than their share push the title aside instead.
	side := func(start bool, justify style.Alignment, items func() []*Control) {
		ui.Row().Style(style.Grow(1), style.Align(style.Center), style.Justify(justify), style.Gap(space(2)),
			style.Basis(func() style.Length {
				b := bar.Get()
				left := start != (c.Direction() == ui.RightToLeft) // right to left, the start items are on the right
				if left {
					return style.Px(max(b.Right-b.Left, 0))
				}
				return style.Px(max(b.Left-b.Right, 0))
			})).Children(func() {
			h.items(items)
		})
	}
	// A minimum, not a fixed height: a subtitle or a child taller than the bar
	// makes it grow. The row centers its items.
	row := ui.Row().DragWindow().Style(style.Align(style.Center), style.Gap(space(2)), style.Dynamic(func() style.Attr {
		b, room := bar.Get(), c.Theme().Space(2)
		look := style.Of(style.MinHeight(max(b.Height, 32)), style.PaddingLeft(b.Left+room), style.PaddingRight(b.Right+room))
		if tk, _ := skinOf(c); tk != nil {
			look = style.Of(look, style.Background(tk.Chrome))
		}
		return look
	}))
	return row.Children(func() {
		ui.DynamicOn(read(&h.win.core, func() *TabControlWidget { return h.win.titleTabs }), func(n *TabControlWidget) {
			if n != nil {
				mu.Lock()
				tabs := headerTabs
				mu.Unlock()
				tabs(c, h, n)
				return
			}
			side(true, style.Start, func() []*Control { return boxedAll(h.start) })
			// Padding here, not on the row: only the title and subtitle grow the
			// bar by it. One line each, so a long title or subtitle cannot grow the bar
			// (a measure has no title bar, so a wrapped bar would cut a fitted window).
			ui.Column().Style(style.Align(style.Center), style.PaddingY(space(1))).Children(func() {
				ui.Text(read(&h.win.core, func() string { return h.win.title })).Style(style.FontWeight(style.Bold), style.MaxLines(1))
				ui.Show(read(&h.core, func() bool { return h.subtitle != "" }), func() {
					ui.Text(read(&h.core, func() string { return h.subtitle })).
						Style(style.TextColor(style.Palette.TextMuted), style.MaxLines(1))
				})
			})
			side(false, style.End, func() []*Control {
				end := boxedAll(h.end)
				slices.Reverse(end)
				return end
			})
		})
	})
}

// items makes the widgets get returns in the bar's row.
func (h *HeaderBarWidget) items(get func() []*Control) {
	ui.For(read(&h.core, get), func(w *Control) int { return (*w).base().id }, func(w *Control) { render(*w, horizontal, nil) })
}

// boxedAll returns ws for the rows of a container (boxed). Under mu.
func boxedAll(ws []Control) []*Control {
	rows := make([]*Control, len(ws))
	for i, w := range ws {
		rows[i] = w.base().boxed(w)
	}
	return rows
}

// add appends the widgets not yet in the bar to side. Under mu.
func (h *HeaderBarWidget) add(side, ws []Control) []Control {
	for _, w := range ws {
		if !slices.Contains(h.start, w) && !slices.Contains(h.end, w) && !slices.Contains(side, w) {
			side = append(side, w)
		}
	}
	return side
}

// fitMargin is what a fitted window leaves of the work area for its title bar
// and the room around it, in DIPs.
const fitMargin = 80

// fitWindow sizes the window to its content, as WinForms' AutoSize does at
// show: the height of the content laid out at the window's width (800 when it
// has none), as the size of its page area, no higher than the work area less
// fitMargin, where the content scrolls instead.
func (w *Form) fitWindow(opts *mygo.WindowOptions) {
	width := opts.Width
	if width == 0 {
		width = 800
	}
	// The display of the window the dialog is over, else the primary one.
	mu.Lock()
	var over *mygo.Window
	if p := w.parent; p != nil {
		over = p.win
	}
	mu.Unlock()
	h, scroll := w.measureOnMain(width, over)
	mu.Lock()
	w.fitScroll = scroll
	mu.Unlock()
	opts.Width, opts.Height, opts.UseContentSize = width, h, true
}

// measureOnMain is measureFit on the main thread, where the windows draw: the
// measure builds the view with the process's text system, whose glyph atlas
// is for one thread only, and writes the package's build state. The caller
// holds no lock. After the app quit it measures nothing, and returns 0.
func (w *Form) measureOnMain(width int, over *mygo.Window) (h int, scroll bool) {
	mygo.RunOnMain(func() { h, scroll = w.measureFit(width, over) })
	return h, scroll
}

// measureFit returns the height of the content laid out at width, the page
// area's, clamped to the work area of the display of over (nil for the
// primary one) less fitMargin, and whether it was: the content scrolls then.
func (w *Form) measureFit(width int, over *mygo.Window) (h int, scroll bool) {
	disp := mygo.Screen.PrimaryDisplay()
	if over != nil {
		disp = mygo.Screen.DisplayMatching(over.Bounds())
	}
	measure := func() int {
		return int(math.Ceil(float64(ui.View(w.measured).MeasureHeight(float32(width), float32(disp.ScaleFactor)))))
	}
	h = measure()
	// A sidebar's dialog fits its tallest page, not the one shown first: the
	// others are measured, built headless once, each in its turn.
	mu.Lock()
	sidebars := w.sidebars()
	mu.Unlock()
	for _, sb := range sidebars {
		mu.Lock()
		pages := sb.pagesToMeasure()
		mu.Unlock()
		for _, name := range append(pages, "") {
			mu.Lock()
			sb.measurePage(name)
			mu.Unlock()
			if name != "" {
				h = max(h, measure())
			}
		}
	}
	if limit := disp.WorkArea.Height - fitMargin; limit > 0 && h > limit {
		h, scroll = limit, true
	}
	mu.Lock()
	defer mu.Unlock()
	// The window is no lower than its minimum (SetMinimumSize).
	h = max(h, w.minH)
	// A sidebar that is the whole content scrolls its pages inside it, and the
	// sidebar's list stays in view: the dialog does not scroll as a whole,
	// unless a page is a viewport and so does not scroll itself.
	if sb := soleSidebar(w.root); sb != nil && scroll {
		scroll = !sb.scrollsPages()
	}
	return h, scroll
}

// sidebar is what a form asks of a Sidebar, which an app without one does not
// link. Its methods run under mu.
type sidebar interface {
	Control
	// pagesToMeasure returns the names of the pages but the one shown, and
	// measurePage has a measure show one, "" the one shown.
	pagesToMeasure() []string
	measurePage(name string)
	// scrollsPages reports whether each of its pages scrolls inside it.
	scrollsPages() bool
}

// sidebars returns the sidebars of the form's controls, hidden ones too.
// Under mu.
func (w *Form) sidebars() []sidebar {
	var out []sidebar
	seen := map[*core]bool{}
	var walk func(Control)
	walk = func(c Control) {
		if c == nil || seen[c.base()] {
			return
		}
		seen[c.base()] = true
		if sb, ok := c.(sidebar); ok {
			out = append(out, sb)
		}
		if h, ok := c.(interface{ children() []Control }); ok {
			for _, k := range h.children() {
				walk(k)
			}
		}
	}
	walk(w.root) // the header, tool strip and status strip hold no sidebars
	return out
}

// soleSidebar returns the sidebar that is the content of root: root itself, or
// the one thing but labels in a box (a dialog's title, subtitle and content).
// Under mu.
func soleSidebar(root Control) sidebar {
	if sb, ok := root.(sidebar); ok {
		return sb
	}
	b, ok := root.(*BoxWidget)
	if !ok {
		return nil
	}
	var found sidebar
	for _, it := range b.items {
		if _, ok := it.w.(*LabelWidget); ok {
			continue
		}
		sb, ok := it.w.(sidebar)
		if !ok || found != nil {
			return nil
		}
		found = sb
	}
	return found
}

func (h *HeaderBarWidget) children() []Control { return append(slices.Clone(h.start), h.end...) }
