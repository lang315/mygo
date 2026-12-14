//go:build widget_unported

package widget

import (
	"math"
	"slices"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// Form is a top-level window showing a widget. Make it with NewForm,
// set it up, then Show it.
type Form struct {
	id            int // its views' id, for focus tracking
	keep          keeper
	title         string
	width, height int
	resizable     bool
	hideDisabled  bool // SetHideDisabledButtons
	minW, minH    int  // SetMinimumSize
	maximized     bool
	icon          []byte
	root          Control
	header        *HeaderBarWidget
	qatRibbon     *RibbonWidget // the ribbon whose Quick Access Toolbar the header bar draws (ribbon_qat.go)
	onClose       func() bool
	menu          []MenuItem
	strip         *MenuStrip
	status        *StatusStripWidget
	tools         *ToolStripWidget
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
	focusOut      chan struct{} // closed once the last OnFocusOut its view posted ran
	shortcuts     []formShortcut
	accept        *ButtonWidget  // Enter clicks it
	cancel        *ButtonWidget  // Escape clicks it
	fit           bool           // a dialog of height 0: Show measures its content
	fitScroll     bool           // the content is higher than the screen: it scrolls
	refit         int            // SetSize(width, 0) on a shown form: the width to fit the height at, on the next frame
	sizes         uint64         // SetSize calls so far: a refit measured before a later one does not resize
	tester        *Tester        // TestForm's: a refit resizes its viewport
	mnemonics     []mnemonic     // the Alt keys the last build asked for
	barKeys       []barKey       // the Alt keys of the menu bars the last build drew, before the controls'
	menuBar       *MenuBarWidget // the first menu bar the last build drew, which F10 takes the keyboard to
	modeBar       *MenuBarWidget // the menu bar in its keyboard mode, nil for none
	built         []builtEl      // the controls the build made, in order (a Label's mnemonic finds the next)
	announce      string         // a validation message for the next build to announce
	toasts        []toastOp      // ShowToast and CloseToast since the last frame, for it to hand to ui
	wait          *waitText      // ShowWait's, nil when not waiting
	onShown       func()         // SplashScreen.CloseWhenShown's: run once, when the window next shows

	// titleTabs is SetTitleTabs's: the header bar draws its tabs (tabform.go).
	titleTabs *TabControlWidget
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
	return &Form{id: newID(), title: title, width: width, height: height, resizable: true, deletable: true}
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
	w.keep.shown()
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

// leaveFocus posts the OnFocusOut of the control that had the keyboard
// focus when the form closed, as GTK and WinForms tell it, and forgets the
// focus of every control so a show again reports no stale focus-out. A
// control that left the tree while focused (its box hidden, its page
// switched) is not the one that had it last. Called under mu.
func (w *Form) leaveFocus() {
	for _, p := range w.keep.widgets {
		c := p.Value()
		if c == nil || c.focusIn != w.id {
			continue
		}
		c.focusIn = noView
		if c.onFocusOut != nil && w.keep.built[c.id] {
			w.postFocusOut(c.onFocusOut)
		}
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

func (w *Form) view(c *ui.Context) {
	mu.Lock()
	defer mu.Unlock()
	viewing.Store(true)
	defer viewing.Store(false)
	axis, building, buildingForm = vertical, w.id, w
	defer func() { buildingForm = nil }()
	w.keep.begin()
	w.barKeys, w.menuBar = w.barKeys[:0], nil
	formAccept = w.acceptClick()
	defer func() { formAccept = nil }()
	ui.Column(c).Fill().Children(func() {
		if w.header != nil {
			render(c, w.header)
		}
		if w.tools != nil {
			render(c, w.tools)
		}
		if w.root != nil && w.fitScroll {
			// Vertical only: the content keeps the window's width, so its labels
			// wrap there, as when it fits. (Content wider than the window is cut
			// at its edge, as it is when it fits.)
			ui.Scroll(c).Grow(1).Children(func() {
				axis = vertical
				render(c, w.root)
			})
		} else if w.root != nil {
			render(c, w.root).Grow(1)
		} else if w.status != nil {
			ui.Spacer(c) // keeps the status strip at the bottom of a form with no content
		}
		if w.status != nil {
			render(c, w.status)
		}
	})
	if formQATEnd != nil { // the header bar's Quick Access Toolbar, of a ribbon gone (ribbon_qat.go)
		formQATEnd(c, w)
	}
	if toastHook != nil { // before formKeys: Escape in a toast closes it
		toastHook(c, w)
	}
	if waitHook != nil { // after the toasts: the wait is above them
		waitHook(c, w)
	}
	w.formKeys(c)
	if w.announce != "" && !c.Measuring() { // a measure leaves it to the real frame
		c.Announce(w.announce)
		w.announce = ""
	}
	w.keep.end(c)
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
	bar, t := c.TitleBar(), c.Theme()
	// The start and end items each take an equal share of what the title
	// leaves, the side with the smaller inset starting from the difference:
	// so the title is centred on the window, not on what the buttons and
	// items leave. Items wider than their share push the title aside instead.
	lead, trail := max(bar.Right-bar.Left, 0), max(bar.Left-bar.Right, 0)
	if c.Direction() == ui.RightToLeft { // the start items are on the right
		lead, trail = trail, lead
	}
	// A minimum, not a fixed height: a subtitle or a child taller than the bar
	// makes it grow. The row centers its items (Row's default).
	row := ui.Row(c).MinHeight(max(bar.Height, 32)).Padding(0, bar.Right+t.Space(2), 0, bar.Left+t.Space(2)).
		Gap(t.Space(2)).DragWindow()
	if tk, _ := skinOf(c); tk != nil {
		row.Background(tk.Chrome)
	}
	return row.Children(func() {
		outer := axis
		axis = horizontal
		defer func() { axis = outer }()
		if headerTabs != nil && h.win.titleTabs != nil { // tabs in place of the title (tabform.go)
			headerTabs(c, h, row)
			return
		}
		ui.Row(c).Grow(1).Basis(lead).Gap(t.Space(2)).Children(func() {
			for _, w := range h.start {
				render(c, w)
			}
			if headerQAT != nil { // a ribbon's Quick Access Toolbar (ribbon_qat.go)
				headerQAT(c, h)
			}
		})
		// Padding here, not on the row: only the title and subtitle grow the
		// bar by it. One line each, so a long title or subtitle cannot grow the bar
		// (a measure has no title bar, so a wrapped bar would cut a fitted window).
		ui.Column(c).AlignItems(ui.Center).PaddingY(t.Space(1)).Children(func() {
			ui.Text(c, h.win.title).Bold().MaxLines(1)
			if h.subtitle != "" {
				ui.Text(c, h.subtitle).TextColor(t.TextMuted).MaxLines(1)
			}
		})
		ui.Row(c).Grow(1).Basis(trail).Gap(t.Space(2)).Justify(ui.End).Children(func() {
			for i := len(h.end) - 1; i >= 0; i-- {
				render(c, h.end[i])
			}
		})
	})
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

// sidebars returns the sidebars of the form's controls, hidden ones too.
// Under mu.
func (w *Form) sidebars() []*SidebarWidget {
	var out []*SidebarWidget
	seen := map[*core]bool{}
	var walk func(Control)
	walk = func(c Control) {
		if c == nil || seen[c.base()] {
			return
		}
		seen[c.base()] = true
		if sb, ok := c.(*SidebarWidget); ok {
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
func soleSidebar(root Control) *SidebarWidget {
	switch r := root.(type) {
	case *SidebarWidget:
		return r
	case *BoxWidget:
		var found *SidebarWidget
		for _, it := range r.items {
			switch w := it.w.(type) {
			case *LabelWidget:
			case *SidebarWidget:
				if found != nil {
					return nil
				}
				found = w
			default:
				return nil
			}
		}
		return found
	}
	return nil
}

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
		return int(math.Ceil(float64(ui.View(w.view).MeasureHeight(float32(width), float32(disp.ScaleFactor)))))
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
		for _, name := range pages {
			mu.Lock()
			sb.measureAs = name
			mu.Unlock()
			h = max(h, measure())
		}
		mu.Lock()
		sb.measureAs = ""
		mu.Unlock()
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
		scroll = false
		for _, p := range sb.pages {
			scroll = scroll || isViewport(p)
		}
	}
	return h, scroll
}
func (h *HeaderBarWidget) children() []Control { return append(slices.Clone(h.start), h.end...) }
