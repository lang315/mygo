package ui

import "github.com/egoist/mygo/internal/platform"

// KeyMenuBar is no key of a keyboard: it is Alt pressed and let go alone,
// which on Windows takes the keyboard to the menu bar. Windows hands it to
// the view when the window has no menu bar of the system's, and the system
// has it when nothing answers it. A view asking for it with a Shortcut has a
// menu bar of its own (widget.MenuBar).
const KeyMenuBar = Key(platform.KeyMenuBar)
