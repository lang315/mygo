//go:build darwin && !ios

package darwin

import "testing"

// trayWin is one of the app's windows as trayMenuWindow sees it.
type trayWin struct {
	name         string
	level        int
	visible, own bool
}

// countMenuWindows returns the names of the windows trayMenuWindow takes
// for the menu's.
func countMenuWindows(ws []trayWin) []string {
	var menus []string
	for _, w := range ws {
		if trayMenuWindow(w.level, w.visible, w.own) {
			menus = append(menus, w.name)
		}
	}
	return menus
}

// TestTrayMenuWindowFlyoutAndMenu takes only the menu's window for the
// menu, not a tray flyout of mygo's at the same level.
func TestTrayMenuWindowFlyoutAndMenu(t *testing.T) {
	got := countMenuWindows([]trayWin{
		{name: "flyout", level: 101, visible: true, own: true},
		{name: "menu", level: 101, visible: true},
	})
	if len(got) != 1 || got[0] != "menu" {
		t.Errorf("menu windows = %v, want [menu]", got)
	}
}

// TestTrayMenuWindowFlyoutOnly finds no menu window with a tray flyout
// alone at the menus' level.
func TestTrayMenuWindowFlyoutOnly(t *testing.T) {
	if got := countMenuWindows([]trayWin{{name: "flyout", level: 101, visible: true, own: true}}); len(got) != 0 {
		t.Errorf("menu windows = %v, want none", got)
	}
}

// TestTrayMenuWindowHiddenOrOtherLevel finds no menu window in a hidden
// window at the menus' level, nor in a visible one at another level.
func TestTrayMenuWindowHiddenOrOtherLevel(t *testing.T) {
	got := countMenuWindows([]trayWin{
		{name: "hidden", level: 101},
		{name: "status bar", level: 25, visible: true},
		{name: "normal", level: 0, visible: true},
	})
	if len(got) != 0 {
		t.Errorf("menu windows = %v, want none", got)
	}
}

// TestCloseOffSpaceFirstOpen closes the menu first opened off the active
// Space, for popUp to open it again.
func TestCloseOffSpaceFirstOpen(t *testing.T) {
	if !closeOffSpace(false, 0) {
		t.Error("first open, unseen: no close, want close")
	}
}

// TestCloseOffSpaceOnce leaves the menu opened again open, though unseen:
// one retry, no third open.
func TestCloseOffSpaceOnce(t *testing.T) {
	if closeOffSpace(false, 1) {
		t.Error("reopened, unseen: close, want it left open")
	}
}

// TestCloseOffSpaceSeen never closes a menu the user sees.
func TestCloseOffSpaceSeen(t *testing.T) {
	if closeOffSpace(true, 0) {
		t.Error("first open, seen: close, want none")
	}
}

// TestMenuSeenActiveSpace sees a menu window on the active Space.
func TestMenuSeenActiveSpace(t *testing.T) {
	if !menuSeen(true, false, false) {
		t.Error("on the active Space: unseen, want seen")
	}
}

// TestMenuSeenClickedScreen sees a menu window off the active Space but
// showing on the display of the icon clicked, which has Spaces of its own.
func TestMenuSeenClickedScreen(t *testing.T) {
	if !menuSeen(false, true, true) {
		t.Error("showing on the clicked icon's display: unseen, want seen")
	}
}

// TestMenuSeenOtherScreen does not see a menu window off the active Space
// on another display than the icon clicked.
func TestMenuSeenOtherScreen(t *testing.T) {
	if menuSeen(false, false, true) {
		t.Error("on another display, off the active Space: seen, want unseen")
	}
}

// TestMenuSeenClickedScreenHidden does not see a menu window off the active
// Space on the clicked icon's display that shows nowhere: the app's own
// Space behind another app's full screen.
func TestMenuSeenClickedScreenHidden(t *testing.T) {
	if menuSeen(false, true, false) {
		t.Error("on the clicked icon's display, not showing: seen, want unseen")
	}
}

// TestRegularAfterMenuClosed turns the app regular again once the menu
// that turned it accessory closed, with no app full screen.
func TestRegularAfterMenuClosed(t *testing.T) {
	if !regularAfterMenu(true, false, false) {
		t.Error("menu closed, no full screen: stays accessory, want regular")
	}
}

// TestRegularAfterMenuOpen keeps the app accessory while the menu is open.
func TestRegularAfterMenuOpen(t *testing.T) {
	if regularAfterMenu(true, true, false) {
		t.Error("menu open: regular, want accessory")
	}
}

// TestRegularAfterMenuUserAccessory never turns regular an app accessory
// by its own policy, which no menu turned.
func TestRegularAfterMenuUserAccessory(t *testing.T) {
	if regularAfterMenu(false, false, false) {
		t.Error("accessory by the app's policy: regular, want accessory")
	}
}

// TestRegularAfterMenuFullScreen keeps the app accessory while an app is
// full screen, where turning regular would take the user to its Space.
func TestRegularAfterMenuFullScreen(t *testing.T) {
	if regularAfterMenu(true, false, true) {
		t.Error("an app full screen: regular, want accessory")
	}
}
