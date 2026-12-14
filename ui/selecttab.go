package ui

// TabKeepsOpen has Tab, pressed in the options, move the focus on from the
// trigger and leave the options showing, until Escape, a choice or a press
// outside closes them. Without it, Tab closes them as it moves on.
func (s *SelectParts[T]) TabKeepsOpen() *SelectParts[T] {
	s.p.tabStays = true
	s.p.l.flags |= layerNoTab // Tab goes by the options from the trigger too
	return s
}
