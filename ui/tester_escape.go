package ui

// Escapes returns how many Escapes nothing in the view took since it was first
// called: those a window made with mygo.WindowOptions.CloseOnEscape closes on.
func (t *Tester) Escapes() int {
	if t.e.escape == nil {
		t.e.escape = func() bool { t.h.escapes++; return false }
	}
	return t.h.escapes
}
