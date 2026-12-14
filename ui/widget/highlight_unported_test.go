//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The option the keys or the pointer are on: the accent and AccentText
// without row colors, as before them; RowSelected with Text on it when
// RowSelectedText is zero; both when set.
func TestHighlightOf(t *testing.T) {
	th := ui.LightTheme()
	if bg, fg := highlightOf(th); bg != th.Accent || fg != th.AccentText {
		t.Errorf("plain: %v on %v, want AccentText %v on Accent %v", fg, bg, th.AccentText, th.Accent)
	}
	th.RowSelected = style.Hex("#e8f0fd")
	if bg, fg := highlightOf(th); bg != th.RowSelected || fg != th.Text {
		t.Errorf("RowSelected alone: %v on %v, want Text %v on %v", fg, bg, th.Text, th.RowSelected)
	}
	th.RowSelectedText = style.Hex("#102030")
	if bg, fg := highlightOf(th); bg != th.RowSelected || fg != th.RowSelectedText {
		t.Errorf("both: %v on %v, want %v on %v", fg, bg, th.RowSelectedText, th.RowSelected)
	}
}
