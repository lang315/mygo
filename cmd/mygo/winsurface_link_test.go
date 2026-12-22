package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestWindowsWebViewAppLinksNoSurface builds hello, an app of web views, for
// Windows and asks the linker (-dumpdep) what it kept: none of the surface of
// native UI, which the window reaches only through surfaceHost and the
// backend makes only after UseSurface (the GPU renderers, the text shaping,
// UI Automation, the drop target: about 300 KB of hello). counter-native,
// which has a surface, links them: the test would not tell the two apart
// otherwise. A call of a *surface method from the window, as readyToShow
// made (#3638), converts *surface to an interface where every app reaches
// it, and brings all of it back.
func TestWindowsWebViewAppLinksNoSurface(t *testing.T) {
	if testing.Short() {
		t.Skip("building two apps")
	}
	surface := []string{
		"internal/windows.(*surface).message",
		"internal/windows.(*surface).send",
		"internal/gpu/d3d11.",
	}
	dumped := func(app, tags string) string {
		t.Helper()
		out := filepath.Join(t.TempDir(), "app.exe")
		var log bytes.Buffer
		cmd := goCommand(filepath.Join("..", ".."), []string{"GOOS=windows", "GOARCH=amd64"},
			"build", "-trimpath", "-tags", tags, "-ldflags", "-s -w -dumpdep", "-o", out, "./examples/"+app)
		cmd.Stdout, cmd.Stderr = &log, &log
		if err := cmd.Run(); err != nil {
			t.Fatalf("go build %s: %v\n%s", app, err, log.String())
		}
		return log.String()
	}
	// links says whether the dump keeps sym, a symbol or, ending in a
	// dot, a package. It counts no symbol of the compiler's that only
	// describes a function (its arguments, its defers, its DWARF): the
	// linker keeps one copy of those of the same content, under the name
	// of any function that has it, linked or not, and hello has
	// (*surface).sendTouch.argliveinfo with no code of the surface.
	links := func(dump, sym string) bool {
		for line := range strings.Lines(dump) {
			_, to, ok := strings.Cut(strings.TrimSpace(line), " -> ")
			if !ok || strings.HasPrefix(to, "go:info.") {
				continue
			}
			if i := strings.LastIndexByte(to, '.'); i >= 0 {
				switch to[i+1:] {
				case "argliveinfo", "arginfo0", "arginfo1", "opendefer", "stkobj", "wrapinfo":
					continue
				}
			}
			if strings.HasSuffix(sym, ".") && strings.Contains(to, sym) || strings.HasSuffix(to, sym) {
				return true
			}
		}
		return false
	}
	native := dumped("counter-native", "mygo_noinspector,mygo_nowebview")
	for _, sym := range surface {
		if !links(native, sym) {
			t.Errorf("counter-native does not link %s: this test would not tell", sym)
		}
	}
	web := dumped("hello", "mygo_noinspector")
	for _, sym := range surface {
		if links(web, sym) {
			t.Errorf("hello, an app of web views, links %s of the surface of native UI", sym)
		}
	}
}
