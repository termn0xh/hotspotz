package ui

import (
	"strings"
	"testing"
)

func TestWiFiQRString(t *testing.T) {
	tests := []struct {
		name string
		ssid string
		pass string
		want string
	}{
		{
			name: "plain",
			ssid: "Foo",
			pass: "bar1234",
			want: "WIFI:T:WPA;S:Foo;P:bar1234;;",
		},
		{
			name: "special chars in ssid and pass",
			ssid: "a;b",
			pass: `c\d`,
			want: `WIFI:T:WPA;S:a\;b;P:c\\d;;`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := WiFiQRString(tc.ssid, tc.pass)
			if got != tc.want {
				t.Errorf("WiFiQRString(%q, %q) = %q, want %q", tc.ssid, tc.pass, got, tc.want)
			}
		})
	}
}

func TestWiFiQRTerm(t *testing.T) {
	got, err := WiFiQRTerm("Foo", "12345678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(got) == "" {
		t.Error("expected non-empty QR string")
	}
}
