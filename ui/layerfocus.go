package ui

// passFocusBack has the layers opened with the focus in l, which closes, give
// it back as they close to the element that had it as l opened: the one they
// would give it to goes with l. A dialog opened from a dialog that closes first
// leaves the focus where it was under both.
func (e *engine) passFocusBack(l *layer) {
	for _, o := range e.layers {
		if o != l && e.alive(o.ret, o.retGen) && e.within(o.ret, l.root) {
			o.ret, o.retGen = l.ret, l.retGen
		}
	}
}
