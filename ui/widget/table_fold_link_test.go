package widget_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// An app whose grid has group totals, but whose groups do not fold, links none
// of the folding (toggleGroup, and through it the writing of cells): the
// totals reach it through gridFold alone. One whose groups fold links it.
func TestGroupTotalsLinkNoFolding(t *testing.T) {
	if testing.Short() {
		t.Skip("building two apps")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command: ", err)
	}
	folds := func(tags string) bool {
		t.Helper()
		out := filepath.Join(t.TempDir(), "app.exe")
		cmd := exec.Command("go", "build", "-trimpath", "-tags", tags, "-o", out, "./testdata/groupsum")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go build -tags %s: %v\n%s", tags, err, log)
		}
		names, err := exec.Command("go", "tool", "nm", out).CombinedOutput()
		if err != nil {
			t.Fatalf("go tool nm: %v\n%s", err, names)
		}
		if !strings.Contains(string(names), ").groupTotals") {
			t.Fatalf("tags %s: the app links no groupTotals: this test would not tell", tags)
		}
		return strings.Contains(string(names), ").toggleGroup")
	}
	if !folds("mygo_noinspector,mygo_nowebview,gridfold") {
		t.Error("an app whose groups fold links no toggleGroup: this test would not tell")
	}
	if folds("mygo_noinspector,mygo_nowebview") {
		t.Error("an app whose groups do not fold links toggleGroup")
	}
}
