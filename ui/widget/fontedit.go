package widget

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// FontEditWidget is a field that picks a font family from a drop-down of
// ui.FontFamilies, each name drawn in its own family, with a search box
// whose typing filters them: the families that start with what is typed
// first, then those that hold it (DevExpress's FontEdit).
type FontEditWidget struct {
	common[FontEditWidget]
	family   string
	fixed    bool
	fixes    int // how many times fixed changed: the rows of before are stale
	onChange func()
	families func() []ui.FontFamily // ui.FontFamilies, read at the first open
	all      []ui.FontFamily        // what families gave, sorted; nil until then
	open     mirror[bool]
	drop     searchDrop
}

// FontEdit makes an empty font family field. The families are read when
// its drop-down first opens.
func FontEdit() *FontEditWidget {
	f := &FontEditWidget{families: ui.FontFamilies}
	f.drop = searchDrop{
		b: &f.core, open: &f.open,
		value: func() string { return f.family },
		ver:   func() int { return f.fixes },
		match: f.matching,
		first: func(q string, rows []int) int {
			switch {
			case q != "" && len(rows) > 0:
				return 0 // Enter picks the first match
			case q == "":
				for j, i := range rows {
					if strings.EqualFold(f.all[i].Name, f.family) { // without regard to case, as the text system does
						return j
					}
				}
			}
			return -1
		},
		pick: f.pick,
		cells: func(i int) {
			mu.Lock()
			name := f.all[i].Name // all never changes once read
			mu.Unlock()
			ui.Text(name).Style(style.Font(name), style.SingleLine(true))
		},
		width: func(c *ui.Context) float32 { return c.Theme().Space(60) },
	}
	f.init(f)
	f.lookAs(skinhook.KindField)
	f.control = true // as high as a TextBox
	return f
}

// Family returns the family chosen.
func (f *FontEditWidget) Family() string { mu.Lock(); defer mu.Unlock(); return f.family }

// SetFamily sets the family, without running OnChange. A family the system
// lacks keeps its name, drawn in the default face.
func (f *FontEditWidget) SetFamily(name string) *FontEditWidget {
	f.change(func() { f.family = name })
	return f
}

// SetFixedPitchOnly lists only monospaced families, as FontDialog's
// SetFixedPitchOnly. It does not change the family chosen.
func (f *FontEditWidget) SetFixedPitchOnly(on bool) *FontEditWidget {
	f.change(func() {
		if on != f.fixed {
			f.fixed = on
			f.fixes++
		}
	})
	return f
}

// OnChange runs fn, on the event goroutine, after the user picks a family
// other than the one chosen. A setter does not run it.
func (f *FontEditWidget) OnChange(fn func()) *FontEditWidget {
	f.change(func() { f.onChange = fn })
	return f
}

func (f *FontEditWidget) build(c *ui.Context) ui.Element {
	return f.editFrame(c, func() { f.drop.build(c) }) // the chevron stops before the error mark
}

// matching returns the indexes in all of the families listed (monospaced
// ones alone with fixed pitch only) that start with q, case ignored, then
// of those that hold it; all of them for an empty q. It reads the families
// the first time. Under mu.
func (f *FontEditWidget) matching(q string) []int {
	if f.all == nil {
		f.all = sortFamilies(f.families())
	}
	var starts, holds []int
	lq := strings.ToLower(q)
	for i, fam := range f.all {
		switch {
		case f.fixed && !fam.Monospaced:
		case hasFoldedPrefix(fam.Name, q):
			starts = append(starts, i)
		case q != "" && strings.Contains(strings.ToLower(fam.Name), lq):
			holds = append(holds, i)
		}
	}
	return append(starts, holds...)
}

// pick chooses the family of index i in all, as the user did, with the
// rows of version v, and returns OnChange's run and the binding's write if
// that changed the family. Under mu.
func (f *FontEditWidget) pick(v, i int) func() {
	if v != f.fixes || i >= len(f.all) {
		return nil
	}
	name := f.all[i].Name
	if name == f.family {
		return nil
	}
	f.family = name
	f.changed()
	h, write := f.onChange, f.bound.write
	if h == nil && write == nil {
		return nil
	}
	return func() {
		if h != nil {
			h()
		}
		if write != nil {
			write(name)
		}
	}
}

// sortFamilies sorts fs as ui.FontFamilies does: the registered families
// first, then the rest, each without regard to case.
func sortFamilies(fs []ui.FontFamily) []ui.FontFamily {
	fs = slices.Clone(fs)
	slices.SortStableFunc(fs, func(a, b ui.FontFamily) int {
		if a.Registered != b.Registered {
			if a.Registered {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	if fs == nil {
		fs = []ui.FontFamily{} // read: not read again
	}
	return fs
}

func (f *FontEditWidget) bindValue() string  { return f.Family() }
func (f *FontEditWidget) bindApply(v string) { f.SetFamily(v) }

// hasFoldedPrefix reports whether s starts with prefix, without regard to
// case, by runes: "đ" and "Đ" match.
func hasFoldedPrefix(s, prefix string) bool {
	r, p := []rune(s), []rune(prefix)
	if len(r) < len(p) {
		return false
	}
	return strings.EqualFold(string(r[:len(p)]), prefix)
}
