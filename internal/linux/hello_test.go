//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"slices"
	"testing"
)

func TestHelloSecret(t *testing.T) {
	const k = "0123456789abcdef0123456789abcdef"
	if got, ok := helloSecret(`{"t":"hello","k":"` + k + `"}`); !ok || got != k {
		t.Errorf("the bridge's hello: %q, %v", got, ok)
	}
	for _, m := range []string{
		`{"t":"hello","k":"0123456789ABCDEF0123456789abcdef"}`,
		`{"t":"hello","k":"` + k + `0"}`,
		`{"t":"hello","k":"` + k + `","x":1}`,
		`{"t":"hello","k":"` + k[:31] + `"}`,
		`{"t":"hello"}`,
	} {
		if _, ok := helloSecret(m); ok {
			t.Errorf("%s is taken as a hello", m)
		}
	}
}

// The page that is left posts a hello and a call after the next page
// commits, then the next page's bridge says its own: the gate drops the
// hello its document does not confirm, and passes the rest on in order.
func TestHelloGateTakesOnlyTheDocumentsHello(t *testing.T) {
	const (
		forged = "0123456789abcdef0123456789abcdef"
		own    = "ffcc8473a6f2a13a25011f2488042ea0"
	)
	hello := func(k string) string { return `{"t":"hello","k":"` + k + `"}` }
	var asked []string
	var answer []func(bool)
	var got []string
	g := helloGate{
		confirm: func(k string, ok func(bool)) {
			asked = append(asked, k)
			answer = append(answer, func(b bool) { ok(b) })
		},
		deliver:  func(m string) { got = append(got, m) },
		finished: func() { got = append(got, "finished") },
	}
	g.message("before")
	g.message(hello(forged))
	g.message(forged + `{"t":"call"}`)
	g.message(hello(own))
	g.message(own + `{"t":"dom-ready"}`)
	if !slices.Equal(got, []string{"before"}) || !slices.Equal(asked, []string{forged}) {
		t.Fatalf("while the first hello is confirmed: delivered %q, asked %q", got, asked)
	}
	answer[0](false)
	if !slices.Equal(got, []string{"before", forged + `{"t":"call"}`}) || !slices.Equal(asked, []string{forged, own}) {
		t.Fatalf("after the forged hello is refused: delivered %q, asked %q", got, asked)
	}
	answer[1](true)
	g.message("after")
	want := []string{"before", forged + `{"t":"call"}`, hello(own), own + `{"t":"dom-ready"}`, "after"}
	if !slices.Equal(got, want) {
		t.Fatalf("delivered %q, want %q", got, want)
	}
	g.message(`{"t":"hello","k":"x"}`)
	if len(asked) != 2 || len(got) != len(want) {
		t.Errorf("a hello of no secret was asked about or delivered: asked %q, delivered %q", asked, got)
	}
}

// The end of the load waits with the messages held, as the window settles
// the page's theme color then; a commit while a hello is held drops the
// messages held, the document left's, and tells an end of load held before
// it, and the left document's hello is not delivered even if confirmed.
func TestHelloGateKeepsTheLoadsEndInOrder(t *testing.T) {
	const (
		one = "0123456789abcdef0123456789abcdef"
		two = "ffcc8473a6f2a13a25011f2488042ea0"
	)
	hello := func(k string) string { return `{"t":"hello","k":"` + k + `"}` }
	var answer []func(bool)
	var got []string
	g := helloGate{
		confirm:  func(k string, ok func(bool)) { answer = append(answer, ok) },
		deliver:  func(m string) { got = append(got, m) },
		finished: func() { got = append(got, "finished") },
	}
	g.message(hello(one))
	g.message(one + "color")
	g.loadFinished()
	if len(got) != 0 {
		t.Fatalf("delivered %q while the hello is confirmed", got)
	}
	answer[0](true)
	if want := []string{hello(one), one + "color", "finished"}; !slices.Equal(got, want) {
		t.Fatalf("delivered %q, want %q", got, want)
	}
	got = nil
	g.loadFinished()
	if want := []string{"finished"}; !slices.Equal(got, want) {
		t.Fatalf("with no hello held: delivered %q, want %q", got, want)
	}

	got = nil
	g.message(hello(one))
	g.message(one + "color")
	g.loadFinished()
	g.committed()
	g.message(hello(two))
	g.message(two + "color")
	answer[1](true)
	if want := []string{"finished"}; !slices.Equal(got, want) {
		t.Fatalf("after a commit: delivered %q, want %q", got, want)
	}
	answer[2](true)
	if want := []string{"finished", hello(two), two + "color"}; !slices.Equal(got, want) {
		t.Fatalf("delivered %q, want %q", got, want)
	}
}
