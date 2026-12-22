// Package richtextbox is the RichTextBox of package widget: styled text over
// ui/richtext. It is a package of its own so that only apps that use it link
// the rich text editor.
package richtextbox

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/egoist/mygo/ui/widget"
	"github.com/egoist/mygo/ui/widget/internal/customhook"
)

// Box edits styled text: bold, italic, underline, colors,
// links, headings and lists, over package ui/richtext. Edit is the way for a
// toolbar to change it (Edit(func(d) { d.ToggleBold() })), and Document() to
// read its formats (Formatting()).
//
// Offsets of the selection count runes, as richtext's do, newlines
// included.
//
// Its methods are safe from any goroutine. The document is richtext's, which
// is used on the main thread: while a window shows the box, the setters and
// Edit change it there as the window takes the box's changes, before the
// user's next key; the getters answer at once, with what the setters gave.
type Box struct {
	*widget.CustomWidget
	doc         *richtext.Document
	placeholder string
	label       string
	readOnly    bool
	onLink      func(string)

	// mu guards what follows, and doc while no window shows the box.
	mu          sync.Mutex
	shows       int      // the windows showing the box, whose thread doc is then on
	ops         []func() // what the setters and Edit do to doc, for that thread
	text        richtext.Text
	sel         [2]int // text and sel are doc's for the getters, as the setters leave them
	onChange    func()
	onSelection func()

	// On doc's thread: seen is the document version the box last reported
	// on or was told to skip (a setter's), and seenSel the selection it last
	// saw; applying is set while the ops run.
	seen     uint64
	seenSel  [2]int
	owed     bool // a user's edit a setter came in front of: still to report
	owedSel  bool // the same for a selection move
	applying bool
}

// New makes an empty rich text box.
func New() *Box {
	r := &Box{doc: richtext.NewDocument(richtext.NewText("")), text: richtext.NewText("")}
	r.seen = r.doc.Version()
	r.CustomWidget = widget.Custom(r.build)
	return r
}

// Document returns the document the box edits, to read the formats and the
// history (Formatting, CanUndo). Use it on the main thread, as richtext
// says, and change it with Edit, which reports the change and redraws. What
// the setters and Edit still had to do to it is done first.
func (r *Box) Document() *richtext.Document {
	if !r.applying {
		r.apply()
	}
	return r.doc
}

// Edit runs fn on the document, such as a toolbar's d.ToggleBold(), and
// redraws the windows that show the box, so that the change appears and
// OnChange runs. What it changes counts as the user's for OnChange. fn runs
// on the main thread, or the thread of the window showing the box as it
// takes the change; the getters tell what it did once it ran.
func (r *Box) Edit(fn func(d *richtext.Document)) *Box {
	r.do(nil, func() { fn(r.doc) })
	return r
}

// do runs op on doc where doc is used: at once while no window shows the
// box (on the main thread once the app runs), else on the thread of the
// window that does, as it takes the box's changes. cache runs first, under
// mu, for the getters to answer with what op will do.
func (r *Box) do(cache func(), op func()) {
	run := func() {
		r.mu.Lock()
		if cache != nil {
			cache()
		}
		if r.shows > 0 {
			r.ops = append(r.ops, op)
			r.mu.Unlock()
			customhook.Changed(r.CustomWidget)
			return
		}
		defer r.mu.Unlock()
		op() // no window follows doc: nothing it wakes comes back to mu
		r.text = r.doc.Text()
		a, c := r.doc.Selection()
		r.sel = [2]int{a, c}
	}
	if mygo.App.IsReady() {
		mygo.RunOnMain(run) // the signals' graph is the main thread's
	} else {
		run()
	}
}

// replace puts text in the document as a program does: OnChange does not
// run for it.
func (r *Box) replace(t richtext.Text) *Box {
	r.do(func() {
		n := t.Len()
		r.text, r.sel = t, [2]int{n, n} // SetText puts the caret at the end
	}, func() {
		if r.doc.Version() != r.seen {
			r.owed = true // an edit nobody reported yet is still the user's
		}
		if a, c := r.doc.Selection(); [2]int{a, c} != r.seenSel {
			r.owedSel = true // a move nobody reported yet is still due
		}
		r.doc.SetText(t)
		r.seen = r.doc.Version()
		a, c := r.doc.Selection()
		r.seenSel = [2]int{a, c} // the caret a setter moves is not reported
	})
	return r
}

// SetText replaces the text with plain text, forgetting the history and the
// formats. The setters of the text do not run OnChange.
func (r *Box) SetText(s string) *Box {
	return r.replace(richtext.NewText(s))
}

// rich returns the text as the getters see it.
func (r *Box) rich() richtext.Text {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.text
}

// Text returns the characters, without formats.
func (r *Box) Text() string { return r.rich().PlainText() }

// SetRich replaces the text with a styled one.
func (r *Box) SetRich(t richtext.Text) *Box { return r.replace(t) }

// Rich returns the styled text, a value that stays as it is.
func (r *Box) Rich() richtext.Text { return r.rich() }

// SetMarkdown replaces the text with Markdown, as a paste of it would.
func (r *Box) SetMarkdown(s string) *Box {
	return r.replace(richtext.ParseMarkdown(s))
}

// Markdown returns the text as Markdown.
func (r *Box) Markdown() string { return r.rich().Markdown() }

// SetMarkup replaces the text with a subset of Pango markup, as ParseMarkup
// reads it: bold, italic, underline, and span with foreground, background
// and weight.
func (r *Box) SetMarkup(s string) *Box {
	return r.replace(markupToRich(widget.ParseMarkup(s)))
}

// Markup returns the text in the subset SetMarkup reads, so that a text of
// that subset round-trips. What the subset cannot say is dropped and its
// text kept: links, headings, lists, fonts and sizes, code and strikethrough.
func (r *Box) Markup() string { return richToMarkup(r.rich()) }

// SetReadOnly shows the text without letting the user change it; it can
// still be selected and copied.
func (r *Box) SetReadOnly(on bool) *Box {
	r.Change(func() { r.readOnly = on })
	return r
}

// SetPlaceholder sets the text shown while the box is empty.
func (r *Box) SetPlaceholder(s string) *Box {
	r.Change(func() { r.placeholder = s })
	return r
}

// SetLabel names the box for assistive technology ("Rich text" by default).
func (r *Box) SetLabel(s string) *Box {
	r.Change(func() { r.label = s })
	return r
}

// OnLink opens the URL of a link the user clicked, instead of the system.
func (r *Box) OnLink(fn func(url string)) *Box {
	r.Change(func() { r.onLink = fn })
	return r
}

// OnChange runs fn, on the event goroutine, once for each frame in which the
// text or its formats changed other than by SetText, SetRich, SetMarkdown or
// SetMarkup: typing, a paste, an input method's commit (Telex and Unikey's
// backspace and replacement land in one edit), undo and redo, and what a
// toolbar does through Edit, such as ToggleBold.
func (r *Box) OnChange(fn func()) *Box {
	r.mu.Lock()
	r.onChange = fn
	r.mu.Unlock()
	return r
}

// OnSelectionChange runs fn, on the event goroutine, after the selection
// moved, by the user or SetSelection.
func (r *Box) OnSelectionChange(fn func()) *Box {
	r.mu.Lock()
	r.onSelection = fn
	r.mu.Unlock()
	return r
}

// Selection returns the selection in runes: start and end, equal for a
// caret.
func (r *Box) Selection() (start, end int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return min(r.sel[0], r.sel[1]), max(r.sel[0], r.sel[1])
}

// SelectedText returns the characters selected.
func (r *Box) SelectedText() string {
	r.mu.Lock()
	t, a, b := r.text, min(r.sel[0], r.sel[1]), max(r.sel[0], r.sel[1])
	r.mu.Unlock()
	rs := []rune(t.String())
	return string(rs[min(a, len(rs)):min(b, len(rs))])
}

// SetSelection selects the runes from start to end, or puts the caret at
// start when they are equal. The ends move out to whole graphemes (a letter
// with its combining marks, an emoji sequence), never splitting one, and
// into the text.
func (r *Box) SetSelection(start, end int) *Box {
	r.do(func() {
		rs := []rune(r.text.String())
		var b text.Boundaries
		b.Reset(rs)
		offs := b.GraphemeOffsets()
		if start > end {
			start, end = end, start
		}
		if start == end {
			// A caret between a letter and its mark goes before the letter.
			end = snapGrapheme(offs, start, false)
			start = end
		} else {
			start = snapGrapheme(offs, start, false)
			end = snapGrapheme(offs, end, true)
		}
		r.sel = [2]int{start, end}
	}, func() { r.doc.SetSelection(start, end) })
	return r
}

// snapGrapheme moves i to the grapheme boundary at or before it, or at or
// after it with up.
func snapGrapheme(offs []int, i int, up bool) int {
	i = max(0, min(i, offs[len(offs)-1]))
	k := sort.SearchInts(offs, i)
	if k < len(offs) && offs[k] == i {
		return i
	}
	if up {
		return offs[k]
	}
	return offs[k-1]
}

func (r *Box) build(c *ui.Context) ui.Element {
	opts := richtext.EditorOptions{
		Label: r.label, Placeholder: r.placeholder, ReadOnly: r.readOnly, OnLink: r.onLink,
	}
	r.mu.Lock()
	r.shows++
	r.mu.Unlock()
	ui.OnCleanup(func() {
		r.apply() // what was still to do, before doc leaves this thread
		r.mu.Lock()
		r.shows--
		r.mu.Unlock()
	})
	// The setters' changes, as the window takes them, and the user's.
	ui.Watch(customhook.Changes(r.CustomWidget), func(int, int) { r.apply() })
	ui.Watch(func() [3]uint64 {
		a, caret := r.doc.Selection()
		return [3]uint64{r.doc.Version(), uint64(a), uint64(caret)}
	}, func(_, _ [3]uint64) { r.report() })
	return ui.Column().Style(style.MinWidth(0)).Children(func() {
		richtext.Editor(r.doc, opts)
		// The editor draws its text itself, so it has no natural width: this
		// is the width of a text box, which gives way to a container
		// narrower, as the fork's editor had.
		ui.Box().Style(style.Width(func() float32 { return c.Theme().Space(50) }), style.Height(0))
	})
}

// apply runs the setters' and Edit's changes of doc, on its window's thread,
// then reports.
func (r *Box) apply() {
	r.mu.Lock()
	ops := r.ops
	r.ops = nil
	r.mu.Unlock()
	if len(ops) == 0 {
		return
	}
	r.applying = true
	for _, op := range ops {
		op()
	}
	r.applying = false
	r.report()
}

// report runs OnChange for an edit not reported yet, and OnSelectionChange
// for a move, on doc's thread, and gives the getters what doc holds.
func (r *Box) report() {
	if r.applying {
		return // apply reports once its ops ran
	}
	v, t := r.doc.Version(), r.doc.Text()
	a, caret := r.doc.Selection()
	sel := [2]int{a, caret}
	var posts []func()
	r.mu.Lock()
	if len(r.ops) == 0 { // else the getters have what the setters will do
		r.text, r.sel = t, sel
	}
	if v != r.seen || r.owed {
		r.seen, r.owed = v, false
		if h := r.onChange; h != nil {
			posts = append(posts, h)
		}
	}
	if sel != r.seenSel || r.owedSel {
		r.seenSel, r.owedSel = sel, false
		if h := r.onSelection; h != nil {
			posts = append(posts, h)
		}
	}
	r.mu.Unlock()
	for _, h := range posts {
		widget.Post(h)
	}
}

// markupToRich converts the spans of ParseMarkup to a text: paragraphs are
// the lines.
func markupToRich(spans []ui.Span) richtext.Text {
	var paras []richtext.Paragraph
	cur := richtext.Paragraph{}
	for _, sp := range spans {
		st := style.Resolve(sp.Style)
		attrs := richtext.Attributes{Weight: int(st.FontWeight()), Italic: st.Italic(), Underline: st.Underline(), Color: st.TextColor(), Background: st.Background()}
		for i, line := range strings.Split(sp.Text, "\n") {
			if i > 0 {
				paras = append(paras, cur)
				cur = richtext.Paragraph{}
			}
			if line != "" {
				cur.Runs = append(cur.Runs, richtext.Run{Text: line, Attributes: attrs})
			}
		}
	}
	paras = append(paras, cur)
	return richtext.TextOf(paras...)
}

// richToMarkup writes the subset of Pango markup a text can say.
func richToMarkup(t richtext.Text) string {
	var b strings.Builder
	first := true
	for _, p := range t.Paragraphs() {
		if !first {
			b.WriteByte('\n')
		}
		first = false
		for _, run := range p.Runs {
			b.WriteString(runMarkup(run))
		}
	}
	return b.String()
}

var markupEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func runMarkup(run richtext.Run) string {
	a := run.Attributes
	s := markupEscaper.Replace(run.Text)
	var open, closing []string
	if a.Weight == 700 {
		open, closing = append(open, "<b>"), append(closing, "</b>")
	}
	if a.Italic {
		open, closing = append(open, "<i>"), append(closing, "</i>")
	}
	if a.Underline {
		open, closing = append(open, "<u>"), append(closing, "</u>")
	}
	var attrs []string
	if a.Weight != 0 && a.Weight != 700 {
		attrs = append(attrs, fmt.Sprintf("weight='%d'", a.Weight))
	}
	if a.Color.A != 0 {
		attrs = append(attrs, "foreground='"+hexColor(a.Color)+"'")
	}
	if a.Background.A != 0 {
		attrs = append(attrs, "background='"+hexColor(a.Background)+"'")
	}
	if len(attrs) > 0 {
		open, closing = append(open, "<span "+strings.Join(attrs, " ")+">"), append(closing, "</span>")
	}
	slices.Reverse(closing)
	return strings.Join(open, "") + s + strings.Join(closing, "")
}

// hexColor writes #rrggbb, or #rrggbbaa for a translucent color.
func hexColor(c style.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}
