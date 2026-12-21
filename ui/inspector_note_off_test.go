//go:build mygo_noinspector

package ui

import "testing"

// Without the inspector no element leaves a note, and Inspect says so.
func TestNoNotesWithoutTheInspector(t *testing.T) {
	inspecting := true
	tt := NewTester(func() {
		inspecting = Current().Inspecting()
		Button("Save").InspectNote("*app.SaverWidget", nil)
	}, 400, 300)
	if inspecting || len(tt.h.notes) != 0 {
		t.Errorf("inspecting %v, %d notes", inspecting, len(tt.h.notes))
	}
	if tt.Inspect("Save") == nil {
		t.Error("Inspect gives no error")
	}
}
