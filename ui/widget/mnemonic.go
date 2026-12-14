package widget

import (
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// parseMnemonic splits a label with a mnemonic, as WinForms writes them, into
// the text to show, the key that activates it (lower case, without accents:
// "&Đóng" answers to d) and its index in the text, in runes: "&Save" is
// "Save", 's', 0; "&&" is a literal "&". A label with no mnemonic, or whose
// marked character no key types, gives key 0 and index -1. The first single
// "&" that is followed by a character marks it; a "&" at the end, or before
// white space, stays as it is.
func parseMnemonic(s string) (display string, key rune, at int) {
	if !strings.Contains(s, "&") && utf8.ValidString(s) {
		return s, 0, -1 // a label with none: nothing to parse, nothing to allocate
	}
	in := []rune(s)
	out := make([]rune, 0, len(in))
	at = -1
	marked := false
	for i := 0; i < len(in); i++ {
		r := in[i]
		if r == '&' && i+1 < len(in) {
			if in[i+1] == '&' {
				out = append(out, '&')
				i++
				continue
			}
			if unicode.IsSpace(in[i+1]) {
				out = append(out, '&') // "& " is never a mnemonic
				continue
			}
			if !marked {
				marked = true
				if k := foldKey(in[i+1]); k != 0 {
					key, at = k, len(out)
				}
			}
			continue
		}
		out = append(out, r)
	}
	return string(out), key, at
}

// foldKey returns the letter or digit of the Latin alphabet that types r on a
// keyboard, without its accent, lower case; 0 for any other character.
func foldKey(r rune) rune {
	r = unicode.ToLower(r)
	if r == 'đ' {
		return 'd'
	}
	if r >= 0x80 {
		if d := []rune(norm.NFD.String(string(r))); len(d) > 0 {
			r = d[0]
		}
	}
	if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
		return r
	}
	return 0
}

// mnemonicKey returns the key that types r (a result of foldKey).
func mnemonicKey(r rune) (ui.Key, bool) {
	switch {
	case r >= 'a' && r <= 'z':
		return ui.KeyA + ui.Key(r-'a'), true
	case r >= '0' && r <= '9':
		return ui.Key0 + ui.Key(r-'0'), true
	}
	return 0, false
}

// mnemonicSpans shows display with the character at index at underlined.
func mnemonicSpans(display string, at int) []ui.Span {
	r := []rune(display)
	spans := []ui.Span{}
	if at > 0 {
		spans = append(spans, ui.Span{Text: string(r[:at])})
	}
	spans = append(spans, ui.Span{Text: string(r[at]), Style: style.Underline(true)})
	if at+1 < len(r) {
		spans = append(spans, ui.Span{Text: string(r[at+1:])})
	}
	return spans
}

// macMenus is whether a window's main menu is the app's, as on macOS;
// tests replace it.
var macMenus = runtime.GOOS == "darwin"
