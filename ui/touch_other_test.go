//go:build !windows

package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// TestEnableTouchElsewhere checks that EnableTouch does nothing but on
// Windows: windows there follow fingers as they did.
func TestEnableTouchElsewhere(t *testing.T) {
	EnableTouch()
	if touchOnDemand != nil || platform.TouchPointers {
		t.Fatal("EnableTouch turned on fingers as pointers outside Windows")
	}
}
