package detector

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

var (
	reIface   = regexp.MustCompile(`(?m)^\s+Interface\s+(\S+)`)
	reChannel = regexp.MustCompile(`channel\s+(\d+)\s+\((\d+)\s+MHz`)
	reSSID    = regexp.MustCompile(`(?m)^\s*ssid\s+(.+)$`)
)

// parseIwDev extracts Interface names from `iw dev` output.
func parseIwDev(raw string) []string {
	matches := reIface.FindAllStringSubmatch(raw, -1)
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

type routeEntry struct {
	Dev string `json:"dev"`
}

// parseRouteJSON extracts dev values from `ip -j route show default` JSON.
func parseRouteJSON(raw []byte) ([]string, error) {
	var entries []routeEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, fmt.Errorf("parse route json: %w", err)
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.Dev != "" {
			out = append(out, e.Dev)
		}
	}
	return out, nil
}

// parseIwDevInfo parses `iw dev <name> info` output.
func parseIwDevInfo(raw string) (channel int, freq int, ssid string, err error) {
	cm := reChannel.FindStringSubmatch(raw)
	if cm == nil {
		return 0, 0, "", fmt.Errorf("channel not found in iw output: %.120s", raw)
	}
	channel, err = strconv.Atoi(cm[1])
	if err != nil {
		return 0, 0, "", fmt.Errorf("parse channel: %w", err)
	}
	freq, err = strconv.Atoi(cm[2])
	if err != nil {
		return 0, 0, "", fmt.Errorf("parse freq: %w", err)
	}
	sm := reSSID.FindStringSubmatch(raw)
	if sm != nil {
		ssid = strings.TrimSpace(sm[1])
	}
	return channel, freq, ssid, nil
}

// wifiIfaces runs `iw dev` and returns all Interface names.
func wifiIfaces() ([]string, error) {
	out, err := runCmd("iw", "dev")
	if err != nil {
		return nil, err
	}
	return parseIwDev(string(out)), nil
}

// ActiveWiFi returns the WiFi interface carrying default-route traffic.
func ActiveWiFi() (string, error) {
	// Step 1: ip -j route show default, cross-ref with iw dev
	routeOut, routeErr := runCmd("ip", "-j", "route", "show", "default")
	iwOut, iwErr := runCmd("iw", "dev")

	if routeErr == nil && iwErr == nil {
		devs, err := parseRouteJSON(routeOut)
		if err == nil {
			wifis := parseIwDev(string(iwOut))
			wifiSet := make(map[string]bool, len(wifis))
			for _, w := range wifis {
				wifiSet[w] = true
			}
			for _, d := range devs {
				if wifiSet[d] {
					return d, nil
				}
			}
		}
	}

	// Step 2: fallback — first managed iface with an ssid
	if iwErr == nil {
		for _, iface := range parseIwDev(string(iwOut)) {
			info, err := runCmd("iw", "dev", iface, "info")
			if err != nil {
				continue
			}
			if reSSID.MatchString(string(info)) {
				return iface, nil
			}
		}
	}

	return "", errors.New("no active WiFi interface found (no default route on a WiFi device, no associated managed interface)")
}

// IfaceInfo returns channel, freq, and ssid for the named interface.
func IfaceInfo(name string) (channel int, freq int, ssid string, err error) {
	out, err := runCmd("iw", "dev", name, "info")
	if err != nil {
		return 0, 0, "", err
	}
	return parseIwDevInfo(string(out))
}

// runCmd runs a command and returns combined stdout; stderr included in error.
func runCmd(name string, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s %v: %w; stderr: %s", name, args, err, stderr.String())
	}
	return stdout.Bytes(), nil
}
