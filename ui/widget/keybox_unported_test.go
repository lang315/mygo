//go:build widget_unported

package widget

import "testing"

// A keyBox answers for the value of the key, whatever the slot asked for: a row
// that moved takes the box of its key, and a slot whose key changed is boxed
// anew.
func TestKeyBoxFollowsTheValue(t *testing.T) {
	var b keyBox[int]
	one := b.of(3, 1000)
	if got := b.of(3, 1000); got != one || got != any(1000) {
		t.Errorf("same slot and key: %v", got)
	}
	if got := b.of(3, 2000); got != any(2000) {
		t.Errorf("same slot, another key: %v, want 2000", got)
	}
	if got := b.of(3+keyBoxSize, 2000); got != any(2000) {
		t.Errorf("a slot that maps to the same entry: %v, want 2000", got)
	}
	if got := b.of(7, 1000); got != any(1000) {
		t.Errorf("another slot: %v, want 1000", got)
	}
	var s keyBox[string]
	if got := s.of(0, "a"); got != any("a") {
		t.Errorf("string key: %v", got)
	}
}
