//go:build windows

/*
 * cygologger License
 * -----------
 * (MIT, see LICENSE)
 */

package Appender

import "os"

// Windows has no flock(2); advisory file locking is unavailable. The no-op
// keeps the openFile call site portable. Cleanup protection on Windows relies
// on the existing single-process collectInUseFiles guard.
func acquireFlock(f *os.File) error { return nil }
