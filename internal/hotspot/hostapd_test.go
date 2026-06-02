package hotspot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderHostapdConf(t *testing.T) {
	got := renderHostapdConf("wlo1_ap", "test", "secretpwd", 36, "a")
	want := []string{
		"interface=wlo1_ap",
		"driver=nl80211",
		"ssid=test",
		"hw_mode=a",
		"channel=36",
		"wmm_enabled=1",
		"auth_algs=1",
		"wpa=2",
		"wpa_passphrase=secretpwd",
		"wpa_key_mgmt=WPA-PSK",
		"wpa_pairwise=CCMP",
		"rsn_pairwise=CCMP",
		"ieee80211n=1",
	}
	for _, line := range want {
		if !strings.Contains(got, line) {
			t.Errorf("config missing line: %q\ngot:\n%s", line, got)
		}
	}
}

func TestValidateHostapdInputs(t *testing.T) {
	longSSID := strings.Repeat("x", 33)
	longPass := strings.Repeat("p", 64)

	cases := []struct {
		name    string
		ssid    string
		pass    string
		channel int
		hwMode  string
		wantErr bool
	}{
		{"happy", "mynet", "password1", 6, "g", false},
		{"ssid empty", "", "password1", 6, "g", true},
		{"ssid too long", longSSID, "password1", 6, "g", true},
		{"pass too short", "mynet", "short", 6, "g", true},
		{"pass too long", "mynet", longPass, 6, "g", true},
		{"channel 0", "mynet", "password1", 0, "g", true},
		{"channel -1", "mynet", "password1", -1, "g", true},
		{"hwMode x", "mynet", "password1", 6, "x", true},
		{"hwMode empty", "mynet", "password1", 6, "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateHostapdInputs(tc.ssid, tc.pass, tc.channel, tc.hwMode)
			if tc.wantErr && err == nil {
				t.Error("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestWriteHostapdConfWritesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hostapd.conf")

	err := WriteHostapdConf(path, "wlo1_ap", "testnet", "mypassword", 6, "g")
	if err != nil {
		t.Fatalf("WriteHostapdConf: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	want := renderHostapdConf("wlo1_ap", "testnet", "mypassword", 6, "g")
	if string(data) != want {
		t.Errorf("file content mismatch\ngot:\n%s\nwant:\n%s", data, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("file mode = %o, want 0600", perm)
	}
}

func TestTailLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "log.txt")

	content := "line1\n\nline2\nline3\n\nline4\nline5\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	got := tailLines(path, 3)
	lines := strings.Split(got, "\n")
	if len(lines) != 3 {
		t.Errorf("got %d lines, want 3: %q", len(lines), got)
	}
	if lines[0] != "line3" || lines[1] != "line4" || lines[2] != "line5" {
		t.Errorf("wrong lines: %v", lines)
	}
}
