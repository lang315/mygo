package widget

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// AccordionWidget is sections one above the other, each a header over its
// controls, as DevExpress's AccordionControl: one section is open at a
// time, a click on a header opens it, and a click on the open one closes
// it. A closed section's controls are not built. It is ui.Accordion
// underneath.
type AccordionWidget struct {
	common[AccordionWidget]
	sections []*accordionSection
	open     mirror[int]
	onChange func()
}

// accordionSection is a section of an accordion.
type accordionSection struct {
	title string
	body  *BoxWidget
}

// Accordion makes an accordion with no section, none open.
func Accordion() *AccordionWidget {
	a := &AccordionWidget{}
	a.open.set(-1)
	a.init(a)
	return a
}

// AddSection adds a section titled title, holding controls one above the
// other, as a VBox does: its radio buttons are one group.
func (a *AccordionWidget) AddSection(title string, controls ...Control) *AccordionWidget {
	s := &accordionSection{title: title, body: VBox(8).Add(controls...)}
	a.change(func() {
		a.sections = append(a.sections, s)
		adopt(&a.core, s.body)
	})
	return a
}

// Open returns the index of the open section, in the order added, or -1
// for none.
func (a *AccordionWidget) Open() int { mu.Lock(); defer mu.Unlock(); return a.open.value }

// SetOpen opens section i, closing the others, or closes them all for -1,
// without running OnChange. Any other index out of range is ignored.
func (a *AccordionWidget) SetOpen(i int) *AccordionWidget {
	a.change(func() {
		if i >= -1 && i < len(a.sections) {
			a.open.set(i)
		}
	})
	return a
}

// OnChange runs fn, on the event goroutine, after the user opened or
// closed a section. A setter does not run it.
func (a *AccordionWidget) OnChange(fn func()) *AccordionWidget {
	a.change(func() { a.onChange = fn })
	return a
}

func (a *AccordionWidget) build(c *ui.Context) ui.Element {
	v := a.open.signal(&a.core, "open")
	commit := edited(&a.core, &a.open, v, &a.onChange)
	sections := read(&a.core, func() []*accordionSection { return slices.Clone(a.sections) })
	return ui.Accordion(func() {
		ui.For(sections, func(s *accordionSection) *accordionSection { return s }, func(s *accordionSection) {
			mu.Lock()
			i := slices.Index(a.sections, s) // sections are only added: its index stays
			mu.Unlock()
			on := ui.NewSignal(v.Peek() == i)
			ui.Watch(v.Get, func(open, _ int) { on.Set(open == i) }) // one open: the others close
			ui.AccordionItem(s.title, on, func() { render(s.body, vertical, nil) }).OnChange(func() {
				if on.Peek() {
					v.Set(i)
				} else if v.Peek() == i {
					v.Set(-1)
				}
				commit()
			})
		})
	})
}

func (a *AccordionWidget) children() []Control {
	out := make([]Control, len(a.sections))
	for i, s := range a.sections {
		out[i] = s.body
	}
	return out
}
