package sudo

import (
	"fmt"
	"os"
	"syscall"
)

// IsRoot reports whether the current process is running as root.
// Useful for status-style commands that warn but don't re-exec.
func IsRoot() bool {
	return os.Geteuid() == 0
}

// EnsureRoot re-execs the current binary under sudo if not already root.
// On success the call never returns — exec replaces the process image.
// Returns an error only if resolution of the executable path fails or
// if syscall.Exec itself fails (which it only does before exec succeeds).
func EnsureRoot() error {
	if IsRoot() {
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("hotspotz: cannot resolve own path: %w", err)
	}

	// -E preserves the caller's environment inside the sudo session.
	// A successful Exec never returns; any return means failure.
	err = syscall.Exec("/usr/bin/sudo", append([]string{"sudo", "-E", exe}, os.Args[1:]...), os.Environ())
	return fmt.Errorf("hotspotz: failed to re-exec with sudo: %w", err)
}
