package ui

// ToolbarDanger marks the element, a control of a Toolbar, as an action that
// destroys, as a button that deletes: while on, the item its Toolbar's
// overflow menu makes for it is Danger.
func (el Element) ToolbarDanger(on bool) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	st := el.c.e.more()
	if !on {
		delete(st.danger, id)
		return el
	}
	if st.danger == nil {
		st.danger = map[nodeID]bool{}
	}
	st.danger[id] = true
	OnCleanup(func() { delete(st.danger, id) })
	return el
}

// toolbarDanger reports whether ToolbarDanger marked id.
func (e *engine) toolbarDanger(id nodeID) bool {
	st, _ := e.inputs.(*inputState)
	return st != nil && st.danger[id]
}
