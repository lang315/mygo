package ui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
)

// OnEdit rewrites the user's edits, a text it leaves as it was refuses the
// edit, CaretLimit holds the caret, and a composition over a selection
// leaves the selection to its commit.
func TestTextInputOnEditAndCaretLimit(t *testing.T) {
	value := NewSignal("")
	var edits []TextEdit
	changes := 0
	tt := NewTester(func() {
		in := TextInput(value)
		in.Label("field").Style(style.Width(250))
		in.OnEdit(func(e TextEdit) (string, int, bool) {
			edits = append(edits, e)
			if strings.ContainsAny(e.Insert, "0123456789") {
				return e.Text, e.Caret, true // refused
			}
			r := []rune(e.Text)
			out := string(r[:e.Start]) + strings.ToUpper(e.Insert) + string(r[e.End:])
			return out, e.Start + len([]rune(e.Insert)), true
		}).
			CaretLimit(func(text string) int { return max(len([]rune(text))-1, 0) }).
			OnChange(func() { changes++ })
	}, 300, 200)
	tt.Focus("field")
	ed := editOf(t, tt, "field")
	tt.Type("abc")
	if value.Peek() != "ABC" || changes == 0 {
		t.Fatalf("typed abc: %q (%d changes)", value.Peek(), changes)
	}
	n := changes
	tt.Type("1")
	if value.Peek() != "ABC" || changes != n {
		t.Fatalf("a refused edit: %q (%d changes, want %d)", value.Peek(), changes, n)
	}
	tt.Key(0, KeyLeft)
	tt.Key(0, KeyEnd)
	if ed.caret != 2 {
		t.Fatalf("End went to %d, want the limit 2", ed.caret)
	}
	tt.Key(0, KeyLeft)
	tt.Key(Shift, KeyRight) // B selected
	tt.Compose("1", 1)
	if value.Peek() != "ABC" {
		t.Fatalf("composing over the selection: %q", value.Peek())
	}
	tt.Type("1")
	if value.Peek() != "ABC" {
		t.Fatalf("a refused commit over the selection: %q", value.Peek())
	}
	if e := edits[len(edits)-1]; e.Start != 1 || e.End != 2 || e.Insert != "1" {
		t.Fatalf("the commit's edit %+v, want 1..2 by 1", e)
	}
}

// Every way the user edits reaches OnEdit: a selection deleted with
// Backspace or Delete, cut, a paste over it, and an input method's
// composition through the platform's client, which keeps the selection
// for its commit.
func TestTextInputOnEditSeesEveryEdit(t *testing.T) {
	value := NewSignal("")
	var edits []TextEdit
	tt := NewTester(func() {
		in := TextInput(value)
		in.Label("field").Style(style.Width(250))
		in.OnEdit(func(e TextEdit) (string, int, bool) {
			edits = append(edits, e)
			if e.Insert == "" && e.Start != e.End {
				return e.Text, e.Caret, true // deletions refused
			}
			r := []rune(e.Text)
			return string(r[:e.Start]) + strings.ToUpper(e.Insert) + string(r[e.End:]), e.Start + len([]rune(e.Insert)), true
		})
	}, 300, 200)
	tt.Focus("field")
	tt.Type("abcd")
	selectB := func() {
		tt.Key(Cmd, KeyA)
		tt.Key(0, KeyLeft)
		tt.Key(0, KeyRight)
		tt.Key(Shift, KeyRight)
	}
	for _, del := range []struct {
		name string
		mods Modifiers
		key  Key
	}{{"Backspace", 0, KeyBackspace}, {"Delete", 0, KeyDelete}, {"cut", Cmd, KeyX}} {
		selectB()
		n := len(edits)
		tt.Key(del.mods, del.key)
		if value.Peek() != "ABCD" || len(edits) != n+1 {
			t.Fatalf("%s of the selection: %q, %d edits seen, want ABCD and %d", del.name, value.Peek(), len(edits), n+1)
		}
		if e := edits[n]; e.Start != 1 || e.End != 2 || e.Insert != "" {
			t.Fatalf("%s: OnEdit saw %+v", del.name, e)
		}
	}
	selectB()
	tt.SetClipboard("xy")
	tt.Key(Cmd, KeyV)
	if value.Peek() != "AXYCD" {
		t.Fatalf("a paste over the selection: %q", value.Peek())
	}
	selectB()
	c := tt.TextInputState().Client
	n := len(edits)
	c.SetMarkedText(nil, "e", TextInputRange{Start: 1, End: 1})
	tt.Frame()
	if value.Peek() != "AXYCD" || len(edits) != n {
		t.Fatalf("marking text over the selection: %q, edits %+v", value.Peek(), edits[n:])
	}
	c.ReplaceText(nil, "é")
	tt.Frame()
	if value.Peek() != "AÉYCD" {
		t.Fatalf("the commit over the selection: %q", value.Peek())
	}
}

// An input method's explicit range, while an input whose OnEdit rewrites
// composes beside the selection its commit replaces, is a range of the text
// with both: Telex's "aa" over a selection makes "â" in its place, forward or
// backward, and a range before or after both replaces what it names. With no
// selection the input composes as any. One undo takes it all back.
func TestTextInputOnEditExplicitRangeOverSelection(t *testing.T) {
	type edit struct {
		text, insert string
		start, end   int
	}
	for _, c := range []struct {
		name       string
		text       string
		anchor, at int  // the selection: anchor, caret
		mark       bool // SetMarkedText then the commit, else ReplaceText
		r          TextInputRange
		with, want string
		caret      int
		edits      []edit
	}{
		{"marked forward", "abc", 0, 3, true, TextInputRange{Start: 3, End: 4}, "â", "â", 1,
			[]edit{{"abc", "a", 0, 3}, {"a", "", 0, 1}, {"", "â", 0, 0}}},
		{"replaced forward", "abc", 0, 3, false, TextInputRange{Start: 3, End: 4}, "â", "â", 1,
			[]edit{{"abc", "a", 0, 3}, {"a", "â", 0, 1}}},
		{"marked backward", "abc", 3, 0, true, TextInputRange{Start: 0, End: 1}, "â", "â", 1,
			[]edit{{"abc", "a", 0, 3}, {"a", "", 0, 1}, {"", "â", 0, 0}}},
		{"replaced backward", "abc", 3, 0, false, TextInputRange{Start: 0, End: 1}, "â", "â", 1,
			[]edit{{"abc", "a", 0, 3}, {"a", "â", 0, 1}}},
		{"marked forward, text around", "xabcy", 1, 4, true, TextInputRange{Start: 4, End: 5}, "â", "xây", 2,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "", 1, 2}, {"xy", "â", 1, 1}}},
		{"replaced forward, text around", "xabcy", 1, 4, false, TextInputRange{Start: 4, End: 5}, "â", "xây", 2,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "â", 1, 2}}},
		{"marked backward, text around", "xabcy", 4, 1, true, TextInputRange{Start: 1, End: 2}, "â", "xây", 2,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "", 1, 2}, {"xy", "â", 1, 1}}},
		{"replaced backward, text around", "xabcy", 4, 1, false, TextInputRange{Start: 1, End: 2}, "â", "xây", 2,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "â", 1, 2}}},
		{"before the selection, forward", "xabcy", 1, 4, false, TextInputRange{Start: 0, End: 1}, "z", "zay", 1,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "z", 0, 1}}},
		{"before the selection, backward", "xabcy", 4, 1, false, TextInputRange{Start: 0, End: 1}, "z", "zay", 1,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "z", 0, 1}}},
		{"after both, forward", "xabcy", 1, 4, false, TextInputRange{Start: 5, End: 6}, "z", "xaz", 3,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "z", 2, 3}}},
		{"after both, backward", "xabcy", 4, 1, false, TextInputRange{Start: 5, End: 6}, "z", "xaz", 3,
			[]edit{{"xabcy", "a", 1, 4}, {"xay", "z", 2, 3}}},
		{"no selection, marked", "xy", 1, 1, true, TextInputRange{Start: 1, End: 2}, "â", "xây", 2,
			[]edit{{"xy", "â", 1, 1}}},
		{"no selection, replaced", "xy", 1, 1, false, TextInputRange{Start: 1, End: 2}, "â", "xây", 2,
			[]edit{{"xy", "â", 1, 1}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			value := NewSignal(c.text)
			var edits []edit
			tt := NewTester(func() {
				in := TextInput(value)
				in.Label("field").Style(style.Width(250))
				in.OnEdit(func(e TextEdit) (string, int, bool) {
					edits = append(edits, edit{e.Text, e.Insert, e.Start, e.End})
					r := []rune(e.Text)
					return string(r[:e.Start]) + e.Insert + string(r[e.End:]), e.Start + len([]rune(e.Insert)), true
				})
			}, 300, 200)
			tt.Focus("field")
			tt.Key(Cmd, KeyA)
			tt.Key(0, KeyLeft)
			for range c.anchor {
				tt.Key(0, KeyRight)
			}
			for range c.at - c.anchor {
				tt.Key(Shift, KeyRight)
			}
			for range c.anchor - c.at {
				tt.Key(Shift, KeyLeft)
			}
			cl := tt.TextInputState().Client
			cl.SetMarkedText(nil, "a", TextInputRange{Start: 1, End: 1})
			tt.Frame()
			if m, ok := cl.MarkedRange(); !ok || m != (TextInputRange{Start: c.at, End: c.at + 1}) {
				t.Fatalf("marked %v %v, want at the caret %d", m, ok, c.at)
			}
			if c.mark {
				cl.SetMarkedText(&c.r, c.with, TextInputRange{Start: 1, End: 1})
				tt.Frame()
				cl.ReplaceText(nil, c.with)
			} else {
				cl.ReplaceText(&c.r, c.with)
			}
			tt.Frame()
			if got := value.Peek(); got != c.want {
				t.Fatalf("text %q, want %q", got, c.want)
			}
			if s := cl.Selection().Range; s != (TextInputRange{Start: c.caret, End: c.caret}) {
				t.Errorf("selection %v, want the caret at %d", s, c.caret)
			}
			if !slices.Equal(edits, c.edits) {
				t.Errorf("OnEdit saw %+v, want %+v", edits, c.edits)
			}
			tt.Key(Cmd, KeyZ)
			if got := value.Peek(); got != c.text {
				t.Errorf("one undo: %q, want %q", got, c.text)
			}
		})
	}
}

// What the user selected is never removed by letters a rewriting input
// refused: a field of digits keeps its selection through Telex's "aa", an
// input that refuses "a" but takes "â" replaces the selection with "â", and
// "a" committed over a selected "a", the same text but taken, is replaced by
// "â" as any.
func TestTextInputOnEditRefusedCommitOverSelection(t *testing.T) {
	refuse := map[string]func(insert string) bool{
		"digits": func(s string) bool { return strings.Trim(s, "0123456789") != "" },
		"a":      func(s string) bool { return s == "a" },
		"none":   func(string) bool { return false },
	}
	type selection struct{ anchor, at int }
	for _, c := range []struct {
		name, text, refuse string
		sel                selection
		want               string
		after              selection // the selection after it
	}{
		{"digits forward", "123", "digits", selection{0, 3}, "123", selection{0, 3}},
		{"digits backward", "123", "digits", selection{3, 0}, "123", selection{3, 0}},
		{"digits forward, text around", "x123y", "digits", selection{1, 4}, "x123y", selection{1, 4}},
		{"digits backward, text around", "x123y", "digits", selection{4, 1}, "x123y", selection{4, 1}},
		{"first letter refused forward", "123", "a", selection{0, 3}, "â", selection{1, 1}},
		{"first letter refused backward", "123", "a", selection{3, 0}, "â", selection{1, 1}},
		{"first letter refused, text around", "x123y", "a", selection{4, 1}, "xây", selection{2, 2}},
		{"the same text taken forward", "a", "none", selection{0, 1}, "â", selection{1, 1}},
		{"the same text taken backward", "a", "none", selection{1, 0}, "â", selection{1, 1}},
	} {
		for _, mark := range []bool{true, false} {
			name := c.name + ", replaced"
			if mark {
				name = c.name + ", marked"
			}
			t.Run(name, func(t *testing.T) {
				value := NewSignal(c.text)
				tt := NewTester(func() {
					in := TextInput(value)
					in.Label("field").Style(style.Width(250))
					in.OnEdit(func(e TextEdit) (string, int, bool) {
						if refuse[c.refuse](e.Insert) {
							return e.Text, e.Caret, true
						}
						r := []rune(e.Text)
						return string(r[:e.Start]) + e.Insert + string(r[e.End:]), e.Start + len([]rune(e.Insert)), true
					})
				}, 300, 200)
				tt.Focus("field")
				tt.Key(Cmd, KeyA)
				tt.Key(0, KeyLeft)
				for range c.sel.anchor {
					tt.Key(0, KeyRight)
				}
				for range c.sel.at - c.sel.anchor {
					tt.Key(Shift, KeyRight)
				}
				for range c.sel.anchor - c.sel.at {
					tt.Key(Shift, KeyLeft)
				}
				cl := tt.TextInputState().Client
				cl.SetMarkedText(nil, "a", TextInputRange{Start: 1, End: 1})
				tt.Frame()
				r, ok := cl.MarkedRange()
				if !ok {
					t.Fatal("nothing marked")
				}
				if mark {
					cl.SetMarkedText(&r, "â", TextInputRange{Start: 1, End: 1})
					tt.Frame()
					cl.ReplaceText(nil, "â")
				} else {
					cl.ReplaceText(&r, "â")
				}
				tt.Frame()
				if got := value.Peek(); got != c.want {
					t.Fatalf("text %q, want %q", got, c.want)
				}
				lo, hi := min(c.after.anchor, c.after.at), max(c.after.anchor, c.after.at)
				if s := cl.Selection().Range; s != (TextInputRange{Start: lo, End: hi}) {
					t.Errorf("selection %v, want %d..%d", s, lo, hi)
				}
				if c.want != c.text {
					tt.Key(Cmd, KeyZ)
					if got := value.Peek(); got != c.text {
						t.Errorf("one undo: %q, want %q", got, c.text)
					}
				}
			})
		}
	}
}

// A commit taken with the text it replaces ("ab" over a selected "ab") is no
// refusal, though the text is as it was: a range of part of the composition
// is that part of the text, not the whole selection.
func TestTextInputOnEditSameTextCommitOverSelection(t *testing.T) {
	for _, c := range []struct {
		name       string
		anchor, at int
		r          TextInputRange // the composition's "b"
	}{
		{"forward", 0, 2, TextInputRange{Start: 3, End: 4}},
		{"backward", 2, 0, TextInputRange{Start: 1, End: 2}},
	} {
		for _, mark := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s marked %v", c.name, mark), func(t *testing.T) {
				value := NewSignal("ab")
				tt := NewTester(func() {
					in := TextInput(value)
					in.Label("field").Style(style.Width(250))
					in.OnEdit(func(e TextEdit) (string, int, bool) {
						r := []rune(e.Text)
						return string(r[:e.Start]) + e.Insert + string(r[e.End:]), e.Start + len([]rune(e.Insert)), true
					})
				}, 300, 200)
				tt.Focus("field")
				tt.Key(Cmd, KeyA)
				tt.Key(0, KeyLeft)
				for range c.anchor {
					tt.Key(0, KeyRight)
				}
				for range c.at - c.anchor {
					tt.Key(Shift, KeyRight)
				}
				for range c.anchor - c.at {
					tt.Key(Shift, KeyLeft)
				}
				cl := tt.TextInputState().Client
				cl.SetMarkedText(nil, "ab", TextInputRange{Start: 2, End: 2})
				tt.Frame()
				if mark {
					cl.SetMarkedText(&c.r, "c", TextInputRange{Start: 1, End: 1})
					tt.Frame()
					cl.ReplaceText(nil, "c")
				} else {
					cl.ReplaceText(&c.r, "c")
				}
				tt.Frame()
				if got := value.Peek(); got != "ac" {
					t.Fatalf("text %q, want ac", got)
				}
				if s := cl.Selection().Range; s != (TextInputRange{Start: 2, End: 2}) {
					t.Errorf("selection %v, want the caret at 2", s)
				}
				tt.Key(Cmd, KeyZ)
				if got := value.Peek(); got != "ab" {
					t.Errorf("one undo: %q, want ab", got)
				}
			})
		}
	}
}
