package widget

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TagSelectWidget is a choice of several options shown as chips.
type TagSelectWidget struct {
	common[TagSelectWidget]
	opts     []Option
	on       []mirror[bool]
	onChange func()
	// ordered is SetOrdered's build, nil without it: reached from
	// SetOrdered alone, so an app that keeps option order does not link it.
	ordered func(*ui.Context) ui.Element
	picks   []int // the chosen options' indexes, in pick order, while ordered
}

func TagSelect(opts ...Option) *TagSelectWidget {
	g := &TagSelectWidget{opts: opts, on: make([]mirror[bool], len(opts))}
	g.init(g)
	return g
}

// Values returns the values of the chosen options, in option order, or in
// the order they were picked with SetOrdered.
func (g *TagSelectWidget) Values() []string {
	mu.Lock()
	defer mu.Unlock()
	var vs []string
	if g.ordered != nil {
		g.reorder()
		for _, i := range g.picks {
			vs = append(vs, g.opts[i].Value)
		}
		return vs
	}
	for i, o := range g.opts {
		if g.on[i].value {
			vs = append(vs, o.Value)
		}
	}
	return vs
}

// SetValues chooses the options of vs, in the order of vs with SetOrdered,
// dropping values that are no option's and repeats.
func (g *TagSelectWidget) SetValues(vs ...string) *TagSelectWidget {
	g.change(func() {
		for i, o := range g.opts {
			g.on[i].set(slices.Contains(vs, o.Value))
		}
		g.picks = g.picks[:0]
		for _, v := range vs {
			for i, o := range g.opts {
				if o.Value == v && !slices.Contains(g.picks, i) {
					g.picks = append(g.picks, i)
				}
			}
		}
	})
	return g
}

// SetOrdered makes Values return the chosen options in the order the user
// picked them, shown as chips in that order above the toggles.
func (g *TagSelectWidget) SetOrdered(on bool) *TagSelectWidget {
	g.change(func() {
		if !on {
			g.ordered = nil
			return
		}
		g.ordered = g.buildOrdered
	})
	return g
}

// reorder brings picks in step with the toggles, which a toggle's commit
// in a build without SetOrdered leaves behind: the picks still on keep
// their order, the other options on follow in option order. Under mu.
func (g *TagSelectWidget) reorder() {
	for i := range g.opts {
		g.repick(i)
	}
}

// repick keeps option i's place in picks in step with its toggle: turned
// on, it goes last; turned off, it goes. Under mu.
func (g *TagSelectWidget) repick(i int) {
	at := slices.Index(g.picks, i)
	switch on := g.on[i].value; {
	case on && at < 0:
		g.picks = append(g.picks, i)
	case !on && at >= 0:
		g.picks = slices.Delete(g.picks, at, at+1)
	}
}

// picked is toggled for toggle i while ordered, whose signal is s, with the
// pick under the same lock, so that a getter never sees one without the other.
func (g *TagSelectWidget) picked(i int, s *ui.Signal[bool]) func() {
	return func() {
		s.Set(g.turn(i, false))
	}
}

// turn turns option i on or off, as the user did, with its pick, and returns
// which: off alone for a chip's remove button, whose option a setter may have
// turned off since the chip showed.
func (g *TagSelectWidget) turn(i int, off bool) (on bool) {
	locked(func() {
		if on = !off && !g.on[i].value; on == g.on[i].value {
			return
		}
		g.on[i].set(on)
		g.repick(i)
		g.changed()
		if g.onChange != nil {
			Post(g.onChange)
		}
	})
	return on
}

// buildOrdered is build while ordered: the chosen options as chips, in
// pick order, each with a remove button as ui's TokenField's, above the
// toggles; no row of chips while none is chosen.
func (g *TagSelectWidget) buildOrdered(c *ui.Context) ui.Element {
	picks := read(&g.core, func() []int { g.reorder(); return slices.Clone(g.picks) })
	gap := func(n float32) func() float32 { return func() float32 { return c.Theme().Space(n) } }
	return ui.Column().Style(style.Gap(gap(1.5))).Children(func() {
		ui.Show(func() bool { return len(picks()) > 0 }, func() {
			ui.Row().Style(style.Wrap(true), style.Gap(gap(1))).Children(func() {
				ui.For(picks, func(i int) int { return i }, func(i int) { g.chip(c, i) })
			})
		})
		g.toggles(c, g.picked)
	})
}

// chip shows option i, chosen, with its remove button, which Tab passes by.
func (g *TagSelectWidget) chip(c *ui.Context, i int) {
	text := g.opts[i].Text
	ui.Row().Style(style.Dynamic(func() style.Attr {
		t := c.Theme()
		return style.Of(style.Align(style.Center), style.Gap(t.Space(1)), style.Padding(t.Space(0.25), 0), style.PaddingStart(t.Space(2)),
			style.PaddingEnd(t.Space(1)), style.Radius(t.Radius), style.Background(t.SurfacePressed))
	})).Children(func() {
		ui.Text(text).Style(style.SingleLine(true))
		ui.Box().Role(ui.RoleButton).Label(l10n.RemoveToken(text)).KeepFocus().OnClick(func() { g.turn(i, true) }).
			Style(style.Dynamic(func() style.Attr {
				t := c.Theme()
				return style.Of(style.Width(t.Space(3.5)), style.Height(t.Space(3.5)), style.Radius(t.Space(1)),
					style.Align(style.Center), style.Justify(style.Center), style.Hover(style.Background(t.Text.Alpha(0.12))))
			})).
			Children(func() { ui.Icon(closeIcon).Style(style.FontSize(func() float32 { return c.Theme().Space(2.5) })) })
	})
}

func (g *TagSelectWidget) OnChange(fn func()) *TagSelectWidget {
	g.change(func() { g.onChange = fn })
	return g
}

// remake makes the options anew as SetOrdered changes how they show.
func (g *TagSelectWidget) remake(c *ui.Context, place func()) {
	ui.DynamicOn(read(&g.core, func() bool { return g.ordered != nil }), func(bool) { place() })
}

func (g *TagSelectWidget) build(c *ui.Context) ui.Element {
	mu.Lock()
	ordered := g.ordered
	mu.Unlock()
	if ordered != nil {
		return ordered(c)
	}
	return g.toggles(c, func(i int, s *ui.Signal[bool]) func() { return toggled(&g.core, &g.on[i], s, &g.onChange) })
}

// toggles makes a toggle per option, each running what changed gives as the
// user turns it.
func (g *TagSelectWidget) toggles(c *ui.Context, changed func(i int, s *ui.Signal[bool]) func()) ui.Element {
	return ui.Row().Style(style.Wrap(true), style.Gap(func() float32 { return c.Theme().Space(1.5) })).Children(func() {
		for i, o := range g.opts {
			s := g.on[i].signal(&g.core, "on"+strconv.Itoa(i))
			ui.ToggleFace(s, o.Text).OnChange(changed(i, s)).Style(style.Dynamic(func() style.Attr { return style.Of(partHeight(c), checkedLook(c, s.Get())) }))
		}
	})
}
