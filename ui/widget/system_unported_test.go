//go:build widget_unported

package widget

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSetControlBorderColorsTheOutlinesUnported(t *testing.T) {
	controlBorderColors(t, TextBox(), ui.RoleTextField)
}
