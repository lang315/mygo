package widget

import (
	"strconv"
	"strings"
	"unicode"
)

// SetFillHandle makes the grid choose cells (SelectCells) and gives the block a
// handle in its last cell's corner, as Excel's: dragged up or down it fills the
// rows it reaches from the block's, column by column. Numbers a step apart go on
// by that step ("10", "20", then "30"), a text that ends in a number counts on
// ("INV-008", then "INV-009"), and anything else repeats. The cells are written as
// PasteCells writes them: whole or not at all, and those that do not edit keep
// what they hold. A read-only grid (SetReadOnly) has no handle.
func (t *DataGridViewWidget[T, K]) SetFillHandle(on bool) *DataGridViewWidget[T, K] {
	if on {
		t.SelectCells()
	}
	t.change(func() {
		switch {
		case on:
			t.enableEdit()
			t.cells.fill = t.fillFrame
		case t.cells != nil:
			t.cells.fill = nil
		}
		t.remade()
	})
	return t
}

// fillFrame is cellChoosing's fill.
func (t *DataGridViewWidget[T, K]) fillFrame(f *gridFrame[T, K]) {
	if t.ReadOnly() {
		return
	}
	f.tb.FillHandle(func(from, to []lineKey[K], down bool) {
		t.change(func() { t.fillCells(from, to, down) })
		t.flushEdit()
	})
}

// fillCells writes the block's columns in the rows to, going away from the rows
// from, which are in the order shown, down or up. Under mu, in change.
func (t *DataGridViewWidget[T, K]) fillCells(from, to []lineKey[K], down bool) {
	if t.ed().readOnly || t.commitEditLocked(nil) != nil {
		return
	}
	cols := t.blockColumns()
	filled := make([][]string, len(cols))
	for j, ci := range cols {
		var texts []string
		for _, l := range from {
			if i, there := t.src.index[l.k]; there {
				texts = append(texts, t.editText(&t.src.rows[i], ci))
			}
		}
		if len(texts) == 0 {
			return
		}
		filled[j] = fillSeries(texts, len(to), down)
	}
	var writes []cellWrite[K]
	for i, l := range to {
		for j, ci := range cols {
			writes = append(writes, cellWrite[K]{l.k, ci, filled[j][i]})
		}
	}
	t.writeCells(writes, "Nothing was filled: ")
}

// fillSeries returns the n texts that go on from those of from, in the order
// shown: after the last, or before the first when not down, going away from it.
func fillSeries(from []string, n int, down bool) []string {
	texts := make([]string, n)
	first, last, step, ok := countOn(from)
	ok = ok && max(step, -step) < 1e18/int64(n+1) // or it would overflow
	for i := range texts {
		switch {
		case ok && down:
			texts[i] = last.plus(step * int64(i+1))
		case ok:
			texts[i] = first.plus(-step * int64(i+1))
		case down:
			texts[i] = from[i%len(from)]
		default:
			texts[i] = from[len(from)-1-i%len(from)]
		}
	}
	return texts
}

// countOn returns the first and the last number of texts, and the step they are
// all apart, 1 for one text that ends in a number. It reports false for texts
// that do not count on, as a number alone, which repeats.
func countOn(texts []string) (first, last countedText, step int64, ok bool) {
	var like countedText // what they share
	all := make([]countedText, len(texts))
	for i, s := range texts {
		c, ok := parseCounted(s)
		if i == 0 {
			like.before, like.after = c.before, c.after
		}
		if c.point != 0 && like.point == 0 {
			like.point = c.point
		}
		if !ok || c.before != like.before || c.after != like.after || c.point != 0 && c.point != like.point {
			return first, last, 0, false
		}
		like.decimals, like.width = max(like.decimals, c.decimals), max(like.width, c.width)
		all[i] = c
	}
	for i := range all {
		c := &all[i]
		if c.decimals != like.decimals && like.decimals == 3 {
			return first, last, 0, false // "1.234" beside "567" is a thousand and more
		}
		for ; c.decimals < like.decimals; c.decimals++ {
			if c.value *= 10; max(c.value, -c.value) >= 1e15 {
				return first, last, 0, false
			}
		}
		c.point, c.width = like.point, like.width
	}
	first, last = all[0], all[len(all)-1]
	if len(all) == 1 {
		return first, last, 1, first.after == "" && strings.ContainsFunc(first.before, unicode.IsLetter)
	}
	step = all[1].value - all[0].value
	for i := 1; i < len(all); i++ {
		if all[i].value-all[i-1].value != step {
			return first, last, 0, false
		}
	}
	return first, last, step, true
}

// countedText is a text by its last number: value with decimals digits after
// point, padded with zeros to width digits.
type countedText struct {
	before, after string
	value         int64
	decimals      int
	point         byte
	width         int
}

// parseCounted returns s with its last number apart, and false when it holds
// none, or one of more digits than count safely, or others that make it no
// count, as a date's or those of "1.234.567". A text that begins with a word may
// hold others ("INV-2024-008"), and its number has no decimals ("v1.9").
func parseCounted(s string) (c countedText, ok bool) {
	const digits = "0123456789"
	end := strings.LastIndexAny(s, digits) + 1
	if end == 0 {
		return c, false
	}
	at := len(strings.TrimRight(s[:end], digits))
	number := s[at:end]
	if c.after = s[end:]; !strings.ContainsFunc(s[:at], unicode.IsLetter) {
		if whole := at - 1; whole > 0 && (s[whole] == '.' || s[whole] == ',') {
			if from := len(strings.TrimRight(s[:whole], digits)); from < whole {
				c.point, c.decimals = s[whole], len(number)
				at, number = from, s[from:whole]+number
			}
		}
		if strings.ContainsAny(s[:at], digits) {
			return c, false
		}
	}
	if len(number) > 15 {
		return c, false
	}
	if whole := len(number) - c.decimals; whole > 1 && number[0] == '0' {
		c.width = whole
	}
	c.before = s[:at]
	c.value, _ = strconv.ParseInt(number, 10, 64) // at most 15 digits
	if c.before == "-" {
		c.before, c.value = "", -c.value
	}
	return c, true
}

// plus returns the text with its number n larger, in units of its last decimal.
func (c countedText) plus(n int64) string {
	v := c.value + n
	minus := ""
	if v < 0 {
		v = -v
		if !strings.ContainsFunc(c.before, unicode.IsLetter) { // "A1", "A0", then "A1" again, as Excel
			minus = "-"
		}
	}
	s := strconv.FormatInt(v, 10)
	if pad := max(c.width, 1) + c.decimals - len(s); pad > 0 {
		s = strings.Repeat("0", pad) + s
	}
	if c.decimals > 0 {
		whole := len(s) - c.decimals
		s = s[:whole] + string(c.point) + s[whole:]
	}
	return c.before + minus + s + c.after
}
