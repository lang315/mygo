package ui

import "testing"

// FormLabel names a control, or the group of several, and FormSays describes
// the same one, a group with no name too, while it says something.
func TestFormLabelAndSaysGoTogether(t *testing.T) {
	label, says := NewSignal("Size"), NewSignal("about it")
	on, off, text := NewSignal(false), NewSignal(false), NewSignal("")
	for _, c := range []struct {
		name string
		in   func()
		role AccessRole
	}{
		{"one input", func() { TextInput(text) }, RoleTextField},
		{"several controls", func() { Checkbox(on, "One"); Checkbox(off, "Two") }, RoleGroup},
	} {
		label.Set("Size")
		says.Set("about it")
		tt := NewTester(func() { Column().Children(c.in).FormLabel(label.Get).FormSays(says.Get) }, 300, 200)
		described := func(step, name string, want int) {
			t.Helper()
			tt.Frame()
			n := 0
			for _, a := range tt.accessTree().Nodes {
				if a.Description == "" {
					continue
				}
				if n++; a.Description != "about it" || a.Role != c.role || a.Label != name {
					t.Errorf("%s, %s: %v %q is described %q, want %v %q", c.name, step, a.Role, a.Label, a.Description, c.role, name)
				}
			}
			if n != want {
				t.Errorf("%s, %s: %d elements are described, want %d", c.name, step, n, want)
			}
		}
		described("named", "Size", 1)
		label.Set("")
		described("with no name", "", 1)
		told := len(tt.accessTree().Nodes)
		says.Set("")
		described("with nothing to say", "", 0)
		if n := told - len(tt.accessTree().Nodes); c.role == RoleGroup && n != 1 {
			t.Errorf("%s: %d nodes went with the description, want the group with no name", c.name, n)
		}
	}
}
