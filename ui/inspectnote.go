package ui

// InspectorField is a line of a note an element leaves for the inspector:
// a Name and its Value, or, when Value is empty, a heading. A Struck line is
// drawn struck through and dim: a value that something else took the place
// of, as the browsers' Computed view shows the rules that lost.
type InspectorField struct {
	Name, Value string
	Struck      bool
}

// InspectorState is the state of the element that left a note, as the
// inspector shows it: the states the inspector forces on it included.
type InspectorState struct {
	Hovered, Pressed, Focused, Disabled bool
}

// inspNote is what an element left for the inspector (InspectNote), until
// the element goes (engine.retire).
type inspNote struct {
	title  string
	fields func(InspectorState) []InspectorField
}

// Inspecting reports whether the window may be inspected: its developer
// tools are on, or it is a Tester's, which Tester.Inspect inspects. Code
// that describes its elements for the inspector (InspectNote) does it only
// then. For developer tools; false, a constant, when the program is built
// with mygo_noinspector, which leaves out what follows it.
func (c *Context) Inspecting() bool { return inspectorBuilt && c.e.inspectable() }

// InspectNote leaves a note for the inspector: its Widget tab shows title
// and the fields fn returns for this element, or for the elements inside
// it, when one of them is chosen, and lets the user force the hover,
// pressed and focus states on the element. The Widgets tab lists the
// elements that left one, by title, as the tree of the app's controls. fn
// runs while the inspector shows the note, for the one element chosen,
// with the state the element is in. Call it only if Context.Inspecting
// reports true. For developer tools; no effect and no cost when built with
// mygo_noinspector.
func (el Element) InspectNote(title string, fields func(InspectorState) []InspectorField) Element {
	if inspectorBuilt {
		if id := el.node(); id != 0 && el.c.e.inspectable() {
			el.c.e.leaveNote(id, title, fields)
		}
	}
	return el
}

// Inspect opens the inspector, if it is closed, and chooses the element
// whose label or text is label, as a click in its tree does, so that a test
// sees what the Widget tab and the other tabs show of it: Texts then lists
// what the panel shows. It reports an error where no element has that
// label, or the program is built with mygo_noinspector.
func (t *Tester) Inspect(label string) error { return t.inspect(label) }
