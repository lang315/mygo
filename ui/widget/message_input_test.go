//go:build widget_unported

package widget

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

func TestInputStringTypedThenEnter(t *testing.T) {
	got := runAsync(func() answer[string] {
		s, ok := InputString(nil, Question, "Name?", "Your name", "")
		return answer[string]{s, ok}
	})
	fw := waitFake(t, "Name?")
	typeText(fw, "Ann") // the entry has the focus
	key(fw, platform.KeyEnter)
	if a := received(t, got); a.v != "Ann" || !a.ok {
		t.Fatalf("got %q %v, want Ann true", a.v, a.ok)
	}
}

func TestInputIntDefault(t *testing.T) {
	got := runAsync(func() answer[int] {
		n, ok := InputInt(nil, Question, "Count?", "Threads", 1, 64, 1, 8)
		return answer[int]{n, ok}
	})
	press(t, waitFake(t, "Count?"), "OK")
	if a := received(t, got); a.v != 8 || !a.ok {
		t.Fatalf("got %d %v, want 8 true", a.v, a.ok)
	}
}

func TestInputSelectOKDisabledUntilAChoice(t *testing.T) {
	got := runAsync(func() answer[string] {
		s, ok := InputSelect(nil, Question, "Pick?", "Proxy", Option{"a", "A"}, Option{"b", "B"})
		return answer[string]{s, ok}
	})
	fw := waitFake(t, "Pick?")
	press(t, fw, "OK") // disabled: nothing happens
	select {
	case a := <-got:
		t.Fatalf("OK while disabled returned %v", a)
	default:
	}
	press(t, fw, "Cancel")
	if a := received(t, got); a.ok {
		t.Fatalf("Cancel returned %v", a)
	}
}

func TestInputIntEnter(t *testing.T) {
	got := runAsync(func() answer[int] {
		n, ok := InputInt(nil, Question, "Enter?", "Threads", 1, 64, 1, 8)
		return answer[int]{n, ok}
	})
	fw := waitFake(t, "Enter?")
	frame(fw) // focuses the number
	key(fw, platform.KeyEnter)
	if a := received(t, got); a.v != 8 || !a.ok {
		t.Fatalf("got %d %v, want 8 true", a.v, a.ok)
	}
}

// Escape closes an open drop-down of a dialog first, then the dialog.
func TestEscapeClosesADialogsDropDownFirst(t *testing.T) {
	got := runAsync(func() answer[string] {
		s, ok := InputSelect(nil, Question, "Drop?", "Proxy", Option{"a", "Alpha"}, Option{"b", "Beta"})
		return answer[string]{s, ok}
	})
	fw := waitFake(t, "Drop?")
	frame(fw)
	press(t, fw, "") // the combo, nothing chosen
	if !slices.Contains(labels(fw), "Beta") {
		t.Fatalf("pressing the combo did not open it: %q", labels(fw))
	}
	key(fw, platform.KeyEscape)
	Update(func() {})
	if fw.IsClosed() || slices.Contains(labels(fw), "Beta") {
		t.Fatalf("the first Escape did not close only the drop-down: closed %v, %q", fw.IsClosed(), labels(fw))
	}
	key(fw, platform.KeyEscape)
	if a := received(t, got); a.ok {
		t.Fatalf("Escape returned %v", a)
	}
}
