package ui

import "slices"

// EditCommands has the Edit menu's commands names ("copy", "cut", "paste",
// "selectAll", "undo", "redo") press their keys (Cmd+C…) in the element while
// it, or one inside it that does not take them, has the focus, and enables their
// items: for a list whose Cmd+C copies its rows (OnShortcut). Without it they
// reach its keys on macOS alone, where the menu takes the keys first.
func (el Element) EditCommands(names ...string) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	e := el.c.e
	st := e.more()
	if st.commands == nil {
		st.commands = map[nodeID][]string{}
		e.takesCommand = func(name string) bool {
			for f := e.focused; f != 0; f = e.n(f).parent {
				if slices.Contains(st.commands[f], name) {
					return true
				}
			}
			return false
		}
	}
	st.commands[id] = names
	OnCleanup(func() { delete(st.commands, id) })
	return el
}
