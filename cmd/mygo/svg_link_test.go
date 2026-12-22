package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// An app that shows no SVG does not link the SVG parser and renderer
// (internal/svg), so no package variable of ui may parse one when the program
// starts: a call in an initializer is kept by the linker, and with it the
// package. The test builds an app without an SVG and looks for the parser; the
// test binary would not tell, as variables of ui's tests parse some.
func TestNoSVGIsParsedWhenTheProgramStarts(t *testing.T) {
	if testing.Short() {
		t.Skip("building two apps")
	}
	parses := func(app, tags string) bool {
		t.Helper()
		out := filepath.Join(t.TempDir(), "app.exe")
		build := exec.Command("go", "build", "-tags", tags, "-o", out, "../../examples/"+app)
		if log, err := build.CombinedOutput(); err != nil {
			t.Fatalf("go build %s: %v\n%s", app, err, log)
		}
		names, err := exec.Command("go", "tool", "nm", out).Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(string(names), "mygo/internal/svg.Parse")
	}
	if !parses("gallery", "mygo_noinspector") {
		t.Error("an app that shows SVGs links no internal/svg.Parse: this test would not tell")
	}
	if parses("counter-native", "mygo_noinspector,mygo_nowebview") {
		t.Error("ui links internal/svg into an app that shows no SVG")
	}
}
