package ui

// rowNames are what a form of the app's own gives its controls (FormLabel,
// FormSays), read as the window is described.
type rowNames struct {
	label, says *string
	// group says that FormLabel made the element the group of its controls.
	group bool
}

// FormLabel names the control of el by v, as a Field's label names its
// control, for a form of your own: el is the control or holds it. A control
// with a name of its own, as a check box with its text, keeps it, and several
// in el (check boxes, the two numbers of a range) are a group v names. Call it
// once what is in el is made.
func (el Element) FormLabel(v func() string) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	e := el.c.e
	ctrl := e.controlOf(id)
	if !e.isControl(ctrl) {
		return el
	}
	if ctrl != id && (e.namesItself(ctrl) || e.inputsIn(id) > 1) {
		if x := e.ext[id]; x != nil && (x.role != 0 || x.label != "") {
			return el
		}
		if e.inputsIn(id) == 1 && e.propsOf(ctrl).has&propRange != 0 { // a spin box with its own name, one control
			return el
		}
		e.relOf(id).row.group = true
		return el.Role(RoleGroup).Label(v)
	}
	if r := e.relOf(ctrl); r.row.label == nil && r.label.node() == 0 { // else a form inside el named it
		e.bindRow(ctrl, &r.row.label, v)
	}
	return el
}

// FormSays has v describe the control of el to assistive technology in place
// of its Tooltip, while v is not empty: the group, where FormLabel, called
// before it, made el one.
func (el Element) FormSays(v func() string) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		ctrl := e.controlOf(id)
		if r, ok := e.x(id).rel.(*accessRel); ok && r.row.group {
			ctrl = id
			bindString(v, func(s string) {
				el.prop(func(a *accessProps) { // a group with no name is told while it is described
					if a.has &^= propSays; s != "" {
						a.has |= propSays
					}
				})
			})
		}
		e.bindRow(ctrl, &e.relOf(ctrl).row.says, v)
	}
	return el
}

// bindRow has *to follow v until the scope being made goes.
func (e *engine) bindRow(id nodeID, to **string, v func() string) {
	s := new(string)
	*to = s
	OnCleanup(func() {
		if *to == s {
			*to = nil
		}
	})
	bindString(v, func(t string) {
		*s = t
		if e.n(id).flags&flagRemoved == 0 {
			e.mark(id, dirtyAccess)
		}
	})
}

// inputsIn counts the text inputs inside id.
func (e *engine) inputsIn(id nodeID) (n int) {
	for c := e.n(id).first; c != 0; c = e.n(c).next {
		if e.n(c).flags&flagTextInput != 0 {
			n++
		}
		n += e.inputsIn(c)
	}
	return n
}

// rowName returns the name the form gives the node, "" for none or where the
// node has its own.
func (r *accessRel) rowName() string {
	if r.row.label == nil || r.e.namesItself(r.id) {
		return ""
	}
	return *r.row.label
}
