//go:build widget_unported

package widget

import "testing"

func TestToolButtonLastLookWins(t *testing.T) {
	for _, dark := range []bool{false, true} {
		got := buttonLook(t, inStrip(ToolButton("Delete").Suggested().Destructive()), "Delete", dark)
		want := buttonLook(t, inStrip(ToolButton("Delete").Destructive()), "Delete", dark)
		if got != want {
			t.Errorf("dark %v: tool button Suggested().Destructive() %v, Destructive() %v", dark, got, want)
		}
	}
}

func TestToolButtonOwnBorderWinsInEveryState(t *testing.T) {
	for name, w := range map[string]func() Control{
		"tool suggested":   func() Control { return ToolStrip(ToolButton("Go").Suggested().Border(1, red)) },
		"tool destructive": func() Control { return ToolStrip(ToolButton("Go").Destructive().Border(1, red)) },
	} {
		testOwnBorderWins(t, name, w)
	}
}
