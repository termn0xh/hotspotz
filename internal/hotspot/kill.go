package hotspot

import (
	"os"
	"syscall"
	"time"
)

// killPID sends SIGTERM, waits 1 s for a graceful exit, then sends SIGKILL.
// Errors are ignored — this is best-effort cleanup used in rollback and stop paths.
func killPID(pid int) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		// Process not found — already gone.
		return nil
	}

	_ = proc.Signal(syscall.SIGTERM)
	time.Sleep(1 * time.Second)

	// SIGKILL is unconditional; ignore the error (process may already be dead).
	_ = proc.Signal(syscall.SIGKILL)
	return nil
}
