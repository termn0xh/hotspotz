package hotspot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderDnsmasqConf(t *testing.T) {
	got := renderDnsmasqConf("wlo1_ap", "192.168.50.1", "192.168.50.10", "192.168.50.100", "/tmp/hotspotz-dnsmasq.leases")
	want := []string{
		"interface=wlo1_ap",
		"bind-interfaces",
		"dhcp-range=192.168.50.10,192.168.50.100,12h",
		"dhcp-option=3,192.168.50.1",
		"dhcp-option=6,8.8.8.8,8.8.4.4",
		"log-dhcp",
		"dhcp-leasefile=/tmp/hotspotz-dnsmasq.leases",
	}
	for _, line := range want {
		if !strings.Contains(got, line) {
			t.Errorf("config missing line: %q\ngot:\n%s", line, got)
		}
	}
}

func TestValidateDnsmasqInputs(t *testing.T) {
	cases := []struct {
		name       string
		iface      string
		gateway    string
		rangeStart string
		rangeEnd   string
		leasesPath string
		wantErr    bool
	}{
		{
			name:       "happy",
			iface:      "wlo1_ap",
			gateway:    "192.168.50.1",
			rangeStart: "192.168.50.10",
			rangeEnd:   "192.168.50.100",
			leasesPath: "/tmp/hotspotz-dnsmasq.leases",
			wantErr:    false,
		},
		{
			name:       "empty iface",
			iface:      "",
			gateway:    "192.168.50.1",
			rangeStart: "192.168.50.10",
			rangeEnd:   "192.168.50.100",
			leasesPath: "/tmp/hotspotz-dnsmasq.leases",
			wantErr:    true,
		},
		{
			name:       "empty leasesPath",
			iface:      "wlo1_ap",
			gateway:    "192.168.50.1",
			rangeStart: "192.168.50.10",
			rangeEnd:   "192.168.50.100",
			leasesPath: "",
			wantErr:    true,
		},
		{
			name:       "non-IP gateway",
			iface:      "wlo1_ap",
			gateway:    "not-an-ip",
			rangeStart: "192.168.50.10",
			rangeEnd:   "192.168.50.100",
			leasesPath: "/tmp/hotspotz-dnsmasq.leases",
			wantErr:    true,
		},
		{
			name:       "non-IP rangeStart",
			iface:      "wlo1_ap",
			gateway:    "192.168.50.1",
			rangeStart: "bad",
			rangeEnd:   "192.168.50.100",
			leasesPath: "/tmp/hotspotz-dnsmasq.leases",
			wantErr:    true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateDnsmasqInputs(tc.iface, tc.gateway, tc.rangeStart, tc.rangeEnd, tc.leasesPath)
			if tc.wantErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestWriteDnsmasqConfWritesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "dnsmasq.conf")

	err := WriteDnsmasqConf(path, "wlo1_ap", "192.168.50.1", "192.168.50.10", "192.168.50.100", "/tmp/hotspotz-dnsmasq.leases")
	if err != nil {
		t.Fatalf("WriteDnsmasqConf: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	want := renderDnsmasqConf("wlo1_ap", "192.168.50.1", "192.168.50.10", "192.168.50.100", "/tmp/hotspotz-dnsmasq.leases")
	if string(data) != want {
		t.Errorf("file content mismatch\ngot:\n%s\nwant:\n%s", data, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0644 {
		t.Errorf("file mode = %o, want 0644", perm)
	}
}
