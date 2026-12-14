package ui

// CommitCompositions has the window's text inputs and text areas keep what an
// input method composes in them as they lose the focus, as macOS's own do:
// clicking elsewhere in the middle of a word of Telex keeps the word. Without
// it they drop it.
func (c *Context) CommitCompositions() { c.e.commitsComposed = true }
