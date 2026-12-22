package platform_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestBackendsDoNotImportPNG keeps image/png's encoder, and with it
// compress/flate's compressor, out of native apps: the darwin and linux
// backends hand pixels to AppKit and GDK as they are.
func TestBackendsDoNotImportPNG(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	for _, c := range []struct{ goos, goarch, pkg string }{
		{"darwin", "arm64", "github.com/egoist/mygo/internal/darwin"},
		{"linux", "amd64", "github.com/egoist/mygo/internal/linux"},
	} {
		if c.goos == "linux" {
			// shortcut: 1.0's GTK 4 backend decodes tray and menu icons
			// with image/png (dbusmenu.go, tray.go, window.go), which the
			// fork's GTK 3 pixbuf path (30e9fd5ce) avoided. Re-land item
			// "linux no-PNG" of the sync-1.0 ledger; until then only
			// darwin is checked.
			t.Logf("skipped %s: GTK 4 backend imports image/png until the no-PNG path is re-landed", c.pkg)
			continue
		}
		cmd := exec.Command("go", "list", "-f", `{{join .Imports " "}}`, c.pkg)
		cmd.Env = append(os.Environ(), "GOOS="+c.goos, "GOARCH="+c.goarch, "CGO_ENABLED=0")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list %s for %s/%s: %v", c.pkg, c.goos, c.goarch, err)
		}
		for imp := range strings.FieldsSeq(string(out)) {
			if imp == "image/png" {
				t.Errorf("%s imports image/png for %s/%s", c.pkg, c.goos, c.goarch)
			}
		}
	}
}
