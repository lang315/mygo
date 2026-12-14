//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Case 13. withMac(false): on a Mac menus have the access keys, as the
// other row key tests.
func TestTokenEditRowKeyFocusesTheInput(t *testing.T) {
	withMac(t, false)
	te := TokenEdit("go")
	tt := formOf(t, Fields().Row("&Tags", te))
	altKey(tt, ui.KeyT)
	if !tokenInput(t, tt).Focused() {
		t.Fatal("Alt+T did not focus the token input")
	}
}
