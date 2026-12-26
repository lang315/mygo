//go:build windows

package ui

import "github.com/egoist/mygo/internal/platform"

// EnableTouch has the windows of a Windows app follow fingers as phones
// do: a finger pans what scrolls and flings it on as it lifts, drags a
// slider or an element with OnPointer, long-presses (OnLongPress, or a
// word chosen in a text with its selection handles), and pulls to
// refresh (PullToRefresh). A window does so from the first finger that
// lands: until then mice keep the desktop's ways. Without it a tap clicks,
// a finger held still half a second right-clicks, a drag scrolls and two
// fingers zoom, and OnTouch hears each finger. It costs an app about
// 0.55 MB, the touch engine, which apps that do not call it link none of.
// Call it at the start of main, before a window opens. Elsewhere it does
// nothing.
func EnableTouch() {
	touchOnDemand = (*engine).enableTouch
	platform.TouchPointers = true
}
