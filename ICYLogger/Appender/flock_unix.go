//go:build !windows

/*
 * cygologger License
 * -----------
 * (MIT, see LICENSE)
 */

package Appender

import (
	"os"
	"syscall"
)

// acquireFlock takes an exclusive (advisory) lock on the open log file and
// holds it until the file descriptor is closed. This lets a separate cleanup
// process (or a second instance of the same app) detect that the file is still
// being written by *another* process and avoid deleting a live log file.
//
// Advisory flock(2) locks are released automatically when the descriptor is
// closed, so closeFileLocked needs no explicit unlock.
func acquireFlock(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
}
