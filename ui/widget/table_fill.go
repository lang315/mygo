package widget

import (
	"strconv"
	"strings"
	"unicode"
)

// SetFillHandle makes the grid choose cells (SelectCells) and gives the block a
// handle in its last cell's corner, as Excel's: dragged up or down it fills the
// rows it reaches from the block's, column by column. Numbers a step apart go on
// by that step ("10", "20", then "30"), a number in a text counts on ("INV-008",
// then "INV-009"), and anything else repeats. The cells are written as PasteCells
// writes them: whole or not at all, and those that do not edit keep what they
// hold. A read-only grid (SetReadOnly) fills nothing.
func (t *DataGridViewWidget[T, K]) SetFillHandle(on bool) *DataGridViewWidget[T, K] {
	t.SelectCells()
	t.change(func() {
		t.enableEdit()
		t.cells.fill = nil
		if on {
			t.cells.fill = t.fillFrame
		}
		t.remade()
	})
	return t
}

// fillFrame is cellChoosing's fill.
func (t *DataGridViewWidget[T, K]) fillFrame(f *gridFrame[T, K]) {
	f.tb.FillHandle(func(from, to []lineKey[K]) {
		t.change(func() { t.fillCells(from, to) })
		t.flushEdit()
	})
}

// fillCells writes the block's columns in the rows to, going away from the rows
// from, which are in the order shown. Under mu, in change.
func (t *DataGridViewWidget[T, K]) fillCells(from, to []lineKey[K]) {
	if t.ed().readOnly || t.commitEditLocked(nil) != nil {
		return
	}
	cols := t.blockColumns()
	down := t.positionOf(to[0].k) > t.positionOf(from[0].k)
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
// all apart, 1 for one number in a text. It reports false for texts that do not
// count on, as a number alone, which repeats.
func countOn(texts []string) (first, last countedText, step int64, ok bool) {
	decimals, width := 0, 0
	all := make([]countedText, len(texts))
	for i, s := range texts {
		if all[i], ok = parseCounted(s); !ok {
			return
		}
		decimals, width = max(decimals, all[i].decimals), max(width, all[i].width)
	}
	for i := range all {
		c, a := &all[i], &all[0]
		if c.before != a.before || c.after != a.after {
			return first, last, 0, false
		}
		if c.decimals != decimals {
			// "1.234" beside "567" is a thousand and more, not a decimal.
			if decimals == 3 || c.decimals != 0 && a.decimals != 0 && c.point != a.point {
				return first, last, 0, false
			}
			for ; c.decimals < decimals; c.decimals++ {
				c.value *= 10
			}
		}
		c.width = width
		if c.point == 0 {
			c.point = all[len(all)-1].point
		}
		if c.point == 0 {
			c.point = a.point
		}
		if i > 0 && a.point != 0 && c.point != a.point {
			return first, last, 0, false
		}
	}
	first, last, step = all[0], all[len(all)-1], 1
	if len(all) == 1 {
		return first, last, step, strings.ContainsFunc(texts[0], unicode.IsLetter)
	}
	step = all[1].value - all[0].value
	for i := 1; i < len(all); i++ {
		if all[i].value-all[i-1].value != step {
			return first, last, 0, false
		}
	}
	return first, last, step, true
}

// countedText is a text holding one number: value with decimals digits after
// point, padded with zeros to width digits.
type countedText struct {
	before, after string
	value         int64
	decimals      int
	point         byte
	width         int
}

// parseCounted returns s with its number apart, and false when it holds none, or
// more than one, as a date does, or one of more digits than count safely.
func parseCounted(s string) (c countedText, ok bool) {
	const digits = "0123456789"
	at := strings.IndexAny(s, digits)
	if at < 0 {
		return c, false
	}
	n := len(s[at:]) - len(strings.TrimLeft(s[at:], digits))
	number, rest := s[at:at+n], s[at+n:]
	if number[0] == '0' && n > 1 {
		c.width = n
	}
	if len(rest) > 1 && (rest[0] == '.' || rest[0] == ',') {
		if d := len(rest[1:]) - len(strings.TrimLeft(rest[1:], digits)); d > 0 {
			c.point, c.decimals = rest[0], d
			number, rest = number+rest[1:1+d], rest[1+d:]
		}
	}
	if strings.ContainsAny(rest, digits) || len(number) > 15 {
		return c, false
	}
	c.before, c.after = s[:at], rest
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
		if c.before == "" { // "A-1", then "A-0" and "A-1" again, as Excel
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
