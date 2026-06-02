package hotspot

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Stop tears down a running hotspot. If state is present it performs a clean
// shutdown; otherwise it falls back to best-effort process killing.
// Individual cleanup steps are non-fatal — all are attempted before returning.
func Stop() error {
	state, err := Load()
	if err == nil {
		return stopWithState(state)
	}
	if !errors.Is(err, os.ErrNotExist) {
		// Unreadable state — warn and fall through to best-effort.
		fmt.Fprintf(os.Stderr, "hotspotz: warning: load state: %v\n", err)
	}
	return stopWithoutState()
}

func stopWithState(state State) error {
	if err := killPID(state.HostapdPID); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: kill hostapd (pid %d): %v\n", state.HostapdPID, err)
	}
	if err := killPID(state.DnsmasqPID); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: kill dnsmasq (pid %d): %v\n", state.DnsmasqPID, err)
	}

	if err := RemoveRules(state.WANIface, state.APIface, state.Subnet); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: remove iptables rules: %v\n", err)
	}

	if err := Destroy(state.APIface); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: destroy iface %s: %v\n", state.APIface, err)
	}

	prior := state.PriorForward
	if prior == "" {
		prior = "0"
	}
	if err := RestoreForward(prior); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: restore ip_forward: %v\n", err)
	}

	if err := Clear(); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: clear state: %v\n", err)
	}
	if err := ClearPID(); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: clear pid file: %v\n", err)
	}

	if err := cleanupTempFiles(); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: cleanup temp files: %v\n", err)
	}

	return nil
}

func stopWithoutState() error {
	fmt.Fprintln(os.Stderr, "hotspotz: state file missing — attempting best-effort cleanup")

	if err := exec.Command("pkill", "-TERM", "-f", "hostapd.*hotspotz").Run(); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: pkill hostapd: %v\n", err)
	}
	if err := exec.Command("pkill", "-TERM", "-f", "dnsmasq.*hotspotz").Run(); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: pkill dnsmasq: %v\n", err)
	}

	fmt.Fprintln(os.Stderr, "hotspotz: warning: cannot reconstruct WAN/AP interfaces — iptables rules may need manual removal")

	if err := cleanupTempFiles(); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: warning: cleanup temp files: %v\n", err)
	}

	return nil
}

// cleanupTempFiles removes all temp files written by start.go.
// Not-exist errors are silently ignored; other errors are joined and returned.
func cleanupTempFiles() error {
	paths := []string{
		HostapdConfPath,
		HostapdLogPath,
		DnsmasqConfPath,
		DnsmasqLogPath,
		DnsmasqLeasePath,
	}
	var errs []error
	for _, p := range paths {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("remove %s: %w", p, err))
		}
	}
	return errors.Join(errs...)
}
