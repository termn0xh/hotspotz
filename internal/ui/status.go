package ui

import (
	"fmt"
	"io"
	"time"

	"github.com/termnh/hotspotz/internal/devices"
	"github.com/termnh/hotspotz/internal/hotspot"
)

const (
	ansiGreen = "\033[32m"
	ansiReset = "\033[0m"
)

// PrintSuccess prints the hotspot-up banner including credentials and a WiFi
// QR code (if generation succeeds) to w.
func PrintSuccess(state hotspot.State, w io.Writer) {
	fmt.Fprintf(w, "%shotspotz: hotspot is up%s\n\n", ansiGreen, ansiReset)
	fmt.Fprintf(w, "  SSID:    %s\n", state.SSID)
	fmt.Fprintf(w, "  Pass:    %s\n", state.Pass)
	fmt.Fprintf(w, "  IP:      %s\n", state.Gateway)
	fmt.Fprintf(w, "  Iface:   %s (channel %d)\n", state.APIface, state.Channel)
	fmt.Fprintf(w, "  PIDs:    hostapd=%d dnsmasq=%d\n\n", state.HostapdPID, state.DnsmasqPID)

	qr, err := WiFiQRTerm(state.SSID, state.Pass)
	if err == nil {
		fmt.Fprintf(w, "scan to connect:\n%s\n", qr)
	}
}

// PrintStatus prints current hotspot status and connected device list to w.
// If state is nil, the hotspot is not running.
func PrintStatus(state *hotspot.State, devs []devices.Device, w io.Writer) {
	if state == nil {
		fmt.Fprintln(w, "hotspotz: not running")
		return
	}

	uptime := time.Since(state.StartedAt).Round(time.Second)
	fmt.Fprintln(w, "hotspotz: running")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  SSID:        %s\n", state.SSID)
	fmt.Fprintf(w, "  Iface:       %s (channel %d)\n", state.APIface, state.Channel)
	fmt.Fprintf(w, "  Gateway:     %s\n", state.Gateway)
	fmt.Fprintf(w, "  Uptime:      %s\n", uptime)
	fmt.Fprintf(w, "  Devices:     %d\n\n", len(devs))

	if len(devs) == 0 {
		return
	}

	fmt.Fprintf(w, "%-18s %-16s %-20s %s\n", "MAC", "IP", "HOSTNAME", "SINCE")
	for _, d := range devs {
		since := sinceStr(d.Since)
		fmt.Fprintf(w, "%-18s %-16s %-20s %s\n", d.MAC, d.IP, d.Hostname, since)
	}
}

func sinceStr(t time.Time) string {
	if t.IsZero() {
		return "(unknown)"
	}
	return time.Since(t).Round(time.Second).String() + " ago"
}
