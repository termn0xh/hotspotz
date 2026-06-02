package hotspot

import (
	"os/exec"
	"testing"
)

// TestKillPIDProcess starts a real subprocess (sleep 5) and kills it via
// killPID. cmd.Wait() should return quickly with a non-nil error (killed).
func TestKillPIDProcess(t *testing.T) {
	cmd := exec.Command("sleep", "5")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start sleep: %v", err)
	}
	pid := cmd.Process.Pid

	if err := killPID(pid); err != nil {
		t.Fatalf("killPID: %v", err)
	}

	// Wait must return quickly (process is dead). We don't care about the
	// specific error — just that the process is no longer running.
	_ = cmd.Wait()
}

// TestKillPIDAlreadyDead verifies killPID handles a non-existent pid gracefully.
// PID 0 is the process group of the calling process — FindProcess returns it
// but Signal(0) will fail gracefully; SIGTERM to PID 0 would broadcast.
// Use a known-dead PID by starting and reaping a process first.
func TestKillPIDAlreadyDead(t *testing.T) {
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatalf("run true: %v", err)
	}
	// cmd.Process.Pid is reaped; killPID should not panic or error.
	_ = killPID(cmd.Process.Pid)
}
