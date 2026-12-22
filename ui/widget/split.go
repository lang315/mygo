package widget

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitContainerWidget shows two panes side by side, or one above the
// other, with a divider between them that the user drags, or moves with
// the arrows once it has the keyboard focus. It is ui.Split underneath.
type SplitContainerWidget struct {
	common[SplitContainerWidget]
	first, second Control
	stacked       bool
	inPercent     bool
	pos           mirror[float32]
	onMoved       func()
}

// SplitContainer makes a container showing first and second side by side,
// each half of the room, with a divider the user moves. Stacked puts first
// above second instead.
func SplitContainer(first, second Control) *SplitContainerWidget {
	s := &SplitContainerWidget{first: first, second: second, inPercent: true}
	s.pos.set(50)
	s.init(s)
	s.still = true
	s.setFills(true)
	adopt(&s.core, first)
	adopt(&s.core, second)
	return s
}

// Stacked puts the first pane above the second, the divider across.
func (s *SplitContainerWidget) Stacked() *SplitContainerWidget {
	s.change(func() { s.stacked = true })
	return s
}

// SetSplitterDistance makes the first pane d DIPs wide (high when stacked),
// the rest for the second. The divider keeps 40 DIPs from either edge; when
// the window leaves less room, the first pane gives way, and takes its size
// back when there is room again.
func (s *SplitContainerWidget) SetSplitterDistance(d float32) *SplitContainerWidget {
	s.change(func() { s.inPercent = false; s.pos.set(d) })
	return s
}

// SetSplitterPercent makes the first pane take p percent of the room, from
// 0 to 100: both panes then grow and shrink with the window, in proportion.
func (s *SplitContainerWidget) SetSplitterPercent(p float32) *SplitContainerWidget {
	s.change(func() { s.inPercent = true; s.pos.set(p) })
	return s
}

// SplitterDistance returns the first pane's size in DIPs, as the user left
// it; 0 while the container is set in percent.
func (s *SplitContainerWidget) SplitterDistance() float32 {
	mu.Lock()
	defer mu.Unlock()
	if s.inPercent {
		return 0
	}
	return s.pos.value
}

// SplitterPercent returns the share of the room the first pane takes, as
// the user left it; 0 while the container is set in DIPs.
func (s *SplitContainerWidget) SplitterPercent() float32 {
	mu.Lock()
	defer mu.Unlock()
	if !s.inPercent {
		return 0
	}
	return s.pos.value
}

// OnSplitterMoved runs fn, on the event goroutine, after the user moved
// the divider. A setter does not run it.
func (s *SplitContainerWidget) OnSplitterMoved(fn func()) *SplitContainerWidget {
	s.change(func() { s.onMoved = fn })
	return s
}

func (s *SplitContainerWidget) build(c *ui.Context) ui.Element {
	mu.Lock()
	stacked, percent := s.stacked, s.inPercent
	mu.Unlock()
	pos := s.pos.signal(&s.core, "pos")
	pane := func(w Control) func() {
		return func() {
			if w != nil {
				render(w, vertical, func() grow { return always })
			}
		}
	}
	split := ui.Split
	switch {
	case percent && stacked:
		split = ui.SplitVerticalPercent
	case percent:
		split = ui.SplitPercent
	case stacked:
		split = ui.SplitVertical
	}
	e := split(pos, pane(s.first), pane(s.second))
	e.OnChange(edited(&s.core, &s.pos, pos, &s.onMoved))
	return e.Style(style.Grow(1))
}

// remake makes the container anew as it is stacked, and as its divider goes by
// the other unit, which an element of ui's is made for.
func (s *SplitContainerWidget) remake(_ *ui.Context, place func()) {
	type kind struct{ stacked, percent bool }
	ui.DynamicOn(read(&s.core, func() kind { return kind{s.stacked, s.inPercent} }), func(kind) { place() })
}

func (s *SplitContainerWidget) children() []Control { return []Control{s.first, s.second} }
