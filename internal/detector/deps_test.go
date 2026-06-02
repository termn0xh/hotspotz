package detector

import (
	"testing"
)

func TestParseOsRelease(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantID     string
		wantIDLike string
	}{
		{
			name: "ubuntu",
			content: `NAME="Ubuntu"
VERSION="22.04"
ID=ubuntu
ID_LIKE=debian`,
			wantID:     "ubuntu",
			wantIDLike: "debian",
		},
		{
			name: "fedora",
			content: `NAME="Fedora Linux"
ID=fedora`,
			wantID:     "fedora",
			wantIDLike: "",
		},
		{
			name: "arch",
			content: `NAME="Arch Linux"
ID=arch`,
			wantID:     "arch",
			wantIDLike: "",
		},
		{
			name: "unknown",
			content: `NAME="Weirdix"
ID=weirdix
ID_LIKE=gnu`,
			wantID:     "weirdix",
			wantIDLike: "gnu",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotID, gotIDLike := parseOsRelease(tt.content)
			if gotID != tt.wantID {
				t.Errorf("id: got %q, want %q", gotID, tt.wantID)
			}
			if gotIDLike != tt.wantIDLike {
				t.Errorf("id_like: got %q, want %q", gotIDLike, tt.wantIDLike)
			}
		})
	}
}

func TestInstallCmd(t *testing.T) {
	tests := []struct {
		distro string
		want   string
	}{
		{"apt", "sudo apt install -y hostapd dnsmasq"},
		{"dnf", "sudo dnf install -y hostapd dnsmasq"},
		{"pacman", "sudo pacman -S --noconfirm hostapd dnsmasq"},
		{"", ""},
	}
	for _, tt := range tests {
		got := InstallCmd(tt.distro)
		if got != tt.want {
			t.Errorf("InstallCmd(%q) = %q, want %q", tt.distro, got, tt.want)
		}
	}
}

func TestHasBin(t *testing.T) {
	if !HasBin("sh") {
		t.Error("expected HasBin(\"sh\") == true")
	}
	if HasBin("definitely-not-a-real-binary-xyz") {
		t.Error("expected HasBin(\"definitely-not-a-real-binary-xyz\") == false")
	}
}
