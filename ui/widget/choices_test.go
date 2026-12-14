//go:build widget_unported

package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTagSelect(t *testing.T) {
	g := TagSelect(Option{"a", "Alpha"}, Option{"b", "Beta"})
	tt := tester(t, g)
	click(t, tt, "Beta")
	if got := g.Values(); !slices.Equal(got, []string{"b"}) {
		t.Fatalf("Values %v", got)
	}
}
