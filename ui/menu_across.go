package ui

// What a bar of menus, drawn by the app, asks of the menu of each title
// (PopoverMenuButton, with its Open): Left and Right go from one to the next,
// which opens on its first item.

// StartOnFirst has the menu, drawn in the window, open with its first item
// highlighted, as one the keyboard opens, also as the app opens it
// (PopoverMenuButtonOptions.Open).
func (m *Menu) StartOnFirst() *Menu {
	m.startFirst = true
	return m
}

// OnAcross runs fn with 1 for Right and -1 for Left, the other way round right
// to left, as either is pressed in the menu, drawn in the window, where it
// opens or closes no submenu: for a bar of menus to show the one after or
// before. Given to the menu that opened, it answers for its submenus too.
func (m *Menu) OnAcross(fn func(dir int)) *Menu {
	m.across = fn
	return m
}

// goAcross runs the OnAcross of the menu the submenus open from.
func (dm *drawnMenu) goAcross(dir int) {
	if fn := dm.root().m.across; fn != nil {
		fn(dir)
	}
}
