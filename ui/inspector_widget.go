//go:build !mygo_noinspector

package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
)

// What the elements leave for the inspector (InspectNote): the Widget tab
// of the element chosen, and the Widgets tab, the tree of the elements that
// left a note, the app's controls.

// The tabs beside the Styles of the element chosen.
const (
	inspSideStyles = iota
	inspSideWidget
)

// inspNoteView is a note as the Widget tab shows it: owner is the element
// that left it, from says where it is from the element chosen when it is
// not that element.
type inspNoteView struct {
	owner       nodeID
	title, from string
	fields      []InspectorField
}

// notes returns where the notes of the elements are kept: in a Tester's
// host, which Tester.Inspect gives an inspector once its view is made, or
// in the window's inspector; nil where no element leaves one. The engine
// keeps them in neither of its own, which would grow every app.
func (e *engine) notes() *map[nodeID]inspNote {
	if h, ok := e.host.(*testHost); ok {
		return &h.notes
	}
	if in, ok := e.insp.(*inspector); ok {
		return &in.notes
	}
	return nil
}

// inspectable reports whether elements leave notes: the window has an
// inspector, or is a Tester's.
func (e *engine) inspectable() bool { return e.notes() != nil }

// leaveNote keeps the note of element id, until it goes (dropNote).
func (e *engine) leaveNote(id nodeID, title string, fields func(InspectorState) []InspectorField) {
	m := e.notes()
	if *m == nil {
		*m = map[nodeID]inspNote{}
	}
	(*m)[id] = inspNote{title: title, fields: fields}
}

// dropNote forgets the note of element id, which goes.
func (e *engine) dropNote(id nodeID) {
	if m := e.notes(); m != nil && *m != nil {
		delete(*m, id)
	}
}

// noteOf returns the note element id left, if it did.
func (e *engine) noteOf(id nodeID) (inspNote, bool) {
	if m := e.notes(); m != nil {
		nt, ok := (*m)[id]
		return nt, ok
	}
	return inspNote{}, false
}

// widgetNote returns the note of the control element id belongs to: its
// own, else that of the nearest element around it that left one, with its
// fields for the state the element is in.
func (in *inspector) widgetNote(id nodeID) *inspNoteView {
	e := in.e
	for p, up := id, 0; p != 0; p, up = e.n(p).parent, up+1 {
		nt, ok := e.noteOf(p)
		if !ok {
			continue
		}
		w := &inspNoteView{owner: p, title: nt.title}
		if up > 0 {
			w.from = fmt.Sprintf("%s, %d up", in.tagOf(id), up)
		}
		if nt.fields != nil {
			st := e.n(p).state | in.forced(p)
			s := InspectorState{Hovered: st&stateHover != 0, Pressed: st&statePressed != 0,
				Focused: st&stateFocused != 0, Disabled: st&stateDisabled != 0}
			// What it reads is no binding's.
			w.fields = Untrack(func() []InspectorField { return nt.fields(s) })
		}
		return w
	}
	return nil
}

// widgets reports whether the tree shows the controls, not the elements.
func (in *inspector) widgets() bool { return in.tab.Peek() == inspWidgets }

// walkWidgets adds the rows of the controls in id, depth deep among the
// controls: the elements that left a note, each nested in the nearest one
// around it.
func (in *inspector) walkWidgets(rows []inspRow, id nodeID, depth int) []inspRow {
	e := in.e
	nt, noted := e.noteOf(id)
	if !noted {
		for c := e.n(id).first; c != 0; c = e.n(c).next {
			rows = in.walkWidgets(rows, c, depth)
		}
		return rows
	}
	i := len(rows)
	r := inspRow{key: inspKey{id: id}, depth: depth, tag: widgetName(nt.title), widget: true}
	r.open = in.isOpen(id, depth)
	rows = append(rows, r)
	for c := e.n(id).first; c != 0; c = e.n(c).next {
		rows = in.walkWidgets(rows, c, depth+1)
	}
	if rows[i].kids = len(rows) > i+1; !r.open {
		rows = rows[:i+1]
	}
	return rows
}

// widgetName is the type a note's title names, as a row of the Widgets tab
// shows it: "*widget.ButtonWidget" is Button.
func widgetName(title string) string {
	if i := strings.LastIndexByte(title, '.'); i >= 0 {
		title = title[i+1:]
	}
	if n := strings.TrimSuffix(title, "Widget"); n != "" {
		return n
	}
	return title
}

// widgetRow makes the row of a control in the Widgets tab: its type, and
// the element that left its note.
func (in *inspector) widgetRow(r inspRow) {
	Text(r.tag).Style(style.NoWrap(true), style.MaxLines(1))
	Text("<"+in.tagOf(r.key.id)+">").Style(inspMuted.get(), style.NoWrap(true), style.MaxLines(1))
}

// widgetView shows the note of the control the element chosen belongs to,
// and the chips that force its states.
func (in *inspector) widgetView() {
	w := in.details.widget
	if w == nil {
		return
	}
	owner := w.owner
	forced := in.forced(owner)
	Column().Style(style.Padding(8, 10), style.Gap(6)).Children(func() {
		Text(w.title).Style(style.FontWeight(style.Semibold))
		if w.from != "" {
			Text("from " + w.from).Style(inspMuted.get())
		}
		Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
			Text("Force state").Style(inspMuted.get())
			for _, f := range [...]struct {
				name  string
				state uint8
			}{{"hover", stateHover}, {"pressed", statePressed}, {"focus", stateFocused | stateFocusVisible}} {
				Text(f.name).Style(inspChip.get()).Role(RoleToggleButton).Checked(forced&f.state == f.state).Label("Force " + f.name).
					OnClick(func() { in.toggleForced(owner, f.state) })
			}
		})
		Column().Style(inspSection.get()).Children(func() {
			for _, f := range w.fields {
				if f.Value == "" {
					Text(f.Name).Style(style.FontWeight(style.Semibold), style.Margin(4, 0, 2, 0))
					continue
				}
				t := Text(f.Name + ": " + f.Value).Style(style.Padding(0, 0, 0, 12))
				if f.Struck {
					t.Style(inspMuted.get(), style.Strikethrough(true))
				}
			}
		})
	})
}

// inspect is Tester.Inspect: the inspector opens, if it is closed, and
// chooses the element labeled label, which it looks for in the window
// before its panel shows: of an element labeled so that shows the label in
// a text, the text, which draws it.
func (t *Tester) inspect(label string) error {
	e := t.e
	id := t.find(label)
	if id == 0 {
		return fmt.Errorf("ui: no element with the label or text %q to inspect", label)
	}
	var text func(nodeID) nodeID
	text = func(p nodeID) nodeID {
		for c := e.n(p).first; c != 0; c = e.n(c).next {
			if n := e.n(c); n.kind == kindText && e.texts[c] == label && n.flags&flagHidden == 0 {
				return c
			}
			if x := text(c); x != 0 {
				return x
			}
		}
		return 0
	}
	if x := text(id); x != 0 {
		id = x
	}
	in, ok := e.insp.(*inspector)
	if !ok {
		in = newInspector(e)
		in.untrackedFrom, in.disposedFrom = t.from, t.disposedFrom
	}
	func() {
		defer testerBusy()()
		defer takeGraphTurn()()
		e.handle(func() {
			in.show()
			in.choose(id)
		})
	}()
	t.Frame()
	return nil
}
