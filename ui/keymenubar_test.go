package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// Alt alone goes to the shortcut asking for it, past the OnKey of the
// element with the focus, which would take it for a key typed, as a
// terminal; with no such shortcut nothing takes it, and the system has it.
func TestKeyMenuBarReachesShortcutsAlone(t *testing.T) {
	for _, bar := range []bool{true, false} {
		var keys []Key
		ran := 0
		tt := NewTester(func() {
			if bar {
				Shortcut(0, KeyMenuBar, func() { ran++ })
			}
			Box().Style(style.Width(40), style.Height(20)).Label("terminal").Focusable().AutoFocus().
				OnKey(func(k KeyEvent) bool { keys = append(keys, k.Key); return true })
		}, 100, 50)
		if took := tt.KeyTaken(0, KeyMenuBar); took != bar {
			t.Errorf("menu bar %v: Alt alone taken %v", bar, took)
		}
		tt.KeyPress(0, KeyX)
		if len(keys) != 1 || keys[0] != KeyX || (ran == 1) != bar {
			t.Errorf("menu bar %v: OnKey saw %v, want X alone; the shortcut ran %d times", bar, keys, ran)
		}
	}
}
