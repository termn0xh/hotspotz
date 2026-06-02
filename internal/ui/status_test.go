package ui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/termnh/hotspotz/internal/devices"
	"github.com/termnh/hotspotz/internal/hotspot"
)

func TestPrintStatusNotRunning(t *testing.T) {
	var buf bytes.Buffer
	PrintStatus(nil, nil, &buf)
	out := buf.String()
	if !strings.Contains(out, "not running") {
		t.Errorf("expected 'not running' in output, got: %q", out)
	}
}

func TestPrintStatusRunning(t *testing.T) {
	state := &hotspot.State{
		SSID:       "TestNet",
		APIface:    "wlan1",
		Channel:    6,
		Gateway:    "192.168.50.1",
		StartedAt:  time.Now().Add(-5 * time.Minute),
		HostapdPID: 1234,
		DnsmasqPID: 5678,
	}
	devs := []devices.Device{
		{MAC: "aa:bb:cc:dd:ee:ff", IP: "192.168.50.10", Hostname: "my-laptop", Since: time.Now().Add(-3 * time.Minute)},
		{MAC: "11:22:33:44:55:66", IP: "192.168.50.11", Hostname: "phone", Since: time.Now().Add(-1 * time.Minute)},
	}
	var buf bytes.Buffer
	PrintStatus(state, devs, &buf)
	out := buf.String()

	checks := []string{"TestNet", "192.168.50.1", "aa:bb:cc:dd:ee:ff", "11:22:33:44:55:66", "my-laptop", "phone"}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output, got: %q", want, out)
		}
	}
}

func TestPrintSuccess(t *testing.T) {
	state := hotspot.State{
		SSID:       "MyHotspot",
		Pass:       "secret99",
		Gateway:    "10.0.0.1",
		APIface:    "wlan1",
		Channel:    11,
		HostapdPID: 100,
		DnsmasqPID: 200,
	}
	var buf bytes.Buffer
	PrintSuccess(state, &buf)
	out := buf.String()

	for _, want := range []string{"MyHotspot", "secret99"} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in output, got: %q", want, out)
		}
	}
}
