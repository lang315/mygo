package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// A Shortcut of the form on Alt and a title's letter beats the menu bar's,
// also where the bar's titles are made after it.
func TestMenuBarAltLetterLeavesTheFormsShortcut(t *testing.T) {
	withMac(t, false)
	a := newBarApp(t)
	ran := 0
	a.form.Shortcut(ui.Alt, ui.KeyE, func() { ran++ })
	a.tt.Settle()
	mu.Lock()
	menus := slices.Clone(a.bar.menus)
	mu.Unlock()
	a.bar.SetMenus(menus...) // its titles, and their keys, anew
	a.tt.Settle()
	a.tt.Key(ui.Alt, ui.KeyE)
	a.tt.Settle()
	<-posted()
	if a.shows("Undo") || ran != 1 {
		t.Errorf("Alt+E with the form's Shortcut on it: Edit open %v, the Shortcut ran %d times; want it alone, once", a.shows("Undo"), ran)
	}
}

// A menu bar that is hidden or disabled leaves its letters to the controls:
// Alt+F clicks the button &File, also where the bar's titles are made after
// it.
func TestMenuBarAltLetterNeedsTheBarAvailable(t *testing.T) {
	withMac(t, false)
	for name, off := range map[string]func(*MenuBarWidget){
		"hidden":   func(b *MenuBarWidget) { b.SetVisible(false) },
		"disabled": func(b *MenuBarWidget) { b.SetDisabled(true) },
	} {
		t.Run(name, func(t *testing.T) {
			a := newBarApp(t)
			off(a.bar)
			mu.Lock()
			menus := slices.Clone(a.bar.menus)
			mu.Unlock()
			a.bar.SetMenus(menus...) // its keys made after the controls'
			a.tt.Settle()
			a.tt.Key(ui.Alt, ui.KeyF)
			a.tt.Settle()
			<-posted()
			if a.shows("Open") || a.button != 1 {
				t.Errorf("Alt+F with the bar %s: File open %v, the button clicked %d times; want once", name, a.shows("Open"), a.button)
			}
		})
	}
}
