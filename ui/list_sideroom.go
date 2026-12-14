package ui

// barRoom returns how much of the bottom of a container whose rows scroll
// sideways (RowWidth), b of it padding, their bar's track covers: its last row
// ends above it, scrolled to the end. The room is kept whether the bar shows or
// not, so that the pointer coming over moves no row. A container exactly as high
// as its rows, h, as one no height was given is, keeps none: it would only make
// it scroll.
func (v *virtual[T, K]) barRoom(w, h, b float32) float32 {
	if v.side == nil || v.side.room(w) <= 0.5 || abs32(float32(v.total())-h) < 0.5 {
		return 0
	}
	var own ScrollbarStyle
	if x := v.e.ext[v.id]; x != nil && x.bars != nil {
		if x.bars.hide&barHideX != 0 {
			return 0
		}
		if x.bars.style != nil {
			own = *x.bars.style
		}
		b -= x.bars.inset.Bottom
	}
	return max(own.Resolve(v.e.theme).TrackWidth-b, 0)
}

// cut reports whether the bottom of the view cuts row i, in view.
func (v *virtual[T, K]) cut(i int) bool {
	return v.top(i)+v.height(i) > v.top(v.anchor)+v.off+float64(v.h)+0.5
}
