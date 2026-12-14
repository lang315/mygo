//go:build widget_unported

package skin

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget"
)

// Selected text in an editor whose ground is the selected row's, as a cell
// edited in place, stands 1.2:1 from that ground, light and dark. The case
// is the skins': with no skin the row is the accent, which no editor takes.
func TestCalmTextSelectionInSelectedRow(t *testing.T) {
	for _, l := range looks() {
		if l.skin == nil {
			continue
		}
		t.Run(l.String(), func(t *testing.T) {
			row := l.skin.Tokens(l.dark).RowSelected
			box := widget.TextBox().SetText("selected").Background(row)
			tt, _ := showIn(t, box, 400, 200, l)
			field := tt.Find(widget.ByRole(ui.RoleTextField))
			r := field.Bounds()
			ground := px(tt, r.X+r.W-6, r.Y+r.H/2)
			field.DoubleClick()
			tt.Frame()
			// The highlight: the commonest color inside the field but its
			// ground.
			counts := map[style.Color]int{}
			for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
				for x := int(r.X) + 4; x < int(r.X+r.W)-4; x++ {
					if c := px(tt, float32(x), float32(y)); contrastOf(c, ground) > 1.01 {
						counts[c]++
					}
				}
			}
			var hl style.Color
			for c, n := range counts {
				if n > counts[hl] {
					hl = c
				}
			}
			if counts[hl] < 10 {
				t.Fatalf("%v: no highlight in the field (ground %v, colors %v)", l, ground, counts)
			}
			k := contrastOf(hl, ground)
			t.Logf("%v: highlight %v on %v: %.2f:1", l, hl, ground, k)
			// The commonest color is the highlight itself, not the text's ink.
			if want := l.skin.Tokens(l.dark).Selection.Over(ground); dist(hl, want) > 3 {
				t.Errorf("%v: the commonest color %v in the field is not Selection over the row, %v", l, hl, want)
			}
			if k < 1.2 {
				t.Errorf("%v: the selected text's highlight %v stands %.2f:1 from the row %v, want 1.2", l, hl, k, ground)
			}
		})
	}
}
