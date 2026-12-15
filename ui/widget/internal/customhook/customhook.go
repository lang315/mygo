// Package customhook lets the packages beside widget, as richtextbox, follow
// the changes of a Custom control they embed without making it anew, which
// would lose the scroll offset and an input method's composition of what it
// shows. Package widget sets the functions as it starts.
package customhook

var (
	// Changes returns, in the build of w (a *widget.CustomWidget), what a
	// binding or a watch reads to follow w's changes as its window takes
	// them, before the user's input among them.
	Changes func(w any) func() int
	// Changed tells the windows showing w that it changed, without making
	// it anew.
	Changed func(w any)
)
