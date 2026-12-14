package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAFixedWidthKeepsItsSizeWhereThereIsRoom(t *testing.T) {
	combo := ComboBox(Option{"a", "A"}).SetValue("a")
	combo.SetSize(400, 0)
	tt := NewTester(t, VBox(8).Add(combo).Padding(1), 900, 300)
	if w := tt.Find(ByRole(ui.RolePopUpButton)).Bounds().W; w != 400 {
		t.Fatalf("width %v, want its own 400", w)
	}
}
