// SPDX-License-Identifier: Apache-2.0

package store

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// ErrPartLocked indicates that a .part file is held by another llair
// process. The caller should surface this as "another download is in
// progress" rather than retrying.
var ErrPartLocked = errors.New("part file is locked by another process")

// TryLock takes a non-blocking exclusive advisory lock (flock) on f.
// The lock is released when f is closed or the process exits.
//
// Filesystems that do not support flock (ENOTSUP, ENOLCK) are treated
// as "lock acquired" — graceful degradation. The behavior that fails
// loudly is only for real contention (EWOULDBLOCK).
func TryLock(f *os.File) error {
	err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if err == nil {
		return nil
	}
	if errors.Is(err, unix.EWOULDBLOCK) {
		return ErrPartLocked
	}
	return nil
}

// Unlock releases an advisory lock held on f. Closing the file also
// releases the lock, so callers that close f don't need to call Unlock
// first — it's provided for completeness.
func Unlock(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_UN)
}

// ProbePartLock reports whether path is currently flock'd by another
// process. active=true means some other process holds an exclusive
// lock (download in progress). known=false means the probe could not
// be performed (file missing, unsupported filesystem) — callers should
// display this as "unknown" rather than reclaimable.
func ProbePartLock(path string) (active, known bool) {
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return false, false
	}
	defer f.Close()

	err = unix.Flock(int(f.Fd()), unix.LOCK_SH|unix.LOCK_NB)
	if err == nil {
		_ = unix.Flock(int(f.Fd()), unix.LOCK_UN)
		return false, true
	}
	if errors.Is(err, unix.EWOULDBLOCK) {
		return true, true
	}
	return false, false
}
