package devices

import (
	"testing"
	"time"
)

// TestParseLeases covers happy path, wildcard hostname, malformed lines, empty.
func TestParseLeases(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		input := `1717369200 aa:bb:cc:dd:ee:ff 192.168.50.10 my-laptop 01:aa:bb:cc:dd:ee:ff
1717372800 11:22:33:44:55:66 192.168.50.11 phone 01:11:22:33:44:55:66
`
		devs := parseLeases(input)
		if len(devs) != 2 {
			t.Fatalf("want 2 devices, got %d", len(devs))
		}

		d0 := devs[0]
		if d0.MAC != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("MAC: want aa:bb:cc:dd:ee:ff, got %s", d0.MAC)
		}
		if d0.IP != "192.168.50.10" {
			t.Errorf("IP: want 192.168.50.10, got %s", d0.IP)
		}
		if d0.Hostname != "my-laptop" {
			t.Errorf("Hostname: want my-laptop, got %s", d0.Hostname)
		}
		wantSince := time.Unix(1717369200, 0).Add(-12 * time.Hour)
		if !d0.Since.Equal(wantSince) {
			t.Errorf("Since: want %v, got %v", wantSince, d0.Since)
		}
	})

	t.Run("wildcard hostname becomes empty", func(t *testing.T) {
		input := "1717369200 aa:bb:cc:dd:ee:ff 192.168.50.10 * 01:aa:bb:cc:dd:ee:ff\n"
		devs := parseLeases(input)
		if len(devs) != 1 {
			t.Fatalf("want 1, got %d", len(devs))
		}
		if devs[0].Hostname != "" {
			t.Errorf("want empty hostname, got %q", devs[0].Hostname)
		}
	})

	t.Run("malformed lines skipped", func(t *testing.T) {
		input := `not-a-number aa:bb:cc:dd:ee:ff 192.168.50.10 host id
toofew fields
1717369200 aa:bb:cc:dd:ee:ff 192.168.50.10 good-host id
`
		devs := parseLeases(input)
		if len(devs) != 1 {
			t.Fatalf("want 1 good device, got %d", len(devs))
		}
	})

	t.Run("empty input", func(t *testing.T) {
		devs := parseLeases("")
		if len(devs) != 0 {
			t.Errorf("want empty slice, got %v", devs)
		}
	})
}

// TestParseNeigh covers happy path, no-lladdr entries, empty.
func TestParseNeigh(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		input := `192.168.50.10 lladdr aa:bb:cc:dd:ee:ff REACHABLE
192.168.50.11 lladdr 11:22:33:44:55:66 STALE
`
		devs := parseNeigh(input)
		if len(devs) != 2 {
			t.Fatalf("want 2 devices, got %d", len(devs))
		}
		if devs[0].IP != "192.168.50.10" || devs[0].MAC != "aa:bb:cc:dd:ee:ff" {
			t.Errorf("unexpected dev[0]: %+v", devs[0])
		}
		if devs[1].IP != "192.168.50.11" || devs[1].MAC != "11:22:33:44:55:66" {
			t.Errorf("unexpected dev[1]: %+v", devs[1])
		}
	})

	t.Run("entries without lladdr skipped", func(t *testing.T) {
		input := `192.168.50.10 lladdr aa:bb:cc:dd:ee:ff REACHABLE
192.168.50.99 FAILED
`
		devs := parseNeigh(input)
		if len(devs) != 1 {
			t.Fatalf("want 1 device, got %d", len(devs))
		}
	})

	t.Run("empty input", func(t *testing.T) {
		devs := parseNeigh("")
		if len(devs) != 0 {
			t.Errorf("want empty slice, got %v", devs)
		}
	})
}

// TestMerge verifies precedence and inclusion rules.
func TestMerge(t *testing.T) {
	lease := Device{MAC: "aa:bb:cc:dd:ee:ff", IP: "192.168.50.10", Hostname: "laptop", Since: time.Unix(1000, 0)}
	neighSame := Device{MAC: "aa:bb:cc:dd:ee:ff", IP: "192.168.50.10"} // same MAC
	neighNew := Device{MAC: "11:22:33:44:55:66", IP: "192.168.50.11"}  // new MAC

	result := merge([]Device{lease}, []Device{neighSame, neighNew})

	if len(result) != 2 {
		t.Fatalf("want 2 devices, got %d", len(result))
	}

	// lease entry preserved (hostname present)
	if result[0].Hostname != "laptop" {
		t.Errorf("lease should take precedence; got hostname %q", result[0].Hostname)
	}

	// neighbor-only entry appended
	if result[1].MAC != "11:22:33:44:55:66" {
		t.Errorf("want neighbor MAC 11:22:33:44:55:66, got %s", result[1].MAC)
	}
	if !result[1].Since.IsZero() {
		t.Errorf("neighbor-only Since should be zero, got %v", result[1].Since)
	}

	t.Run("lease-only entry appears", func(t *testing.T) {
		r := merge([]Device{lease}, nil)
		if len(r) != 1 || r[0].MAC != lease.MAC {
			t.Errorf("lease-only entry missing: %+v", r)
		}
	})
}
