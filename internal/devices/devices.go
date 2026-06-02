package devices

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const leaseDuration = 12 * time.Hour

// Device represents a connected client.
type Device struct {
	MAC      string
	IP       string
	Hostname string
	Since    time.Time
}

// List returns devices from dnsmasq leases augmented with ip-neigh output.
// Missing leases file is not an error. ip neigh failure is logged, not fatal.
func List(leasesPath, apIface string) ([]Device, error) {
	var leases []Device
	data, err := os.ReadFile(leasesPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("read leases: %w", err)
	}
	if err == nil {
		leases = parseLeases(string(data))
	}

	out, err := exec.Command("ip", "neigh", "show", "dev", apIface).Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: ip neigh failed (non-fatal): %v\n", err)
		return leases, nil
	}

	neigh := parseNeigh(string(out))
	return merge(leases, neigh), nil
}

// parseLeases parses dnsmasq leases file content.
// Format: <expiry_unix> <mac> <ip> <hostname> <client-id>
func parseLeases(content string) []Device {
	var out []Device
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		expiry, err := parseUnix(fields[0])
		if err != nil {
			continue
		}
		hostname := fields[3]
		if hostname == "*" {
			hostname = ""
		}
		out = append(out, Device{
			MAC:      strings.ToLower(fields[1]),
			IP:       fields[2],
			Hostname: hostname,
			Since:    time.Unix(expiry, 0).Add(-leaseDuration),
		})
	}
	return out
}

// parseNeigh parses `ip neigh show dev <iface>` output.
// Only lines containing "lladdr" are valid.
func parseNeigh(content string) []Device {
	var out []Device
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, "lladdr") {
			continue
		}
		fields := strings.Fields(line)
		// find "lladdr" token and grab the next field as MAC
		for i, f := range fields {
			if f == "lladdr" && i+1 < len(fields) {
				out = append(out, Device{
					IP:  fields[0],
					MAC: strings.ToLower(fields[i+1]),
				})
				break
			}
		}
	}
	return out
}

// merge combines leases and neigh; leases take precedence on MAC collision.
func merge(leases, neigh []Device) []Device {
	seen := make(map[string]struct{}, len(leases))
	for _, d := range leases {
		seen[d.MAC] = struct{}{}
	}
	out := make([]Device, len(leases))
	copy(out, leases)
	for _, d := range neigh {
		if _, ok := seen[d.MAC]; !ok {
			out = append(out, d)
		}
	}
	return out
}

func parseUnix(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
