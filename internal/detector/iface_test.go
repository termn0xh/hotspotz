package detector

import (
	"testing"
)

const iwDevFixture = `phy#0
	Interface wlo1
		ifindex 3
		wdev 0x1
		addr aa:bb:cc:dd:ee:ff
		ssid MyWiFi
		type managed
		channel 36 (5180 MHz), width: 80 MHz, center1: 5210 MHz
		txpower 22.00 dBm
`

const iwDevInfoFixture5G = `Interface wlo1
	ifindex 3
	wdev 0x1
	addr aa:bb:cc:dd:ee:ff
	ssid MyWiFi
	type managed
	channel 36 (5180 MHz), width: 80 MHz, center1: 5210 MHz
`

const iwDevInfoFixture24G = `Interface wlan0
	ifindex 4
	wdev 0x2
	addr 11:22:33:44:55:66
	ssid Foo
	type managed
	channel 6 (2437 MHz), width: 20 MHz
`

const iwDevInfoNoChannel = `Interface wlo1
	ifindex 3
	ssid MyWiFi
	type managed
`

const iwDevInfoNoSSID = `Interface wlo1
	ifindex 3
	type managed
	channel 36 (5180 MHz), width: 80 MHz, center1: 5210 MHz
`

const routeJSONFixture = `[{"dst":"default","gateway":"192.168.1.1","dev":"wlo1","protocol":"dhcp","metric":600,"flags":[]}]`

func TestParseIwDev(t *testing.T) {
	ifaces := parseIwDev(iwDevFixture)
	if len(ifaces) != 1 || ifaces[0] != "wlo1" {
		t.Errorf("parseIwDev: got %v, want [wlo1]", ifaces)
	}
}

func TestParseIwDevMultiple(t *testing.T) {
	raw := iwDevFixture + `phy#1
	Interface wlan1
		ifindex 5
`
	ifaces := parseIwDev(raw)
	if len(ifaces) != 2 || ifaces[0] != "wlo1" || ifaces[1] != "wlan1" {
		t.Errorf("parseIwDev multi: got %v", ifaces)
	}
}

func TestParseIwDevInfo5G(t *testing.T) {
	ch, freq, ssid, err := parseIwDevInfo(iwDevInfoFixture5G)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch != 36 {
		t.Errorf("channel: got %d, want 36", ch)
	}
	if freq != 5180 {
		t.Errorf("freq: got %d, want 5180", freq)
	}
	if ssid != "MyWiFi" {
		t.Errorf("ssid: got %q, want MyWiFi", ssid)
	}
}

func TestParseIwDevInfo24G(t *testing.T) {
	ch, freq, ssid, err := parseIwDevInfo(iwDevInfoFixture24G)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch != 6 {
		t.Errorf("channel: got %d, want 6", ch)
	}
	if freq != 2437 {
		t.Errorf("freq: got %d, want 2437", freq)
	}
	if ssid != "Foo" {
		t.Errorf("ssid: got %q, want Foo", ssid)
	}
}

func TestParseIwDevInfoMissingChannel(t *testing.T) {
	_, _, _, err := parseIwDevInfo(iwDevInfoNoChannel)
	if err == nil {
		t.Error("expected error for missing channel, got nil")
	}
}

func TestParseIwDevInfoNoSSID(t *testing.T) {
	ch, freq, ssid, err := parseIwDevInfo(iwDevInfoNoSSID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ch != 36 || freq != 5180 {
		t.Errorf("got ch=%d freq=%d", ch, freq)
	}
	if ssid != "" {
		t.Errorf("ssid: got %q, want empty", ssid)
	}
}

func TestParseRouteJSON(t *testing.T) {
	devs, err := parseRouteJSON([]byte(routeJSONFixture))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(devs) != 1 || devs[0] != "wlo1" {
		t.Errorf("parseRouteJSON: got %v, want [wlo1]", devs)
	}
}

func TestParseRouteJSONEmpty(t *testing.T) {
	devs, err := parseRouteJSON([]byte(`[]`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(devs) != 0 {
		t.Errorf("expected empty slice, got %v", devs)
	}
}
