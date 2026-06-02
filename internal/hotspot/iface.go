package hotspot

import (
	"bytes"
	"fmt"
	"os/exec"
)

const maxIfaceLen = 15 // Linux IFNAMSIZ - 1

// VirtName derives the virtual AP iface name from the WAN base name.
// Linux caps iface names at 15 chars, so we truncate base to make room for "_ap".
func VirtName(base string) string {
	suffix := "_ap"
	if len(base)+len(suffix) > maxIfaceLen {
		base = base[:maxIfaceLen-len(suffix)]
	}
	return base + suffix
}

// Exists reports whether the named interface is present on the system.
func Exists(name string) bool {
	return exec.Command("ip", "link", "show", name).Run() == nil
}

// Create adds a virtual AP interface on top of the WAN WiFi card.
// "__ap" is the iw type for a software-AP (hostapd) virtual interface.
func Create(base, virt string) error {
	return run("iw", "dev", base, "interface", "add", virt, "type", "__ap")
}

// Destroy removes the virtual interface. No-op if it doesn't exist.
func Destroy(virt string) error {
	if !Exists(virt) {
		return nil
	}
	return run("iw", "dev", virt, "del")
}

// SetUp brings the interface up (equivalent to `ip link set <name> up`).
func SetUp(name string) error {
	return run("ip", "link", "set", name, "up")
}

// AssignIP flushes any existing addresses then assigns the given CIDR.
// Flushing first avoids duplicate-address errors on re-use.
func AssignIP(name, cidr string) error {
	if err := run("ip", "addr", "flush", "dev", name); err != nil {
		return err
	}
	return run("ip", "addr", "add", cidr, "dev", name)
}

// run executes a command and returns a wrapped error that includes the
// command name and stderr, making failures easy to diagnose.
func run(name string, args ...string) error {
	var stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %v: %w; stderr: %s", name, args, err, stderr.String())
	}
	return nil
}
