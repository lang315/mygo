package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProgressPanelWidget shows that something is busy: a spinner beside a
// caption, in bold, and a description under it, as DevExpress's
// ProgressPanel. Assistive technology reads it as a status.
type ProgressPanelWidget struct {
	common[ProgressPanelWidget]
	caption, description string
}

// ProgressPanel makes a progress panel showing caption.
func ProgressPanel(caption string) *ProgressPanelWidget {
	p := &ProgressPanelWidget{caption: caption}
	p.init(p)
	p.still = true
	return p
}

// SetCaption sets the bold text beside the spinner.
func (p *ProgressPanelWidget) SetCaption(s string) *ProgressPanelWidget {
	p.change(func() { p.caption = s })
	return p
}

// SetDescription sets the text under the caption; "" shows none.
func (p *ProgressPanelWidget) SetDescription(s string) *ProgressPanelWidget {
	p.change(func() { p.description = s })
	return p
}

func (p *ProgressPanelWidget) build(c *ui.Context) ui.Element {
	return progressPanel(c, read(&p.core, func() string { return p.caption }), read(&p.core, func() string { return p.description }))
}

// progressPanel makes what a ProgressPanel and a form's wait show.
func progressPanel(c *ui.Context, caption, description func() string) ui.Element {
	// A status: screen readers read its texts out as they change.
	return ui.Row().Role(ui.RoleStatus).Style(style.Align(style.Center), style.Gap(func() float32 { return c.Theme().Space(3) })).
		Children(func() {
			ui.Spinner()
			ui.Column().Style(style.Gap(func() float32 { return c.Theme().Space(0.5) })).Children(func() {
				ui.Text(caption).Style(style.FontWeight(style.Bold))
				ui.Show(func() bool { return description() != "" }, func() {
					ui.Text(description).Style(style.TextColor(style.Palette.TextMuted))
				})
			})
		})
}

// waitHook has the view of the form w, being made, show its wait over the
// content, while it waits. The first ShowWait sets it, under mu, so that an app
// showing none links none of it.
var waitHook func(c *ui.Context, w *Form)

// ShowWait shows a progress panel of caption and description centred over
// the form's content, which it dims, as DevExpress's
// SplashScreenManager.ShowWaitForm: clicks and keys do not reach the content
// until CloseWait. Called again, it changes the panel's text. It is safe
// from any goroutine; a form not shown yet waits once it shows.
func (w *Form) ShowWait(caption, description string) {
	w.change(func() {
		if waitHook == nil {
			waitHook = buildWait
			stateChanged()
		}
		w.wait = &waitText{caption, description}
	})
}

// CloseWait takes away what ShowWait shows; without one it does nothing. It
// is safe from any goroutine.
func (w *Form) CloseWait() {
	w.change(func() { w.wait = nil })
}

// waitText is what a form's wait shows.
type waitText struct{ caption, description string }

// buildWait is waitHook: a full-window backdrop, modal so that the content
// behind it takes no input, centring the panel.
func buildWait(c *ui.Context, w *Form) {
	var last waitText // what the panel showed goes on showing as it goes
	text := func(get func(waitText) string) func() string {
		return read(&w.core, func() string {
			if w.wait != nil {
				last = *w.wait
			}
			return get(last)
		})
	}
	ui.Show(read(&w.core, func() bool { return w.wait != nil }), func() {
		ui.Overlay(func() {
			ui.Box().Modal().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0),
				style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Center), style.Background(style.RGBA(0, 0, 0, 0.3))).Children(func() {
				ui.Box().Style(style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
					style.Shadow(style.BoxShadow{Y: 10, Blur: 30, Color: style.RGBA(0, 0, 0, 0.3)}), style.Dynamic(func() style.Attr {
						t := c.Theme()
						return style.Of(style.Padding(t.Space(5)), style.Radius(t.Radius+2))
					})).Children(func() {
					progressPanel(c, text(func(t waitText) string { return t.caption }), text(func(t waitText) string { return t.description }))
				})
			})
		})
	})
}
