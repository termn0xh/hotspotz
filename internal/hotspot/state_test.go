package hotspot

import (
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func testState() State {
	return State{
		WANIface:     "wlan0",
		APIface:      "wlan0_ap",
		SSID:         "TestNet",
		Pass:         "s3cr3t!",
		Subnet:       "192.168.50.0/24",
		Gateway:      "192.168.50.1",
		HostapdPID:   1234,
		DnsmasqPID:   5678,
		PriorForward: "1",
		Channel:      6,
		StartedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
	}
}

func TestSaveLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/state.json"

	orig := testState()
	if err := saveTo(path, orig); err != nil {
		t.Fatalf("saveTo: %v", err)
	}

	got, err := loadFrom(path)
	if err != nil {
		t.Fatalf("loadFrom: %v", err)
	}

	// Compare each field; time.Time needs .Equal().
	if got.WANIface != orig.WANIface { t.Errorf("WANIface: got %q want %q", got.WANIface, orig.WANIface) }
	if got.APIface != orig.APIface { t.Errorf("APIface: got %q want %q", got.APIface, orig.APIface) }
	if got.SSID != orig.SSID { t.Errorf("SSID: got %q want %q", got.SSID, orig.SSID) }
	if got.Pass != orig.Pass { t.Errorf("Pass: got %q want %q", got.Pass, orig.Pass) }
	if got.Subnet != orig.Subnet { t.Errorf("Subnet: got %q want %q", got.Subnet, orig.Subnet) }
	if got.Gateway != orig.Gateway { t.Errorf("Gateway: got %q want %q", got.Gateway, orig.Gateway) }
	if got.HostapdPID != orig.HostapdPID { t.Errorf("HostapdPID: got %d want %d", got.HostapdPID, orig.HostapdPID) }
	if got.DnsmasqPID != orig.DnsmasqPID { t.Errorf("DnsmasqPID: got %d want %d", got.DnsmasqPID, orig.DnsmasqPID) }
	if got.PriorForward != orig.PriorForward { t.Errorf("PriorForward: got %q want %q", got.PriorForward, orig.PriorForward) }
	if got.Channel != orig.Channel { t.Errorf("Channel: got %d want %d", got.Channel, orig.Channel) }
	if !got.StartedAt.Equal(orig.StartedAt) { t.Errorf("StartedAt: got %v want %v", got.StartedAt, orig.StartedAt) }
}

func TestSaveFileMode(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/state.json"
	if err := saveTo(path, testState()); err != nil {
		t.Fatalf("saveTo: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("mode: got %o want 0600", perm)
	}
}

func TestLoadMissing(t *testing.T) {
	_, err := loadFrom("/tmp/hotspotz_no_such_file_test.state")
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("want os.ErrNotExist, got %v", err)
	}
}

func TestClearIdempotent(t *testing.T) {
	dir := t.TempDir()
	if err := clearAt(dir + "/nonexistent"); err != nil {
		t.Errorf("clearAt nonexistent: want nil, got %v", err)
	}
}

func TestWritePIDFormat(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/hotspotz.pid"
	if err := writePIDTo(path, 1234, 5678); err != nil {
		t.Fatalf("writePIDTo: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	want := fmt.Sprintf("%d\n%d\n", 1234, 5678)
	if got := string(data); got != want {
		t.Errorf("PID file content: got %q want %q", got, want)
	}
}
