package hotspot

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// renderDnsmasqConf returns the dnsmasq config text for the given params.
func renderDnsmasqConf(iface, gateway, rangeStart, rangeEnd, leasesPath string) string {
	return fmt.Sprintf(`interface=%s
bind-interfaces
dhcp-range=%s,%s,12h
dhcp-option=3,%s
dhcp-option=6,8.8.8.8,8.8.4.4
log-dhcp
dhcp-leasefile=%s
`, iface, rangeStart, rangeEnd, gateway, leasesPath)
}

// validateDnsmasqInputs checks all required fields and that IPs parse.
func validateDnsmasqInputs(iface, gateway, rangeStart, rangeEnd, leasesPath string) error {
	if iface == "" {
		return fmt.Errorf("iface must not be empty")
	}
	if leasesPath == "" {
		return fmt.Errorf("leasesPath must not be empty")
	}
	for _, pair := range []struct{ name, val string }{
		{"gateway", gateway},
		{"rangeStart", rangeStart},
		{"rangeEnd", rangeEnd},
	} {
		if pair.val == "" {
			return fmt.Errorf("%s must not be empty", pair.name)
		}
		if net.ParseIP(pair.val) == nil {
			return fmt.Errorf("%s %q is not a valid IP", pair.name, pair.val)
		}
	}
	return nil
}

// WriteDnsmasqConf validates inputs and writes the dnsmasq config to path.
// Mode 0644 — no secrets in this file.
func WriteDnsmasqConf(path, iface, gateway, rangeStart, rangeEnd, leasesPath string) error {
	if err := validateDnsmasqInputs(iface, gateway, rangeStart, rangeEnd, leasesPath); err != nil {
		return err
	}
	conf := renderDnsmasqConf(iface, gateway, rangeStart, rangeEnd, leasesPath)
	return os.WriteFile(path, []byte(conf), 0644)
}

// StartDnsmasq launches dnsmasq with --no-daemon, redirects output to logPath,
// and waits 1 s to confirm the process is still alive.
// Returns the pid on success. Caller is responsible for stopping the process.
func StartDnsmasq(confPath, logPath string) (int, error) {
	lf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return 0, fmt.Errorf("open log: %w", err)
	}
	defer lf.Close()

	cmd := exec.Command("dnsmasq", "--no-daemon", "--conf-file="+confPath, "--log-facility="+logPath)
	cmd.Stdout = lf
	cmd.Stderr = lf

	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("dnsmasq start: %w", err)
	}
	pid := cmd.Process.Pid

	time.Sleep(1 * time.Second)

	proc, err := os.FindProcess(pid)
	if err != nil || proc.Signal(syscall.Signal(0)) != nil {
		tail := tailLines(logPath, 30)
		return 0, fmt.Errorf("dnsmasq died: %s", tail)
	}

	return pid, nil
}
