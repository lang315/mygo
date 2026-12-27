package main

import (
	"maps"
	"path/filepath"
	"syscall"
	"testing"
)

// TestReadDirRenaming takes snapshots of embedded directories and native
// sources while another process renames one of their subdirectories,
// holding it open for deletion as a rename does: the watcher must not take
// it for missing.
func TestReadDirRenaming(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"web/assets/logo.svg": "x", "web/index.html": "x",
		"native/src/lib.c": "x", "native/lib.h": "x"})
	for _, c := range []struct {
		in  *buildInputs
		sub string
	}{
		{&buildInputs{embedTrees: []string{filepath.Join(dir, "web")}}, "web/assets"},
		{&buildInputs{natives: []string{filepath.Join(dir, "native")}}, "native/src"},
	} {
		before := snapshot(c.in)
		p, err := syscall.UTF16PtrFromString(filepath.Join(dir, filepath.FromSlash(c.sub)))
		if err != nil {
			t.Fatal(err)
		}
		const deleteAccess = 0x00010000 // DELETE
		h, err := syscall.CreateFile(p, deleteAccess,
			syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,
			nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
		if err != nil {
			t.Fatal(err)
		}
		during := snapshot(c.in)
		syscall.CloseHandle(h)
		if !maps.Equal(before, during) {
			t.Errorf("%s held open for deletion: snapshot %v, want %v", c.sub, during, before)
		}
	}
}
