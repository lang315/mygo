//go:build widget_unported

package widget

import (
	"testing"
)

// Case 8 (no skin): a tool button's Suggested and Destructive draw no border
// apart from their fill.
func TestToolButtonFilledBorderNoSkin(t *testing.T) {
	for name, b := range map[string]*ToolButtonWidget{"suggested": ToolButton("Go").Suggested(), "destructive": ToolButton("Go").Destructive()} {
		rest, hover, pressed := edgesInStates(t, ToolStrip(b), "Go", false)
		for state, e := range map[string]edges{"rest": rest, "hover": hover, "pressed": pressed} {
			if e.border != e.fill {
				t.Errorf("%s %s: border %v, fill %v: want the same", name, state, e.border, e.fill)
			}
		}
	}
}
