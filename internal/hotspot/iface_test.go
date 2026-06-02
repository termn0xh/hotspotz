package hotspot

import "testing"

// exec-driven functions require root + WiFi card; tested via integration only.

func TestVirtName(t *testing.T) {
	cases := []struct {
		base string
		want string
	}{
		{"wlo1", "wlo1_ap"},
		{"wlan0", "wlan0_ap"},
		// 15-char base: truncate to 12 so total fits in 15
		{"wlx1234567890ab", "wlx123456789_ap"},
		{"a", "a_ap"},
		// another 15-char base
		{"verylongifaceXX", "verylongifac_ap"},
	}
	for _, c := range cases {
		got := VirtName(c.base)
		if got != c.want {
			t.Errorf("VirtName(%q) = %q, want %q", c.base, got, c.want)
		}
		if len(got) > maxIfaceLen {
			t.Errorf("VirtName(%q) = %q exceeds %d chars", c.base, got, maxIfaceLen)
		}
	}
}
