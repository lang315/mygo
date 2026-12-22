//go:build (darwin && !ios) || dragonfly || freebsd || (linux && !android) || netbsd || openbsd

package download

import (
	"os"
	"syscall"
)

// Lock takes an exclusive lock on the file path, which it creates, and
// returns what releases it. When another process (or another call) holds
// it, Lock calls wait, if set, then waits for it. The system releases the
// lock too when the process ends, so a process that dies downloading
// leaves no stale lock behind.
func Lock(path string, wait func()) (unlock func(), err error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	how := syscall.LOCK_EX | syscall.LOCK_NB
	for {
		err = syscall.Flock(int(f.Fd()), how)
		if err == syscall.EWOULDBLOCK && how&syscall.LOCK_NB != 0 {
			if wait != nil {
				wait()
			}
			how = syscall.LOCK_EX
			continue
		}
		if err != syscall.EINTR {
			break
		}
	}
	if err != nil {
		f.Close()
		return nil, &os.PathError{Op: "flock", Path: path, Err: err}
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}

// TryLock opens the file path, which it creates, and takes an exclusive
// lock on it without waiting: it returns nil while another process holds
// it. Closing the file releases the lock, as does the process's end.
func TryLock(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	for {
		err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err != syscall.EINTR {
			break
		}
	}
	if err == syscall.EWOULDBLOCK {
		f.Close()
		return nil, nil
	}
	if err != nil {
		f.Close()
		return nil, &os.PathError{Op: "flock", Path: path, Err: err}
	}
	return f, nil
}
