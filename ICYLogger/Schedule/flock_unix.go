//go:build !windows

/*
 * cygologger License
 * -----------
 * (MIT, see LICENSE)
 */

package Schedule

import (
	"os"
	"syscall"
)

// tryLockAndDelete attempts to take an exclusive non-blocking lock on the file
// at path. If the lock succeeds (no other process holds it) the file is removed
// and true is returned. If the lock cannot be acquired because another process
// owns it (a live writer), the file is left untouched and false is returned.
// This is the cross-process counterpart of collectInUseFiles, which only knows
// about the *current* process's open appenders.
func tryLockAndDelete(path string) bool {
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		// File vanished (rotated/removed) or is inaccessible: nothing to do.
		return false
	}
	defer f.Close()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		// EWOULDBLOCK / EACCES: another process holds the lock -> live writer.
		return false
	}
	// We own the lock, so no other process is writing. Unlock then remove.
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	_ = os.Remove(path)
	return true
}
