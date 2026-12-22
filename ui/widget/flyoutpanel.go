package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FlyoutEdge is the edge of its owner a FlyoutPanel slides in from.
type FlyoutEdge uint8

// The edges: FlyoutRight, the default, is the end, the left right to left;
// FlyoutLeft is the start, the right right to left.
const (
	FlyoutRight FlyoutEdge = iota
	FlyoutLeft
	FlyoutTop
	FlyoutBottom
)

// FlyoutPanelWidget draws a control, its owner, and slides a panel of
// other controls in over it from an edge, as DevExpress's FlyoutPanel. While
// the panel shows, the owner still draws but takes no pointer; Escape, and a
// click outside the panel unless SetCloseOnOutsideClick(false), close it.
// The focus goes into the panel as it shows, and back where it was as it
// goes.
type FlyoutPanelWidget struct {
	common[FlyoutPanelWidget]
	owner, content Control
	edge           FlyoutEdge
	keepOpen       bool // SetCloseOnOutsideClick(false)
	open           mirror[bool]
	shows          int // ShowPopup's calls, each giving the panel the focus
	onClosed       func()
}

// FlyoutPanel makes a closed flyout panel placed where owner would be,
// drawing owner, whose panel holds content.
func FlyoutPanel(owner, content Control) *FlyoutPanelWidget {
	f := &FlyoutPanelWidget{owner: owner, content: content}
	f.init(f)
	// It stretches as its owner does. shortcut: content that stretches counts
	// too, as the fork's adopt did not; split the holders if that matters.
	f.fillsAsHeld, f.viewsAsHeld, f.still = true, true, true
	adopt(&f.core, owner)
	adopt(&f.core, content)
	return f
}

// ShowPopup slides the panel in, in ui's motion, at once while the desktop
// asks for less motion. HidePopup slides it out. Neither runs OnClosed, as a
// setter runs no handler.
func (f *FlyoutPanelWidget) ShowPopup() *FlyoutPanelWidget {
	f.change(func() { f.open.set(true); f.shows++ })
	return f
}

func (f *FlyoutPanelWidget) HidePopup() *FlyoutPanelWidget {
	f.change(func() { f.open.set(false) })
	return f
}

// SetEdge sets the edge the panel comes from, FlyoutRight unless set.
func (f *FlyoutPanelWidget) SetEdge(e FlyoutEdge) *FlyoutPanelWidget {
	f.change(func() { f.edge = e })
	return f
}

// SetCloseOnOutsideClick sets whether a click outside the panel closes it,
// as it does unless set. The owner takes no click while the panel shows
// either way.
func (f *FlyoutPanelWidget) SetCloseOnOutsideClick(on bool) *FlyoutPanelWidget {
	f.change(func() { f.keepOpen = !on })
	return f
}

// IsOpen reports whether the panel shows, or slides in.
func (f *FlyoutPanelWidget) IsOpen() bool { mu.Lock(); defer mu.Unlock(); return f.open.value }

// OnClosed runs fn, on the event goroutine, after the user closed the
// panel: with Escape or a click outside it.
func (f *FlyoutPanelWidget) OnClosed(fn func()) *FlyoutPanelWidget {
	f.change(func() { f.onClosed = fn })
	return f
}

func (f *FlyoutPanelWidget) build(c *ui.Context) ui.Element {
	open, user := f.open.signalUser(&f.core, "open")
	// 1 in, 0 out of the owner's box; reduced motion jumps. Closing, the panel
	// goes at 1% out: the spring's last quarter second would hold the owner's
	// pointer and focus for a pixel.
	in := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 1
		}
		return 0
	}, ui.Smooth)
	var owner, panel ui.Element
	var back *ui.FocusPlace // where the focus was in the owner as the panel opened
	had := false
	ui.Watch(open.Get, func(on, _ bool) {
		if on {
			back = owner.FocusPlace()
			had = back.Take()
		} else if had && panel.FocusWithin() {
			back.In(owner).Focus()
		}
		var fn func()
		locked(func() {
			if user() && f.open.commit(&f.core, open) && !on {
				fn = f.onClosed
			}
		})
		if fn != nil {
			Post(fn)
		}
	})
	ownerHidden := read(f.owner.base(), f.owner.base().isHidden)
	// The panel takes the focus at each ShowPopup, and as it opens, once the
	// flyout shows: AutoFocus alone gives it the focus once, as it first
	// appears, and not to one opened while the flyout was hidden.
	type showing struct {
		shows        int
		open, hidden bool
	}
	pending := false
	ui.Watch(read(&f.core, func() showing { return showing{f.shows, f.open.value, f.isHidden()} }), func(now, was showing) {
		if now.open && (now.shows != was.shows || !was.open) {
			pending = true
		}
		if pending && now.open && !now.hidden {
			pending = false
			panel.AutoFocus() // in the frame after: the panel made anew has its own
		}
	})
	edge := read(&f.core, func() FlyoutEdge { return f.edge })
	keepOpen := read(&f.core, func() bool { return f.keepOpen })
	ob := f.owner.base()
	fp := f.follow(c)
	// The box is placed as the owner alone would be, and as wide or high as
	// it sets: stretched across, it would show the panel past the owner.
	box := ui.Column().Style(style.Dynamic(read(ob, func() style.Attr {
		a := ob.place.attrs(fp.d)
		if ob.fills {
			a = append(a, style.Grow(1)) // as a viewport grows itself in its build
		}
		if ob.style.set&pWidth != 0 {
			a = append(a, style.Width(style.Px(ob.style.width)))
		}
		if ob.style.set&pHeight != 0 {
			a = append(a, style.Height(style.Px(ob.style.height)))
		}
		return style.Of(a...)
	})))
	return box.Children(func() {
		// The panel first in the order, as the fork's: Tab goes from it to the
		// owner under it, then on after the flyout. It paints over the owner.
		ui.Show(func() bool { return !ownerHidden() && (open.Get() || in.Get() >= 0.01) }, func() {
			// Over the owner's box, clipping the panel on its way; it takes the
			// pointer from the owner.
			ui.Box().Style(style.Position(style.Absolute), style.Insets(0), style.Overflow(style.Clip), style.ZIndex(1)).OnPress(func(bool) {}).Children(func() {
				panel = ui.Column().Role(ui.RoleGroup)
				comboPanel(c, panel)
				panel.Style(style.Position(style.Absolute), style.Overflow(style.Clip), style.Dynamic(func() style.Attr {
					t := c.Theme()
					out, x, y := (1-in.Get())*100, float32(0), float32(0)
					var at style.Attr
					switch edge() {
					case FlyoutLeft:
						at, x = style.Of(style.Top(0), style.Bottom(0), style.InsetStart(0)), -out
					case FlyoutTop:
						at, y = style.Of(style.Top(0), style.InsetStart(0), style.InsetEnd(0)), -out
					case FlyoutBottom:
						at, y = style.Of(style.Bottom(0), style.InsetStart(0), style.InsetEnd(0)), out
					default:
						at, x = style.Of(style.Top(0), style.Bottom(0), style.InsetEnd(0)), out
					}
					if c.Direction() == ui.RightToLeft {
						x = -x
					}
					return style.Of(at, style.MarginTop(0), style.Radius(0), style.Padding(t.Space(3)), style.Gap(t.Space(2)),
						style.TranslatePercent(x, y))
				}))
				// The panel holds the focus it is given as it shows, Tab going on
				// into the content.
				panel.Focusable().AutoFocus()
				panel.OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) })
				panel.OnPressOutside(func() {
					if !keepOpen() {
						open.Set(false)
					}
				})
				panel.Children(func() { render(f.content, vertical, nil) })
			})
		})
		// The owner fills the box, as high as the flyout or the owner sets.
		renderCell(f.owner, vertical, func() grow { return always }, func(e ui.Element) { owner = e })
	})
}

func (f *FlyoutPanelWidget) children() []Control { return []Control{f.owner, f.content} }
