package ui

import (
	"unicode/utf8"

	"github.com/egoist/mygo/internal/text"
)

// MaxRunes keeps the user from making the input's text longer than n
// runes, as MaxLength does in UTF-16 units, and cuts a composition to the
// room left as it shows, so what shows is what commits: Telex composing
// "việt" in two places shows "vi". n <= 0 means no limit; MaxLength
// counts in UTF-16 units again.
func (t *TextInputElement) MaxRunes(n int) *TextInputElement {
	t.ed.maxLen, t.ed.runeLimit = n, true
	return t
}

// markedRoom returns a composition s cut to the room MaxRunes leaves.
func (ed *textEdit) markedRoom(s string) string {
	if !ed.runeLimit || ed.maxLen <= 0 {
		return s
	}
	return toRoom(s, ed.maxLen-ed.n())
}

// toRoom returns s cut to at most room runes, back to the end of its last
// whole grapheme: a letter keeps its accents or goes with them.
func toRoom(s string, room int) string {
	if room <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= room {
		return s
	}
	runes := []rune(s)
	var b text.Boundaries
	b.Reset(runes)
	return string(runes[:b.PrevGrapheme(room+1)])
}
