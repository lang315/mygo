//go:build widget_unported

package skin

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// Case 8 under Calm: a tool strip's Suggested and Destructive tool buttons.
func TestCalmToolButtonFilledBorder(t *testing.T) {
	for name, b := range map[string]*widget.ToolButtonWidget{
		"suggested":   widget.ToolButton("Go").Suggested(),
		"destructive": widget.ToolButton("Go").Destructive(),
	} {
		var th ui.Theme
		tt := calmButton(t, widget.ToolStrip(b), &th)
		rest, hover, pressed := states(t, tt, "Go")
		for state, o := range map[string]outline{"rest": rest, "hover": hover, "pressed": pressed} {
			if o.border != o.fill {
				t.Errorf("%s %s: border %v, fill %v: want the same", name, state, o.border, o.fill)
			}
		}
	}
}
