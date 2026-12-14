//go:build widget_unported

package widget

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The icon views copy with CopyFunc only, and not when copy is off.
func TestListViewClipboardCopyOffInIconViews(t *testing.T) {
	lv := newView().CopyFunc(func(ks []string) string { return strings.Join(ks, ",") }).SetView(ViewSmallIcon)
	lv.Details().SetClipboardCopy(false)
	tt := tester(t, lv)
	click(t, tt, "Banana")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "" {
		t.Fatalf("copied %q with copy off", got)
	}
}
