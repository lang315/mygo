//go:build !js

package mygo

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestLinksNoHTTP checks that package mygo links no HTTP stack on any
// desktop, for apps that handle no custom scheme of their own: importing
// net/http costs an app about 1 MB, and its crypto/tls more. Package
// protocol holds the handlers of schemes, internal/updatehttp the
// updater's requests in builds with updates, and plugins what fetches. An app
// with a frontend, which `mygo build` makes call mygo.SetFrontend (here
// examples/hello with such a file, through an overlay), links none either.
func TestLinksNoHTTP(t *testing.T) {
	dir := t.TempDir()
	gen := filepath.Join(dir, "frontend.go")
	src := "package main\n\nimport (\n\t\"os\"\n\n\t\"github.com/egoist/mygo\"\n)\n\nfunc init() { mygo.SetFrontend(os.DirFS(\"dist\")) }\n"
	if err := os.WriteFile(gen, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	hello, _ := filepath.Abs(filepath.Join("examples", "hello", "0mygo_frontend_gen.go"))
	overlay, _ := json.Marshal(map[string]any{"Replace": map[string]string{hello: gen}})
	overlayFile := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayFile, overlay, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, goos := range []string{"darwin", "linux", "windows"} {
		for _, tags := range []string{"", "mygo_noinspector"} {
			cmd := exec.Command("go", "list", "-deps", "-tags", tags, "-overlay", overlayFile, ".", "./examples/hello", "./examples/counter-native")
			cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=amd64", "CGO_ENABLED=0")
			cmd.Stderr = os.Stderr
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("go list for %s: %v", goos, err)
			}
			for p := range strings.FieldsSeq(string(out)) {
				// mime too: its init keeps its parsers (about 30 KB), so the
				// frontend's file server has a table of its own.
				if p == "net/http" || p == "crypto/tls" || p == "net/http/cookiejar" || p == "mime" {
					t.Errorf("on %s (tags %q), package mygo or an example app links %s", goos, tags, p)
				}
			}
		}
	}
}

// TestMobileLinksNoHTTP checks the same of phones' backend: it reads dates
// with internal/httplite, so an app on iOS or Android links no net/http.
func TestMobileLinksNoHTTP(t *testing.T) {
	for _, goos := range []string{"ios", "android"} {
		cmd := exec.Command("go", "list", "-deps", "./internal/mobile")
		cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH=arm64", "CGO_ENABLED=1")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s: %v", goos, err)
		}
		for p := range strings.FieldsSeq(string(out)) {
			if p == "net/http" || p == "crypto/tls" || p == "net/http/cookiejar" {
				t.Errorf("on %s, internal/mobile links %s", goos, p)
			}
		}
	}
}
