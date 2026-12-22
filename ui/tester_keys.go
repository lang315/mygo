package ui

import "github.com/egoist/mygo/internal/platform"

// KeyTaken is Key, and reports whether the content took the key pressed: one it
// leaves goes on to the system, as F10 to the menus of a window on Windows.
func (t *Tester) KeyTaken(mods Modifiers, key Key) bool {
	taken := t.e.event(platform.SurfaceEvent{Kind: platform.KeyPressed, Key: platform.Key(key), Mods: platform.Modifiers(mods)})
	t.e.event(platform.SurfaceEvent{Kind: platform.KeyReleased, Key: platform.Key(key), Mods: platform.Modifiers(mods)})
	t.Frame()
	return taken
}

// KeysAtOnce presses keys one after another with no frame between them, as
// keys typed faster than the window draws.
func (t *Tester) KeysAtOnce(keys ...Key) {
	for _, k := range keys {
		t.e.event(platform.SurfaceEvent{Kind: platform.KeyPressed, Key: platform.Key(k)})
		t.e.event(platform.SurfaceEvent{Kind: platform.KeyReleased, Key: platform.Key(k)})
	}
	t.Frame()
}
