package ui

import (
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/internal/text"
)

type editKind uint8

const (
	editKey editKind = iota
	editInsert
	editCompose
	editCommand
)

type editEvent struct {
	kind  editKind
	mods  Modifiers
	key   Key
	text  string
	caret int
	// repeat marks a command whose key, held down, repeats (commandKey).
	repeat bool
	// replace makes an insertion or a composition take the runes from to
	// to instead of the selection, as an input method asked.
	replace  bool
	from, to int
}

// editor is the state of a text input: the text, the caret, the selection,
// the composition of an input method, undo history and what the last frame
// laid out.
type editor struct {
	buf       buffer
	graphemes graphemes
	editorSelection
	compose           string
	composeCaret      int
	composeSelected   TextInputRange
	compositionActive bool // one undo transaction for preedit and its commit
	// preeditCleared: the input method emptied the preedit (SetMarkedText)
	// with no base, which its commit follows, as GTK's fcitx module sends them:
	// ReplaceText then goes in the composition's undo step.
	preeditCleared     bool
	client             editorClient
	value              *string
	nativeDirty        bool
	nativeValue        string // bound value before the next widget build publishes input
	document           *TextBuffer
	published          TextSnapshot
	bufferDirty        bool
	nativeBufferBefore TextSnapshot
	queue              []editEvent
	multiline          bool
	readOnly           bool   // selectable text: selected and copied, not edited
	source             string // the text of selectable text
	password           bool
	maxLen             int // runes the text may hold, 0 for no limit (MaxLength)
	// onPaste sees a paste before it is inserted (OnPaste).
	onPaste func(text string) bool
	// onTextKey sees a key before the editor takes it (OnTextKey).
	onTextKey func(k TextKey) bool
	// onEdit rewrites an edit of the user before it is made (OnEdit);
	// filtering is set while its result is made.
	onEdit    func(e TextEdit) (string, int, bool)
	filtering bool
	// caretLimit is the furthest the caret goes when nothing is selected
	// (CaretLimit).
	caretLimit func(text string) int
	// base is the text before the composition in progress, while onEdit is set.
	base *composeBase
	// keying is set while onTextKey runs, as the TextKey numbered keySeq
	// is valid.
	keying bool
	keySeq uint64
	// leaveEmptyBackspace leaves Backspace to shortcuts while the text is
	// empty, as a token field's input does to take out a token.
	leaveEmptyBackspace bool
	// shown are the options the build before set, of the input the user
	// typed in, which its edits apply by (see withShown).
	shown editorOptions
	// lines are a text area's least and most lines (Lines), as high as its
	// wrapped text between them; zero for the paragraphs, at least three.
	lines       [2]int
	placeholder string
	// Placeholder color is paint-only and reset by each widget build.
	placeholderColor    Color
	placeholderColorSet bool
	// caretWidth is paint-only, in DIPs, and reset by each widget build.
	caretWidth float32
	// ranges style runs of the text (TextRanges): as given until apart is
	// set, then merged into runs apart, sorted by Start (sortRanges).
	ranges []TextRange
	apart  bool
	merge  rangeMerge
	// rangeStyle is set by TextRanges so apps without ranges need none
	// of the range sorting or styling code.
	rangeStyle func(ed *editor, start, end int, paint bool) (string, *spanPaint)
	// padCarets is linked the first time TextRanges gives the input padding.
	padCarets func(*text.Layout)
	// paintStyles, paintSpans and painted hold what rangeSpans returns to
	// paint a text, used again for the next: painting keeps none.
	paintStyles []text.Span
	paintSpans  []Span
	painted     spanPaint
	// layout is what the last frame laid out of a single-line input or a
	// selectable text; area lays out a text area (textarea.go).
	layout           *text.Layout
	layoutVersion    uint64
	layoutGeneration uint64
	layoutCompose    string
	layoutPassword   bool
	area             *area
	// display maps runes of the text to runes of the layout, which shows
	// bullets for passwords and holds the composition.
	// win and winEnd are the runes of a long single-line text its layout
	// holds, a window around the caret (setWindow); winEnd is 0 for all of
	// it. moved tells that the window moved since the last layout, with the
	// caret at movedX in the layout before.
	win, winEnd      int
	moved            bool
	movedX           float32
	scrollX          float32
	originX, originY float32 // content box, relative to the element
	desiredX         float32
	hasDesired       bool
	undo, redo       []undoStep
	lastEdit         time.Time
	// now is the time, the engine's (engine.now), for what depends on it.
	// sys is the text system of the window the editor draws in, the
	// engine's: a Tester's window shapes apart from the others' (#1722).
	now       func() time.Time
	sys       *text.System
	coalesce  bool
	dragging  bool
	dragUnit  int // 1 rune, 2 word, 3 paragraph
	dragStart [2]int
	pressMods Modifiers
	contentW  float32
}

func newEditor(now func() time.Time, sys *text.System) *editor {
	linkEditor()
	return &editor{now: now, sys: sys}
}

func (ed *editor) String() string { return ed.buf.string() }

// edit replaces the runes from a to z with s, and tells the area.
func (ed *editor) edit(a, z int, s string) {
	// An edit ends the drag of a press: a pointer still down would take the
	// caret back to it, and the next key would land there or replace what it selects.
	ed.dragging = false
	first, old, after := ed.buf.replace(a, z, s)
	if ed.area != nil {
		ed.area.edited(&ed.buf, first, old, after)
	}
}

// editorOptions are the options of a text input that its fluent methods
// set in each build and its edits follow.
type editorOptions struct {
	readOnly, password bool
	maxLen             int
	onPaste            func(text string) bool
	onTextKey          func(k TextKey) bool
	onEdit             func(e TextEdit) (string, int, bool)
	caretLimit         func(text string) int
}

// busy reports whether the editor has something that a build has to take up, or
// that goes on by itself, so that a row holding it cannot be kept: an input
// method composing, edits and published text that wait for the next build,
// a drag that selects, a text area or a document (they scroll, lay out and
// reveal the caret), and an edit being filtered. The caret's blink and the
// coalescing of typing in one undo step need a frame only while the input has
// the focus, which an acting element is (retain.go). A single-line input that
// has the focus and nothing else going on is at rest: what it shows is its state,
// painted from it, and what it was built with is what its options are now.
func (ed *editor) busy() bool {
	return ed.compose != "" || ed.compositionActive || len(ed.queue) != 0 || ed.nativeDirty || ed.bufferDirty ||
		ed.dragging || ed.base != nil || ed.filtering || ed.keying || ed.area != nil || ed.document != nil || ed.multiline
}

// rebuild starts a build of the input: what the build before set becomes
// the options its pending edits apply by, and this build's start from
// the defaults.
func (ed *editor) rebuild() {
	ed.shown = editorOptions{ed.readOnly, ed.password, ed.maxLen, ed.onPaste, ed.onTextKey, ed.onEdit, ed.caretLimit}
	ed.readOnly, ed.password, ed.maxLen, ed.lines, ed.onPaste, ed.onTextKey, ed.onEdit, ed.caretLimit = false, false, 0, [2]int{}, nil, nil, nil, nil
	ed.placeholderColorSet = false
	ed.caretWidth = 1
}

// withShown runs fn, which applies the user's edits, with the options of
// the build the user typed in: input reaches an input as its constructor
// returns, before this build's ReadOnly or OnPaste, and follows what the
// user saw.
func (ed *editor) withShown(fn func()) {
	now := editorOptions{ed.readOnly, ed.password, ed.maxLen, ed.onPaste, ed.onTextKey, ed.onEdit, ed.caretLimit}
	o := ed.shown
	ed.readOnly, ed.password, ed.maxLen, ed.onPaste, ed.onTextKey, ed.onEdit, ed.caretLimit = o.readOnly, o.password, o.maxLen, o.onPaste, o.onTextKey, o.onEdit, o.caretLimit
	fn()
	ed.readOnly, ed.password, ed.maxLen, ed.onPaste, ed.onTextKey, ed.onEdit, ed.caretLimit = now.readOnly, now.password, now.maxLen, now.onPaste, now.onTextKey, now.onEdit, now.caretLimit
}

func (ed *editor) insert(s string) { ed.insertText(s, true) }

// paste inserts s as a step of undo of its own, even one character, as
// NSTextView's paste.
func (ed *editor) paste(s string) { ed.insertText(s, false) }

// insertText replaces the selection with s; one character typed joins the
// typing before it in a step of undo.
func (ed *editor) insertText(s string, typing bool) {
	if ed.readOnly {
		return
	}
	s = lineBreaks.Replace(s)
	a, b := ed.selection()
	ranges := ed.selectedRanges()
	if ed.maxLen > 0 && a == b && len(ranges) == 0 && ed.compose == "" && ed.buf.n >= ed.maxLen {
		return // no room: nothing is inserted, nor an undo step for it
	}
	ed.record(typing && a == b && utf8.RuneCountInString(s) == 1)
	if len(ranges) == 0 {
		ed.replace(ed.caret, ed.caret, s)
	} else {
		for i := len(ranges) - 1; i >= 0; i-- {
			r := ranges[i]
			insert := ""
			if i == 0 {
				insert = s
			}
			ed.replace(r.Start, r.End, insert)
		}
	}
	ed.hasDesired = false
}

func (ed *editor) deleteRange(a, b int) {
	if a == b || ed.readOnly {
		return
	}
	ed.record(false)
	ed.replace(a, b, "")
	ed.hasDesired = false
}

func (ed *editor) commitCompose() {
	if ed.base != nil {
		s := ed.compose
		ed.compose = ""
		ed.commitBase(s)
		if ed.client != nil {
			ed.client.publish()
		}
	} else if ed.compose != "" {
		s := ed.compose
		ed.compose = ""
		ed.replace(ed.caret, ed.caret, s)
		if ed.client != nil {
			ed.client.publish()
		}
	}
	ed.composeCaret, ed.composeSelected = 0, TextInputRange{}
	ed.compositionActive, ed.preeditCleared = false, false
}

// process applies the input queued for the editor.
func (ed *editor) process(c *context, e *node) {
	st := e.st
	// The queue is taken first: a command may draw a nested frame, as GTK's
	// clipboard read does, which must not apply the same input again.
	queue := ed.queue
	ed.queue = nil
	for _, ev := range queue {
		if ev.replace {
			ed.anchor, ed.caret = min(ev.from, ed.buf.n), min(ev.to, ed.buf.n)
		}
		switch ev.kind {
		case editKey:
			ed.commitCompose()
			ed.key(c, st, ev)
		case editInsert:
			ed.compose = ""
			if ed.base != nil {
				ed.commitBase(ev.text)
			} else {
				ed.insert(ev.text)
			}
		case editCompose:
			if ed.readOnly {
				break
			}
			if ed.area != nil {
				ed.area.reveal = true
			}
			ed.compose = ev.text
			ed.composeCaret = max(0, min(ev.caret, utf8.RuneCountInString(ev.text)))
			if ev.text != "" {
				a, b := ed.selection()
				if ed.onEdit != nil && len(ed.selectedRanges()) <= 1 {
					if ed.base == nil {
						ed.beginBase(a, b)
					}
				} else if a != b {
					ed.deleteRange(a, b)
				}
			} else {
				ed.restoreBase()
			}
		case editCommand:
			ed.commitCompose()
			ed.command(c, ev.text)
		}
		if ev.kind == editKey || ev.kind == editCommand {
			ed.limitCaret()
		}
	}
	clear(queue)
	if ed.queue == nil {
		ed.queue = queue[:0]
	}
	if ed.dragging && st.pressed {
		rt := c.rt
		x, y := st.local(rt.pointerX, rt.pointerY)
		ed.drag(x, y)
		if a := ed.area; a != nil && a.noWrap && (x < ed.originX || x > ed.originX+ed.contentW) {
			// Past a side of a text area scrolling sideways, the
			// selection goes on there frame after frame, as far as the
			// pointer is out, with the pointer still.
			rt.animating = true
		}
	}
}
