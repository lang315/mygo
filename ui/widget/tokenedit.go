package widget

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/widget/internal/skinhook"
)

// TokenEditWidget is a field of tokens, as of tags: each shows as a chip
// with a button taking it out, before an input where Enter or a comma adds
// what was typed, and Backspace while it is empty takes out the last.
type TokenEditWidget struct {
	common[TokenEditWidget]
	tokens      []string // replaced, never written: a window may read the old one
	sets        int      // counts the changes of tokens, which the windows follow
	suggestions []string
	only        bool // SetSuggestionsOnly
	placeholder string
	onChange    func()
}

// TokenEdit makes an empty token field; the suggestions containing what is
// typed show below it, those not already tokens.
func TokenEdit(suggestions ...string) *TokenEditWidget {
	t := &TokenEditWidget{suggestions: suggestions}
	t.init(t)
	t.lookAs(skinhook.KindField)
	t.control, t.names = true, true
	return t
}

// Tokens returns the tokens, in order: a copy.
func (t *TokenEditWidget) Tokens() []string {
	mu.Lock()
	defer mu.Unlock()
	return slices.Clone(t.tokens)
}

// SetTokens replaces the tokens, each trimmed, leaving out blanks and
// repeats, as the user's typing does. It does not run OnChange.
func (t *TokenEditWidget) SetTokens(tokens ...string) *TokenEditWidget {
	var v []string
	for _, s := range tokens {
		if s = strings.TrimSpace(s); s != "" && !slices.Contains(v, s) {
			v = append(v, s)
		}
	}
	t.change(func() { t.tokens = v; t.sets++ })
	return t
}

// SetSuggestions replaces the suggestions.
func (t *TokenEditWidget) SetSuggestions(s ...string) *TokenEditWidget {
	t.change(func() { t.suggestions = s })
	return t
}

// SetSuggestionsOnly makes the field take only tokens that are suggestions.
func (t *TokenEditWidget) SetSuggestionsOnly(on bool) *TokenEditWidget {
	t.change(func() { t.only = on })
	return t
}

// SetPlaceholder sets the text shown while there is no token and no text.
func (t *TokenEditWidget) SetPlaceholder(s string) *TokenEditWidget {
	t.change(func() { t.placeholder = s })
	return t
}

// OnChange runs fn after each change of the tokens by the user.
func (t *TokenEditWidget) OnChange(fn func()) *TokenEditWidget {
	t.change(func() { t.onChange = fn })
	return t
}

// shownTokens is the field in a window: the tokens its ui edits, and given,
// what they were as ui got them, which tells what the user added. On the
// window's thread.
type shownTokens struct {
	t     *TokenEditWidget
	s     *ui.Signal[[]string]
	given []string
}

// commit takes the tokens the user changed, in ui's OnChange callback, and
// posts OnChange, then the binding's write. Where a setter changed the tokens
// since the window took them, as before a click on a chip it still showed, what
// the user added and took out is done to the setter's.
func (f *shownTokens) commit() {
	t, shown := f.t, f.s.Peek()
	var (
		h     func()
		write func(any)
		v     []string
	)
	changed := false
	locked(func() {
		if t.only {
			shown = t.keepSuggestions(f.given, shown)
		}
		if !slices.Equal(t.tokens, f.given) {
			was := shown
			shown = slices.DeleteFunc(slices.Clone(t.tokens), func(s string) bool { return slices.Contains(f.given, s) && !slices.Contains(was, s) })
			for _, s := range was {
				if !slices.Contains(f.given, s) && !slices.Contains(shown, s) {
					shown = append(shown, s)
				}
			}
		}
		if changed = !slices.Equal(t.tokens, shown); changed {
			t.tokens = slices.Clone(shown)
			t.sets++
			t.changed()
		}
		h, write = t.onChange, t.bound.write
		if changed && write != nil {
			v = slices.Clone(t.tokens) // set's own
		}
	})
	f.given = shown
	if !slices.Equal(shown, f.s.Peek()) {
		f.s.Set(shown)
	}
	if !changed || (h == nil && write == nil) {
		return
	}
	Post(func() {
		if h != nil {
			h()
		}
		if write != nil {
			write(v)
		}
	})
}

// keepSuggestions returns shown with what the user added to it (what given
// has not) turned into the suggestion it equals, in its spelling, the very
// spelling first, then ignoring case, and without what is none or then a
// repeat. Under mu.
func (t *TokenEditWidget) keepSuggestions(given, shown []string) []string {
	out := make([]string, 0, len(shown))
	for _, s := range shown {
		if !slices.Contains(given, s) {
			i := slices.Index(t.suggestions, s)
			if i < 0 {
				i = slices.IndexFunc(t.suggestions, func(g string) bool { return strings.EqualFold(g, s) })
			}
			if i < 0 || slices.Contains(out, t.suggestions[i]) {
				continue
			}
			s = t.suggestions[i]
		}
		out = append(out, s)
	}
	return out
}

// pasted takes a paste of several lines, as a list of IDs, as a token a line,
// in ui's OnPaste: each line trimmed, blanks and repeats left out. A paste of
// one line is text, as typed.
func (f *shownTokens) pasted(s string) bool {
	s = strings.ReplaceAll(s, "\r", "\n") // CRLF too: the empty line it leaves is dropped
	if !strings.Contains(s, "\n") {
		return false
	}
	shown := slices.Clone(f.s.Peek())
	for line := range strings.SplitSeq(s, "\n") {
		if line = strings.TrimSpace(line); line != "" && !slices.Contains(shown, line) {
			shown = append(shown, line)
		}
	}
	f.s.Set(shown)
	f.commit()
	return true
}

func (t *TokenEditWidget) build(c *ui.Context) ui.Element {
	f := &shownTokens{t: t, s: ui.NewSignalFunc([]string(nil), slices.Equal)}
	ui.Watch(read(&t.core, func() int { return t.sets }), func(int, int) {
		mu.Lock()
		f.given = t.tokens
		mu.Unlock()
		f.s.Set(f.given)
	})
	el := ui.TokenField(f.s, read(&t.core, func() []string { return t.suggestions })).ListAll().AddTogether()
	in := el.Input()
	ui.Watch(read(&t.core, func() bool { return len(t.suggestions) > 0 }), func(on, _ bool) {
		if on {
			in.Role(ui.RoleComboBox)
		} else { // nothing to suggest: a text field to assistive technology
			in.Role(ui.RoleTextField)
		}
	})
	t.takesFocus(in.Element)
	in.Label(read(&t.core, func() string { return t.accName })) // "" leaves the name to its row of Fields
	in.ContentWidth(inputWidth - 4)                             // less its padding
	// ui shows a placeholder whenever the input is empty, tokens or not.
	in.Placeholder(read(&t.core, func() string {
		if len(t.tokens) > 0 {
			return ""
		}
		return t.placeholder
	}))
	placeholderColor(c, in.Element)
	fieldLook(c, el.Element, true)
	el.OnChange(f.commit)
	in.OnPaste(f.pasted)
	in.OnSubmit(func() {}) // Enter with nothing typed is the field's too, not the form's accept button's
	return el.Element
}
