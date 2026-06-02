package detector

import (
	"fmt"
	"os/exec"
)

// NMRunning returns true iff NetworkManager is currently active.
// Returns false if systemctl is not on PATH.
func NMRunning() bool {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false
	}
	cmd := exec.Command("systemctl", "is-active", "--quiet", "NetworkManager")
	return cmd.Run() == nil
}

// NMUnmanage tells NetworkManager to stop managing the given interface.
// Returns nil silently if nmcli is not on PATH (NM not present).
func NMUnmanage(iface string) error {
	if _, err := exec.LookPath("nmcli"); err != nil {
		return nil
	}
	_, err := runCmd("nmcli", "device", "set", iface, "managed", "no")
	if err != nil {
		return fmt.Errorf("nmcli unmanage %s: %w", iface, err)
	}
	return nil
}
