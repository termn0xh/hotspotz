package hotspot

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCleanupTempFilesIdempotent(t *testing.T) {
	dir := t.TempDir()

	orig := [5]string{HostapdConfPath, HostapdLogPath, DnsmasqConfPath, DnsmasqLogPath, DnsmasqLeasePath}
	HostapdConfPath = filepath.Join(dir, "hostapd.conf")
	HostapdLogPath = filepath.Join(dir, "hostapd.log")
	DnsmasqConfPath = filepath.Join(dir, "dnsmasq.conf")
	DnsmasqLogPath = filepath.Join(dir, "dnsmasq.log")
	DnsmasqLeasePath = filepath.Join(dir, "dnsmasq.leases")
	t.Cleanup(func() {
		HostapdConfPath = orig[0]
		HostapdLogPath = orig[1]
		DnsmasqConfPath = orig[2]
		DnsmasqLogPath = orig[3]
		DnsmasqLeasePath = orig[4]
	})

	paths := []string{HostapdConfPath, HostapdLogPath, DnsmasqConfPath, DnsmasqLogPath, DnsmasqLeasePath}
	for _, p := range paths {
		if err := os.WriteFile(p, []byte{}, 0600); err != nil {
			t.Fatalf("create %s: %v", p, err)
		}
	}

	if err := cleanupTempFiles(); err != nil {
		t.Fatalf("first call: %v", err)
	}
	for _, p := range paths {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("expected %s to be removed", p)
		}
	}

	// Second call — all files already gone; should be idempotent.
	if err := cleanupTempFiles(); err != nil {
		t.Fatalf("second call (idempotent): %v", err)
	}
}

func TestStopWithoutState(t *testing.T) {
	dir := t.TempDir()

	origState := StatePath
	StatePath = filepath.Join(dir, "no-such-state.json")
	t.Cleanup(func() { StatePath = origState })

	// Capture stderr.
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stderr = w

	stopErr := Stop()

	w.Close()
	os.Stderr = old
	var buf bytes.Buffer
	io.Copy(&buf, r)
	r.Close()

	if stopErr != nil {
		t.Fatalf("Stop() returned non-nil error: %v", stopErr)
	}

	out := buf.String()
	if want := "state file missing"; !bytes.Contains([]byte(out), []byte(want)) {
		t.Errorf("expected stderr to contain %q, got: %s", want, out)
	}
}
