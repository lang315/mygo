package ui

import "github.com/egoist/mygo/internal/platform"

// AccessAction does what assistive technology asks of the element with the
// ID of a node of Access, as to focus it or to scroll it into view, and
// draws a frame.
func (t *Tester) AccessAction(id uint64, action platform.AccessActionKind) {
	t.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: id, Action: action})
	t.Frame()
}
