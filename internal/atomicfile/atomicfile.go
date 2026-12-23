// Package atomicfile replaces the small state files of apps whole: a power cut
// or a full disk leaves the old content or the new, not an empty file.
// Documents of the user need more (see writeFileSafely in package mygo).
package atomicfile

import (
	"math/rand/v2"
	"os"
	"strconv"

	"github.com/egoist/mygo/internal/fsretry"
)

// Write writes data to a new file beside path and renames it to path once it
// is on the disk. The file has the permissions perm, less the umask.
func Write(path string, data []byte, perm os.FileMode) error {
	// O_EXCL, so a name taken fails the write and overwrites nothing.
	tmp := path + "." + strconv.FormatUint(rand.Uint64(), 36) + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = fsretry.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}
