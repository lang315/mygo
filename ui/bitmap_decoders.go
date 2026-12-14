package ui

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"log"
	"sync"
)

// DecodeBitmapConfig reads the size of the image in data, as image.DecodeConfig
// does, with the failures of DecodeBitmap: an image of a format whose decoder the
// program did not import is an error that names the import. Use it in place
// of image.DecodeConfig before DecodeBitmap.
func DecodeBitmapConfig(data []byte) (image.Config, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return image.Config{}, missingDecoder(data, err)
	}
	return cfg, nil
}

// optionalDecoders are the formats of images that the program imports a decoder
// for when it shows them, as the standard library's registry of decoders has
// them: DecodeBitmap links only PNG.
var optionalDecoders = []struct {
	name, imp string
	is        func(data []byte) bool
	once      sync.Once
}{
	{name: "GIF", imp: "image/gif", is: func(d []byte) bool { return bytes.HasPrefix(d, []byte("GIF8")) }},
	{name: "JPEG", imp: "image/jpeg", is: func(d []byte) bool { return bytes.HasPrefix(d, []byte{0xff, 0xd8, 0xff}) }},
	{name: "WebP", imp: "golang.org/x/image/webp", is: func(d []byte) bool {
		return len(d) >= 12 && string(d[:4]) == "RIFF" && string(d[8:12]) == "WEBP"
	}},
	{name: "BMP", imp: "golang.org/x/image/bmp", is: isBMP},
}

// isBMP reports whether data starts like a BMP file: "BM", the file header of 14
// bytes and the size of a known bitmap header after it (two bytes would take
// any text that starts with BM for one).
func isBMP(d []byte) bool {
	if len(d) < 18 || d[0] != 'B' || d[1] != 'M' {
		return false
	}
	switch binary.LittleEndian.Uint32(d[14:18]) {
	case 12, 40, 52, 56, 64, 108, 124:
		return true
	}
	return false
}

// missingDecoder explains err, the failure of image.Decode on data, when data is
// an image of a format whose decoder the program did not import: it names the
// import. The reason is logged once for each format too, as the widgets that
// show pictures show nothing for an image that does not decode.
func missingDecoder(data []byte, err error) error {
	if !errors.Is(err, image.ErrFormat) {
		return err
	}
	for i := range optionalDecoders {
		d := &optionalDecoders[i]
		if d.is(data) {
			err = fmt.Errorf("ui: cannot decode a %s image, its decoder is not linked: add the import `import _ %q` to the program: %w", d.name, d.imp, err)
			d.once.Do(func() { log.Print("mygo: ", err) })
			return err
		}
	}
	return err
}
