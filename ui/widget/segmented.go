package widget

import "github.com/egoist/mygo/ui"

// SegmentedWidget is one choice among a row of joined buttons, as a switch
// between views: a click chooses a segment, as do the arrows while it has
// the keyboard focus. It is ui.Segmented underneath; DevExpress builds it
// from CheckButtons of one GroupIndex.
type SegmentedWidget struct {
	common[SegmentedWidget]
	labels   []string
	fill     bool
	value    mirror[int]
	onChange func()
}

// Segmented makes a segmented control showing labels, the first chosen.
func Segmented(labels ...string) *SegmentedWidget {
	s := &SegmentedWidget{labels: labels}
	s.init(s)
	s.control = true // as high as a Button
	return s
}

// Selected returns the index of the segment chosen. A Segmented always has
// one choice, as ui.Segmented does.
func (s *SegmentedWidget) Selected() int { mu.Lock(); defer mu.Unlock(); return s.value.value }

// SetSelected chooses segment i, without running OnChange. An index out of
// range, -1 included, is ignored.
func (s *SegmentedWidget) SetSelected(i int) *SegmentedWidget {
	s.change(func() {
		if i >= 0 && i < len(s.labels) {
			s.value.set(i)
		}
	})
	return s
}

// SetFillWidth makes the control as wide as the box that holds it, its
// segments sharing the width equally.
func (s *SegmentedWidget) SetFillWidth(on bool) *SegmentedWidget {
	s.change(func() { s.fill = on })
	return s
}

// OnChange runs fn, on the event goroutine, after the user chose a
// segment. A setter does not run it.
func (s *SegmentedWidget) OnChange(fn func()) *SegmentedWidget {
	s.change(func() { s.onChange = fn })
	return s
}

// remake makes the segments anew as SetFillWidth changes them, which ui's
// takes once.
func (s *SegmentedWidget) remake(_ *ui.Context, place func()) {
	ui.DynamicOn(read(&s.core, func() bool { return s.fill }), func(bool) { place() })
}

func (s *SegmentedWidget) build(c *ui.Context) ui.Element {
	v := s.value.signal(&s.core, "value")
	mu.Lock()
	labels, fill := s.labels, s.fill
	mu.Unlock()
	e := ui.Segmented(v, labels...)
	if fill {
		e.FillEqually()
	}
	press := pressed(c) // a press on the segment the window showed chosen, which a setter moved
	for i := range labels {
		e.Choice(i).OnPress(press)
	}
	s.takesFocusAt(e.Element, func() ui.Element { return e.Choice(v.Peek()) }) // Focus goes to the segment chosen
	// A setter's choice takes the focus from the segment that had it, as a
	// TabControl's does: the arrows go on from it.
	ui.Watch(v.Get, func(i, _ int) {
		for j := range labels {
			if j != i && e.Choice(j).Focused() {
				e.Choice(i).Focus()
				return
			}
		}
	})
	return e.OnChange(edited(&s.core, &s.value, v, &s.onChange))
}
