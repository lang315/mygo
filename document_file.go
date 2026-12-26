package mygo

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// fileStamp tells whether a file changed: its modification time and size
// as the document last read or wrote it, as NSDocument and VS Code
// compare them.
type fileStamp struct {
	ModTime int64 `json:"modTime"` // Unix nanoseconds
	Size    int64 `json:"size"`
	// file is the file's identity, by which a document finds the file
	// where another app renamed it (findMoved, findRenamed), and tells it
	// replaced by one of the same modification time and size, as cp -p
	// and rsync -t make. It is not ok where the system gives none, or
	// its volume doesn't keep them (localVolume), and recovery doesn't
	// keep it: same then compares modification times and sizes alone.
	file fileWatchGone
}

// fileIdentity is the identity of a file, when the system tells one: the
// file itself whatever name it has later, which lets a document find its
// file where another app renamed it (see findMoved).
type fileIdentity struct {
	id fileWatchID
	ok bool
}

// fileRead is what a look at a file saw of it.
type fileRead struct {
	stamp fileStamp
}

func identityOf(info os.FileInfo) fileIdentity {
	id, ok := fileWatchIdentity(StatIdentity(info))
	return fileIdentity{id, ok}
}

func readOf(info os.FileInfo, path string) fileRead {
	return fileRead{stampOf(info, path)}
}

// statRead looks at the file at path as statStamp does.
func statRead(path string) (fileRead, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fileRead{}, nil
	}
	if err != nil {
		return fileRead{}, err
	}
	return readOf(info, path), nil
}

// stampOf returns the stamp of the file at path, which info describes.
func stampOf(info os.FileInfo, path string) fileStamp {
	id, ok := fileWatchIdentity(StatIdentity(info))
	ok = ok && id.volume != 0 && id.index != 0 && localFile(path, id.volume)
	id.typ = info.Mode().Type()
	return fileStamp{ModTime: info.ModTime().UnixNano(), Size: info.Size(), file: fileWatchGone{id, ok}}
}

// localFile reports whether the file at path, on volume, is on a local
// volume. Another app may rename it once a read looked at it through its
// handle, which leaves no path to judge: then its directory is judged, if
// the file was on the directory's own volume, and not a symlink's target
// on another.
func localFile(path string, volume uint64) bool {
	if localVolume(path) {
		return true
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	dir := filepath.Dir(path)
	info, err := os.Stat(dir)
	if err != nil {
		return false
	}
	id, ok := fileWatchIdentity(StatIdentity(info))
	return ok && id.volume == volume && localVolume(dir)
}

// same reports whether s and t stamp the same content: the same file, when
// both know which, with the same modification time and size.
func (s fileStamp) same(t fileStamp) bool {
	return s.ModTime == t.ModTime && s.Size == t.Size && !(s.file.ok && t.file.ok && s.file.id != t.file.id)
}

// statStamp returns the stamp of the file at path; ok is false when it
// doesn't exist.
func statStamp(path string) (s fileStamp, ok bool, err error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return fileStamp{}, false, nil
	}
	if err != nil {
		return fileStamp{}, false, err
	}
	return stampOf(info, path), true, nil
}

// writeOp is why a document is written.
type writeOp int

const (
	writeSave      writeOp = iota // to its file, unless another app changed it
	writeAutosave                 // as writeSave, without asking anything
	writeOverwrite                // to its file, whatever is there
	writeSaveAs                   // to another file, which the document becomes
)

// writeMoved is called when a write moved the document, before it is added
// to the recent documents; tests replace it.
var writeMoved = func() {}

// writeLocked is write's part that holds b.io, released by defer so a panic in
// the app's Write or Equal leaves it unlocked. moved says the path changed.
func (b *docBase) writeLocked(target string, op writeOp) (moved, wrote bool, err error) {
	snap := b.ops.capture()
	b.io.Lock()
	defer b.io.Unlock()
	b.mu.Lock()
	if b.closed && op == writeAutosave {
		b.mu.Unlock()
		return false, false, nil
	}
	known, deleted := b.stamp, b.deleted
	if op != writeSaveAs {
		target = b.path // where a rename since moved it
	}
	b.mu.Unlock()
	if op == writeSave || op == writeAutosave {
		now, exists, err := statStamp(target)
		if err != nil {
			return false, false, err
		}
		if exists && (!now.same(known) || deleted) {
			b.mu.Lock()
			was := b.conflict
			b.conflict, b.deleted = true, false
			b.mu.Unlock()
			if !was {
				b.notify()
			}
			return false, false, ErrDocumentChanged
		}
	}
	written, err := writeFileSafely(target, snap.write)
	if err != nil {
		return false, false, err
	}
	b.mu.Lock()
	settle := b.ops.markSaved(snap)
	b.savedAt = snap.at
	b.stamp = written.stamp
	b.conflict, b.deleted = false, false
	moved = target != b.path
	if moved {
		b.path = target
		b.readOnly = false
	}
	b.dirtySince = time.Time{}
	b.backupFails = 0 // saved: the recovery copy's failures no longer delay
	if b.edited {
		b.dirtySince = time.Now() // edited while it was written
	}
	b.scheduleLocked()
	drop := !b.edited && b.backedUp != 0
	b.mu.Unlock()
	// Equal is the app's and may read the document, so it runs with the
	// lock down — the same rule ImageCache.ask follows (0487c37b).
	if settle != nil && settle() {
		drop = true
	}
	if drop {
		b.kind.recovery.remove(b)
	}
	return moved, true, nil
}

// write writes the document to target. It reports whether it wrote
// anything: a document whose file another app changed is not written
// (ErrDocumentChanged), but marked in conflict.
func (b *docBase) write(target string, op writeOp) (bool, error) {
	moved, wrote, err := b.writeLocked(target, op)
	if !wrote {
		return false, err
	}
	// Unlocked: addRecent waits for the main thread, which may wait for b.io.
	if moved {
		writeMoved()
		addRecent(target)
		b.watch()
	}
	b.notify()
	return true, nil
}

// reload reads b's file again and makes it the content.
func (b *docBase) reload() error { return b.reloadIf("", false) }

// reloadIf is reload, but with unedited it keeps the content of a document
// that was edited since the caller saw it unedited, and puts it in conflict
// with the file, which changed under the edit. With DocumentsOptions.Equal,
// an edit undone to what the file had since is still an edit here: the
// file changing meanwhile is a conflict, not a silent reload. An empty path
// is the document's own, read once io is held: a rename or a save as cannot
// move it from under the read.
func (b *docBase) reloadIf(path string, unedited bool) error {
	b.io.Lock()
	if path == "" {
		path = b.Path()
	}
	v, read, err := b.kind.readFile(path)
	if err != nil {
		b.io.Unlock()
		return err
	}
	b.mu.Lock()
	if unedited && b.path != path {
		b.mu.Unlock() // saved as or moved while it was read: the look is of another file
		b.io.Unlock()
		return nil
	}
	if unedited && (b.edited || b.changes != b.savedAt) {
		// changes != savedAt covers an edit that Set stored and is still
		// asking Equal about, which has not set edited yet.
		changed := !b.conflict || b.deleted
		b.conflict, b.deleted = true, false
		b.mu.Unlock()
		b.io.Unlock()
		if changed {
			b.notify()
		}
		return nil
	}
	b.ops.replace(v)
	b.stamp = read.stamp
	b.conflict, b.deleted = false, false
	b.readOnly = !fileWritable(path)
	b.dirtySince = time.Time{}
	b.scheduleLocked()
	backedUp := b.backedUp != 0
	b.mu.Unlock()
	b.io.Unlock()
	if backedUp {
		b.kind.recovery.remove(b)
	}
	postMain(func() {
		fire(&b.onReload)
		if w := b.parent(); w != nil {
			emitDocumentReload(w)
		}
	})
	b.notify()
	return nil
}

// ownedByOther is fileOwnedByOther, which tests replace.
var ownedByOther = fileOwnedByOther

// writeFileSafely writes a file as NSDocument and GIO do: into a new file
// next to it, flushed to the disk, which then replaces it, keeping its
// metadata (Backend.ReplaceFile), so that a crash or a full disk never
// leaves half a file. A symlink's target is replaced, and a file with
// other hard links, one another user owns, or in a directory the user can't
// create files in, is written in place, as GIO does.
func writeFileSafely(path string, write func(io.Writer) error) (fileRead, error) {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	info, err := os.Stat(path)
	exists := err == nil
	if exists && (fileLinks(info) > 1 || ownedByOther(info)) {
		return writeFileInPlace(path, write)
	}
	tmp, err := createSibling(path)
	if err != nil {
		if exists && errors.Is(err, fs.ErrPermission) {
			return writeFileInPlace(path, write)
		}
		return fileRead{}, err
	}
	name := tmp.Name()
	err = writeAndSync(tmp, write)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	replacing := err == nil
	if replacing {
		err = backend().ReplaceFile(path, name)
	}
	if err != nil {
		if _, serr := os.Lstat(path); replacing && exists && errors.Is(serr, fs.ErrNotExist) {
			// The system removed the file and could not put the new one in
			// its place (ReplaceFileW's ERROR_UNABLE_TO_MOVE_REPLACEMENT):
			// the sibling is the only copy left, so it stays. One that
			// could not be written holds no contents to keep.
			return fileRead{}, fmt.Errorf("%w; the new contents are in %s", err, name)
		}
		os.Remove(name)
		return fileRead{}, err
	}
	return statRead(path)
}

// createSibling creates a hidden file next to path, with the permissions
// new files get (the umask applies).
func createSibling(path string) (*os.File, error) {
	dir, base := filepath.Split(path)
	for range 10 {
		f, err := os.OpenFile(filepath.Join(dir, "."+base+"."+randomText()[:8]+".tmp"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
	return nil, errors.New("mygo: cannot create a temporary file next to " + path)
}

func writeFileInPlace(path string, write func(io.Writer) error) (fileRead, error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return fileRead{}, err
	}
	err = writeAndSync(f, write)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fileRead{}, err
	}
	return statRead(path)
}

func writeAndSync(f *os.File, write func(io.Writer) error) error {
	if err := write(f); err != nil {
		return err
	}
	return f.Sync()
}
