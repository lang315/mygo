package widget

import (
	"strconv"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toast is a short message a Form shows near the bottom of its window for a
// few seconds (ShowToast), as the outcome of what the user just did.
type Toast struct {
	// ID names the toast: showing one with the ID of a toast showing
	// changes that toast. ShowToast makes one up when it is empty.
	ID string
	// Status colors the toast and picks its icon; StatusNone is neutral.
	// StatusWarning and StatusDanger are announced as alerts.
	Status Status
	// Title, in semibold, and Message, which wraps.
	Title, Message string
	// Timeout: 4 seconds when zero (8 with an Action), until closed when
	// negative. The time stops while the pointer rests on the toasts, or
	// the window is not active.
	Timeout time.Duration
	// Action labels a button that runs OnAction and closes the toast.
	Action   string
	OnAction func()
	// OnClose runs when the toast closes, for any reason.
	OnClose func()
}

// toastOp is a ShowToast of t, or a CloseToast of t.ID when close, that the
// form's next frame hands to ui.
type toastOp struct {
	t     Toast
	close bool
}

// toastHook has the view of the form w, being made in the window of c, show the
// form's toasts: it hands ui the queue as it fills, and gives the toasts the
// look of the package. The first ShowToast sets it, under mu, so that an app
// showing none links none of it.
var toastHook func(c *ui.Context, w *Form)

// lastToast numbers the toasts of made-up IDs.
var lastToast atomic.Uint64

// ShowToast shows t in the form's window, the newest of three at most, and
// returns its ID. It is safe from any goroutine; a form not shown yet shows
// it once it shows.
func (w *Form) ShowToast(t Toast) string {
	if t.ID == "" {
		t.ID = "widget-toast-" + strconv.FormatUint(lastToast.Add(1), 10)
	}
	w.change(func() {
		if toastHook == nil {
			toastHook = buildToasts
			stateChanged() // the toasts of ui code get the look in every form
		}
		w.toasts = queueToast(w.toasts, t)
	})
	return t.ID
}

// queueToast queues t, in the place of a ShowToast of its ID queued since
// the last CloseToast that closes it. Under mu.
func queueToast(ops []toastOp, t Toast) []toastOp {
	for i := len(ops) - 1; i >= 0; i-- {
		if op := &ops[i]; op.close && (op.t.ID == "" || op.t.ID == t.ID) {
			break
		} else if !op.close && op.t.ID == t.ID {
			op.t = t
			return ops
		}
	}
	return append(ops, toastOp{t: t})
}

// CloseToast closes the toast of that ID; "" closes them all.
func (w *Form) CloseToast(id string) {
	w.change(func() {
		if toastHook != nil { // else no ShowToast ran: there is none to close
			w.toasts = append(w.toasts, toastOp{t: Toast{ID: id}, close: true})
		}
	})
}

// postedToast returns fn run on the event goroutine, nil for nil, as the
// handlers of the controls are.
func postedToast(fn func()) func() {
	if fn == nil {
		return nil
	}
	return func() { Post(fn) }
}

// buildToasts is toastHook.
func buildToasts(c *ui.Context, w *Form) {
	toasts := map[ui.Element]bool{}
	ui.ToastViewportBase(func(viewport ui.Element) {
		// Across the window, at its bottom: only the toasts take the pointer, which
		// stops their time.
		viewport.HitTest(func(x, y float32, _ ui.Rect) bool {
			for e := range toasts {
				if b := e.Bounds(); x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H {
					return true
				}
			}
			return false
		}).Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Align(style.Center), style.Bottom(func() float32 { return c.Theme().Space(6) }),
			style.Gap(func() float32 { return c.Theme().Space(2) }))
	}, func(t ui.ToastParts) {
		toasts[t.Root] = true
		ui.OnCleanup(func() { delete(toasts, t.Root) })
		buildToast(c, t)
	})
	ui.Watch(w.follow(c).ver.Get, func(int, int) {
		mu.Lock()
		ops := w.toasts
		w.toasts = nil
		mu.Unlock()
		for _, op := range ops {
			if op.close {
				c.CloseToast(op.t.ID)
				continue
			}
			t := op.t
			timeout := t.Timeout
			if timeout == 0 && t.Action != "" {
				timeout = 8 * time.Second
			}
			c.AddToast(ui.Toast{ID: t.ID, Title: t.Title, Description: t.Message, Type: t.Status.String(),
				Timeout: timeout, Action: t.Action, OnAction: postedToast(t.OnAction), OnClose: postedToast(t.OnClose)})
		}
	})
}

// statusNamed returns the status whose String is s, StatusNone for another, as
// the Type of a toast of ui code may be.
func statusNamed(s string) Status {
	for st := StatusNone; st <= StatusDanger; st++ {
		if st.String() == s {
			return st
		}
	}
	return StatusNone
}

// buildToast fills t, narrower than the window: the icon of its status, its
// title and message, its action and a close button, on the status's fill over
// Surface, opaque. A toast of ui code, of no Status, is neutral.
func buildToast(c *ui.Context, t ui.ToastParts) {
	s, skin := statusNamed(t.Type), windowOf(c).skin
	t.Root.Label("") // the title in it says it
	if s.alert() {
		t.Root.Role(ui.RoleAlert)
	}
	t.Root.Style(style.Direction(style.Horizontal), style.Opacity(t.Fade()), style.Dynamic(func() style.Attr {
		skin.Get()
		th := c.Theme()
		fill, _, _, _ := statusColors(c, s)
		width := c.Size().Get().Width
		return style.Of(style.MaxWidth(min(400, width-2*th.Space(4))), style.Background(fill.Over(th.Surface)))
	}), style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.25)}))
	statusFace(c, t.Root, func() Status { return s }, func() string { return t.Title }, func() string { return t.Description })
	button := func(b ui.Element, attrs func(th *ui.Theme, text style.Color) style.Attr) ui.Element {
		return b.Style(style.NoShrink(true), style.Dynamic(func() style.Attr {
			skin.Get()
			_, text, _, _ := statusColors(c, s)
			return style.Of(style.Radius(c.Theme().Radius), style.Hover(style.Background(text.Alpha(0.12))), attrs(c.Theme(), text))
		}))
	}
	if t.Action != "" {
		button(t.ActionButton(), func(th *ui.Theme, text style.Color) style.Attr {
			return style.Of(style.Padding(th.Space(1), th.Space(2.5)), style.BorderWidth(1), style.BorderColor(text.Alpha(0.4)), style.FontWeight(style.Semibold))
		}).Children(func() { ui.Text(t.Action) })
	}
	button(t.CloseButton(), func(th *ui.Theme, _ style.Color) style.Attr { return style.Padding(th.Space(1)) }).Label(l10n.Close()).
		Children(func() {
			ui.Icon(closeIcon).Style(style.FontSize(func() float32 { return 16 * c.Preferences().TextScale }))
		})
}
