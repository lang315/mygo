package atomicfile_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/internal/atomicfile"
)

func TestWriteReplacesTheContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte("old and longer"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := atomicfile.Write(path, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Errorf("the file holds %q, want %q", got, "new")
	}
}

// A target that cannot be replaced, a folder here, fails the write: what was
// there stays, and so does nothing else.
func TestWriteThatFailsChangesNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	old := filepath.Join(path, "old")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := atomicfile.Write(path, []byte("new"), 0o600); err == nil {
		t.Error("writing over a folder succeeded")
	}
	if got, err := os.ReadFile(old); string(got) != "kept" {
		t.Errorf("the old content is %q (%v), want %q", got, err, "kept")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("the folder holds %v, want state.json alone", entries)
	}
}
