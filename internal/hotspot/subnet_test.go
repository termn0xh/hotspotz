package hotspot

import (
	"testing"
)

func TestSubnetAddrs(t *testing.T) {
	tests := []struct {
		cidr       string
		wantGW     string
		wantStart  string
		wantEnd    string
		wantMask   string
		wantErrStr string
	}{
		{
			cidr:      "192.168.50.0/24",
			wantGW:    "192.168.50.1",
			wantStart: "192.168.50.10",
			wantEnd:   "192.168.50.100",
			wantMask:  "24",
		},
		{
			cidr:      "10.0.0.0/24",
			wantGW:    "10.0.0.1",
			wantStart: "10.0.0.10",
			wantEnd:   "10.0.0.100",
			wantMask:  "24",
		},
		{
			cidr:      "10.0.0.0/8",
			wantGW:    "10.0.0.1",
			wantStart: "10.0.0.10",
			wantEnd:   "10.0.0.100",
			wantMask:  "8",
		},
		{
			cidr:       "not-a-cidr",
			wantErrStr: "parse cidr",
		},
	}

	for _, tc := range tests {
		t.Run(tc.cidr, func(t *testing.T) {
			gw, start, end, mask, err := subnetAddrs(tc.cidr)
			if tc.wantErrStr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tc.wantErrStr)
				}
				if got := err.Error(); len(got) == 0 {
					t.Fatalf("error string empty")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gw != tc.wantGW {
				t.Errorf("gateway: got %q want %q", gw, tc.wantGW)
			}
			if start != tc.wantStart {
				t.Errorf("rangeStart: got %q want %q", start, tc.wantStart)
			}
			if end != tc.wantEnd {
				t.Errorf("rangeEnd: got %q want %q", end, tc.wantEnd)
			}
			if mask != tc.wantMask {
				t.Errorf("mask: got %q want %q", mask, tc.wantMask)
			}
		})
	}
}
