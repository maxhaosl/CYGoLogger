//go:build windows

/*
 * cygologger License
 * -----------
 * (MIT, see LICENSE)
 */

package Schedule

import "os"

// Windows has no flock(2); the single-process cleanup model already protects
// in-use files via collectInUseFiles. This falls back to a plain remove so the
// call sites compile and behave as before the cross-process guard was added.
func tryLockAndDelete(path string) bool {
	return os.Remove(path) == nil
}
