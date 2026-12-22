package ui

// OnlyCurrentColor reports whether the SVG paints with currentColor and no
// other color: an icon a menu may show in the color of its text
// (mygo.NewMenuIconSVG's template).
func (s *SVG) OnlyCurrentColor() bool { return s.doc.OnlyCurrentColor() }
