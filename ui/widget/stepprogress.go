package widget

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The step bar's measures, in DIPs: the circle's diameter, the room between
// it and the title, and the thickness of the lines joining the circles.
const (
	stepDot      = 24
	stepTitleGap = 4
	stepLine     = 2
)

// StepProgressBarWidget shows the steps of a process as numbered circles
// joined by lines, each with its title, as DevExpress's StepProgressBar:
// the steps before the current one are done, with a check, and the current
// one is in the accent. The steps run from the start edge, or from the top
// after SetVertical(true).
type StepProgressBarWidget struct {
	common[StepProgressBarWidget]
	steps    []string
	step     int
	vertical bool
	made     int // counts SetSteps, which makes the steps anew
}

// StepProgressBar makes a bar of steps, titled steps, at the first.
func StepProgressBar(steps ...string) *StepProgressBarWidget {
	s := &StepProgressBarWidget{}
	s.init(s)
	s.setSteps(slices.Clone(steps))
	return s
}

// Step returns the index of the current step.
func (s *StepProgressBarWidget) Step() int { mu.Lock(); defer mu.Unlock(); return s.step }

// SetStep makes step i the current one, the steps before it done; an index
// out of range is the nearest step.
func (s *StepProgressBarWidget) SetStep(i int) *StepProgressBarWidget {
	s.change(func() { s.setStep(i) })
	return s
}

// SetSteps replaces the steps. The current step stays, or is the last where
// there are fewer steps now.
func (s *StepProgressBarWidget) SetSteps(steps ...string) *StepProgressBarWidget {
	steps = slices.Clone(steps)
	s.change(func() { s.setSteps(steps) })
	return s
}

// SetVertical stacks the steps from the top, each circle before its title.
func (s *StepProgressBarWidget) SetVertical(on bool) *StepProgressBarWidget {
	s.change(func() { s.vertical = on })
	return s
}

// setStep is SetStep's, under mu.
func (s *StepProgressBarWidget) setStep(i int) { s.step = max(0, min(i, len(s.steps)-1)) }

// setSteps sets the steps, which it owns. Under mu.
func (s *StepProgressBarWidget) setSteps(steps []string) {
	s.steps = steps
	s.made++
	s.setStep(s.step)
}

// stepShape is what makes the bar's elements: they are made anew as it
// changes.
type stepShape struct {
	made, step int
	vertical   bool
}

// remake makes the bar anew as its steps, its step or its direction change.
func (s *StepProgressBarWidget) remake(_ *ui.Context, place func()) {
	ui.DynamicOn(read(&s.core, func() stepShape { return stepShape{s.made, s.step, s.vertical} }), func(stepShape) { place() })
}

func (s *StepProgressBarWidget) build(c *ui.Context) ui.Element {
	mu.Lock()
	steps, step, vertical := s.steps, s.step, s.vertical
	mu.Unlock()
	var bar ui.Element
	if vertical {
		bar = ui.Column()
	} else {
		bar = ui.Row().Style(style.Align(style.Start))
	}
	return bar.Children(func() {
		for i, title := range steps {
			buildStep(c, i, len(steps), step, vertical, title)
		}
	})
}

// buildStep makes step i of n, the current one being step: its circle and
// its title, over the halves of the lines to the steps beside it.
func buildStep(c *ui.Context, i, n, step int, vertical bool, title string) {
	var cell ui.Element
	if vertical {
		// The room under the title carries the line down to the next circle.
		cell = ui.Row().Style(style.Align(style.Center), style.Gap(stepTitleGap),
			style.PaddingBottom(func() float32 { return c.Theme().Space(4) }))
	} else {
		cell = ui.Column().Style(style.Align(style.Center), style.Gap(stepTitleGap), style.Grow(1), style.Basis(0),
			style.PaddingX(func() float32 { return c.Theme().Space(1) }))
	}
	cell.Draw(func(p *ui.Painter, r ui.Rect) { drawStepEdges(c, p, r, i, n, step, vertical) })
	if i == step {
		cell.Current(ui.CurrentStep)
	}
	cell.Children(func() {
		dot := ui.Row().Style(style.Width(stepDot), style.Height(stepDot), style.Radius(stepDot/2), style.NoShrink(true),
			style.Align(style.Center), style.Justify(style.Center))
		switch {
		case i < step:
			dot.Style(style.Background(style.Palette.Accent)).Draw(func(p *ui.Painter, r ui.Rect) { drawStepCheck(c, p, r) })
		case i == step:
			dot.Style(style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText))
		default:
			dot.Style(style.Background(style.Palette.Background), style.BorderWidth(stepLine),
				style.BorderColor(style.Palette.Border), style.TextColor(style.Palette.TextMuted))
		}
		dot.Children(func() {
			if i >= step {
				ui.Text(strconv.Itoa(i+1)).Style(style.SingleLine(true), style.FontWeight(600))
			}
		})
		text := ui.Text(title)
		switch {
		case i == step:
			text.Style(style.TextColor(style.Palette.Text), style.FontWeight(600))
		case i > step:
			text.Style(style.TextColor(style.Palette.TextMuted))
		}
		if !vertical {
			text.Style(style.TextAlign(style.Center))
		}
	})
}

// drawStepEdges draws, behind the circle of step i of n in its cell r, the
// halves of the lines to the steps before and after it, in the accent where
// the step they lead to is done or current.
func drawStepEdges(c *ui.Context, p *ui.Painter, r ui.Rect, i, n, step int, vertical bool) {
	t := c.Theme()
	done, ahead := t.Resolve(t.Accent), t.Resolve(t.Border)
	before, after := ahead, ahead
	if i <= step {
		before = done
	}
	if i+1 <= step {
		after = done
	}
	rtl := c.Direction() == ui.RightToLeft
	if vertical {
		x := r.X + stepDot/2
		if rtl {
			x = r.X + r.W - stepDot/2
		}
		mid := r.Y + (r.H-t.Space(4))/2 // the circle is centered on the title, above the room under it
		if i > 0 {
			p.Line(x, r.Y, x, mid, stepLine, before)
		}
		if i < n-1 {
			p.Line(x, mid, x, r.Y+r.H, stepLine, after)
		}
		return
	}
	y, mid := r.Y+stepDot/2, r.X+r.W/2
	start, end := r.X, r.X+r.W
	if rtl {
		start, end = end, start
	}
	if i > 0 {
		p.Line(start, y, mid, y, stepLine, before)
	}
	if i < n-1 {
		p.Line(mid, y, end, y, stepLine, after)
	}
}

// drawStepCheck draws a check in the circle r of a done step.
func drawStepCheck(c *ui.Context, p *ui.Painter, r ui.Rect) {
	t := c.Theme()
	u := r.W / 24
	pts := [3][2]float32{
		{r.X + 7*u, r.Y + 12.5*u},
		{r.X + 10.5*u, r.Y + 16*u},
		{r.X + 17*u, r.Y + 8.5*u},
	}
	p.StrokePolyline(pts[:], 2*u, t.Resolve(t.AccentText))
}
