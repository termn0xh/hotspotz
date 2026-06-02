package hotspot

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var forwardPath = "/proc/sys/net/ipv4/ip_forward"

// EnableForward reads the current ip_forward value, writes "1\n", and
// returns the prior value so the caller can restore it later.
func EnableForward() (string, error) {
	return enableForwardAt(forwardPath)
}

// RestoreForward writes the prior value back to ip_forward.
// If prior is empty, defaults to "0".
func RestoreForward(prior string) error {
	return restoreForwardAt(forwardPath, prior)
}

func enableForwardAt(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	prior := strings.TrimSpace(string(data))
	if err := os.WriteFile(path, []byte("1\n"), 0644); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return prior, nil
}

func restoreForwardAt(path, prior string) error {
	if prior == "" {
		prior = "0"
	}
	if err := os.WriteFile(path, []byte(prior+"\n"), 0644); err != nil {
		return fmt.Errorf("restore %s: %w", path, err)
	}
	return nil
}

// AddRules inserts NAT masquerade + forwarding rules.
// Returns on first failure; caller's stop path handles cleanup.
func AddRules(wanIface, apIface, subnet string) error {
	if err := run("iptables", "-t", "nat", "-A", "POSTROUTING",
		"-o", wanIface, "-s", subnet, "-j", "MASQUERADE"); err != nil {
		return fmt.Errorf("add POSTROUTING: %w", err)
	}
	if err := run("iptables", "-A", "FORWARD",
		"-i", apIface, "-o", wanIface, "-j", "ACCEPT"); err != nil {
		return fmt.Errorf("add FORWARD ap->wan: %w", err)
	}
	if err := run("iptables", "-A", "FORWARD",
		"-i", wanIface, "-o", apIface, "-m", "state",
		"--state", "RELATED,ESTABLISHED", "-j", "ACCEPT"); err != nil {
		return fmt.Errorf("add FORWARD wan->ap: %w", err)
	}
	return nil
}

// RemoveRules deletes the three rules added by AddRules (reverse order).
// All three are attempted even on failure; errors are joined.
func RemoveRules(wanIface, apIface, subnet string) error {
	var errs []error

	if err := run("iptables", "-D", "FORWARD",
		"-i", wanIface, "-o", apIface, "-m", "state",
		"--state", "RELATED,ESTABLISHED", "-j", "ACCEPT"); err != nil {
		errs = append(errs, fmt.Errorf("del FORWARD wan->ap: %w", err))
	}
	if err := run("iptables", "-D", "FORWARD",
		"-i", apIface, "-o", wanIface, "-j", "ACCEPT"); err != nil {
		errs = append(errs, fmt.Errorf("del FORWARD ap->wan: %w", err))
	}
	if err := run("iptables", "-t", "nat", "-D", "POSTROUTING",
		"-o", wanIface, "-s", subnet, "-j", "MASQUERADE"); err != nil {
		errs = append(errs, fmt.Errorf("del POSTROUTING: %w", err))
	}

	return errors.Join(errs...)
}
