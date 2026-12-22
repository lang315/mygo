package widget

import (
	"testing"

	"github.com/egoist/mygo/ui/widget/internal/twsource"
)

// A Style made of two has no source, and one that is given none, or only
// blanks, has none.
func TestAMergedStyleHasNoSource(t *testing.T) {
	a, b := fromClasses(NewStyle().Padding(1), "p-1"), fromClasses(NewStyle().Margin(1), "m-1")
	if a.src == nil || a.src.classes != "p-1" {
		t.Fatalf("the classes were not noted: %v", a.src)
	}
	if m := a.Merge(b); m.src != nil {
		t.Errorf("a merged Style has the source %q", m.src.classes)
	}
	if fromClasses(a, "").src != nil {
		t.Error("empty classes did not take the source off")
	}
	if fromClasses(NewStyle().Padding(1), " \t\n").src != nil {
		t.Error("classes of only blanks make a source")
	}
	if NewStyle().Padding(1).src != nil {
		t.Error("a typed Style has a source")
	}
}

// fromClasses is what tw.S does to a Style it made from classes.
func fromClasses(s Style, classes string) Style {
	twsource.Note(&s, classes)
	return s
}
