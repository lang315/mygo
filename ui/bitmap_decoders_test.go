package ui

import (
	"errors"
	"image"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// DecodeBitmap links the decoder of PNG only: a program that shows GIF, JPEG,
// WebP or BMP images imports their decoders (ui/gifvideo imports GIF's), and the
// packages that decode images (ui, its widgets, Markdown and rich text, the
// plugins that draw bitmaps, and counter-native, an app of native UI that shows
// none) do not import them for it, on any system.
func TestOptionalDecodersAreNotLinkedByUI(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command: ", err)
	}
	pkgs := []string{"ui", "ui/widget", "ui/markdown", "ui/richtext", "plugins/updater", "plugins/loading", "plugins/game", "examples/counter-native"}
	for i, p := range pkgs {
		pkgs[i] = "github.com/egoist/mygo/" + p
	}
	for _, target := range [][2]string{{"darwin", "arm64"}, {"linux", "amd64"}, {"windows", "amd64"}, {"js", "wasm"}} {
		cmd := exec.Command("go", append([]string{"list", "-deps", "-f", "{{.ImportPath}}"}, pkgs...)...)
		cmd.Env = append(os.Environ(), "GOOS="+target[0], "GOARCH="+target[1], "CGO_ENABLED=0")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Errorf("go list for %s/%s: %v\n%s", target[0], target[1], err, out)
			continue
		}
		for _, pkg := range strings.Fields(string(out)) {
			switch pkg {
			case "image/gif", "compress/lzw", "image/jpeg", "golang.org/x/image/webp", "golang.org/x/image/bmp", "golang.org/x/image/vp8", "golang.org/x/image/vp8l":
				t.Errorf("%s/%s: these packages link %s, the decoder of an optional format", target[0], target[1], pkg)
			}
		}
	}
}

// An image of a format whose decoder the program did not import is an error that
// names the import, and still is image.ErrFormat.
func TestMissingDecoderNamesTheImport(t *testing.T) {
	for _, tc := range []struct {
		name, imp string
		data      []byte
	}{
		{"GIF", "image/gif", []byte("GIF89a\x01\x00\x01\x00")},
		{"JPEG", "image/jpeg", []byte{0xff, 0xd8, 0xff, 0xe0, 0, 0x10}},
		{"WebP", "golang.org/x/image/webp", []byte("RIFF\x24\x00\x00\x00WEBPVP8 ")},
		{"BMP", "golang.org/x/image/bmp", append([]byte("BM\x00\x00\x00\x00\x00\x00\x00\x00\x36\x00\x00\x00"), 40, 0, 0, 0)},
	} {
		err := missingDecoder(tc.data, image.ErrFormat)
		if err == nil || !errors.Is(err, image.ErrFormat) || !strings.Contains(err.Error(), tc.name) || !strings.Contains(err.Error(), `import _ "`+tc.imp+`"`) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	for _, text := range []string{"not an image", "BM is how this text starts, and it is no bitmap", "BMP file header only"} {
		if err := missingDecoder([]byte(text), image.ErrFormat); err != image.ErrFormat {
			t.Errorf("%q: %v", text, err)
		}
	}
	other := errors.New("truncated")
	if err := missingDecoder([]byte{0xff, 0xd8, 0xff}, other); err != other {
		t.Errorf("a failure that is not an unknown format changed: %v", err)
	}
}
