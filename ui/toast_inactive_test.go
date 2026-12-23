package ui

import (
	"testing"
	"time"
)

// A toast's time stops while a window that has had the keyboard is not the
// active one, so that it does not come and go behind others.
func TestToastWaitsInAnInactiveWindow(t *testing.T) {
	var ctx *Context
	tt := NewTester(func() {
		ctx = cur()
		Text("x")
	}, 400, 300)
	t.Cleanup(tt.Close)
	tt.SetFocused(true)
	ctx.Toast("Saved")
	tt.Advance(3 * time.Second)
	tt.SetWindowActive(false)
	tt.Advance(time.Minute)
	if !tt.HasText("Saved") {
		t.Fatal("the toast went while its window was not active")
	}
	// The second left of its time goes on.
	tt.SetWindowActive(true)
	tt.Advance(900 * time.Millisecond)
	if !tt.HasText("Saved") {
		t.Error("the toast lost time")
	}
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Saved") {
		t.Error("the toast stays after its time")
	}
	// One added meanwhile waits too.
	tt.SetWindowActive(false)
	ctx.Toast("Sent")
	tt.Advance(time.Minute)
	if !tt.HasText("Sent") {
		t.Error("a toast added to an inactive window went")
	}
}

// A window that never had the keyboard, as one shown inactive, may never
// be active: its toasts close all the same.
func TestToastClosesInAWindowNeverActive(t *testing.T) {
	var ctx *Context
	tt := NewTester(func() {
		ctx = cur()
		Text("x")
	}, 400, 300)
	t.Cleanup(tt.Close)
	tt.SetWindowActive(false)
	ctx.Toast("Saved")
	tt.Advance(5 * time.Second)
	if tt.HasText("Saved") {
		t.Error("the toast stays after its time")
	}
}

// The pointer resting on a toast of a window that stops being active: its
// time runs again only once neither holds it.
func TestToastHoverAndInactivity(t *testing.T) {
	var ctx *Context
	tt := NewTester(func() {
		ctx = cur()
		Text("x")
	}, 400, 300)
	t.Cleanup(tt.Close)
	tt.SetFocused(true)
	ctx.Toast("Saved")
	tt.Advance(3 * time.Second)
	tt.Hover("Saved")
	tt.SetWindowActive(false)
	tt.Advance(10 * time.Second)
	tt.MoveTo(Point{5, 5})
	tt.Advance(10 * time.Second)
	tt.Hover("Saved")
	tt.SetWindowActive(true)
	tt.Advance(10 * time.Second)
	if !tt.HasText("Saved") {
		t.Fatal("the toast went while the pointer rested on it")
	}
	tt.MoveTo(Point{5, 5})
	tt.Advance(900 * time.Millisecond)
	if !tt.HasText("Saved") {
		t.Error("the toast lost time")
	}
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("Saved") {
		t.Error("the toast stays after its time")
	}
}
