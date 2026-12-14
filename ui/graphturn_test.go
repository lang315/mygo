package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/wait"
)

// A dialog opened from a Tester's handler is measured on the app's main
// thread while the Tester's handler runs on the test's goroutine: the
// measure waits for the Tester's turn at the signals' graph, which is the
// process's, instead of using it at the same time.
func TestMeasureHeightWaitsForATestersTurn(t *testing.T) {
	parked, release := make(chan struct{}), make(chan struct{})
	tt := NewTester(func() {
		Button("Open").OnClick(func() {
			close(parked)
			<-release
		})
	}, 300, 100)
	clicked := make(chan error, 1)
	go func() { clicked <- tt.Click("Open") }()
	wait.For(t, "the handler to run", parked)
	measured := make(chan float32, 1)
	go func() { measured <- View(func() { Text("Really delete?") }).MeasureHeight(300, 1) }()
	wait.Until(t, "the measure to wait or end", func() bool {
		graphTurn.mu.Lock()
		defer graphTurn.mu.Unlock()
		return graphTurn.waiting > 0 || len(measured) > 0
	})
	if len(measured) > 0 {
		t.Fatal("measured while a Tester's handler used the graph")
	}
	close(release)
	if err := wait.For(t, "the click", clicked); err != nil {
		t.Fatal(err)
	}
	if h := wait.For(t, "the measure", measured); h <= 0 {
		t.Errorf("height %v", h)
	}
}
