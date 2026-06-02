package detector

import (
	"errors"
	"os"
	"os/exec"
	"strings"
)

// aptIDs, dnfIDs, pacmanIDs are the known distro IDs for each package manager.
var (
	aptIDs    = map[string]bool{"ubuntu": true, "debian": true, "pop": true, "linuxmint": true, "mint": true}
	dnfIDs    = map[string]bool{"fedora": true, "rhel": true, "centos": true, "rocky": true, "almalinux": true}
	pacmanIDs = map[string]bool{"arch": true, "manjaro": true, "endeavouros": true}
)

// parseOsRelease extracts ID and ID_LIKE values from /etc/os-release content.
func parseOsRelease(content string) (id, idLike string) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ID=") {
			id = strings.ToLower(strings.Trim(strings.TrimPrefix(line, "ID="), `"`))
		} else if strings.HasPrefix(line, "ID_LIKE=") {
			idLike = strings.ToLower(strings.Trim(strings.TrimPrefix(line, "ID_LIKE="), `"`))
		}
	}
	return
}

// classifyID maps a single distro ID token to a package manager string.
func classifyID(id string) string {
	if aptIDs[id] {
		return "apt"
	}
	if dnfIDs[id] {
		return "dnf"
	}
	if pacmanIDs[id] {
		return "pacman"
	}
	return ""
}

// Distro reads /etc/os-release and returns "apt", "dnf", "pacman", or "".
func Distro() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return ""
	}
	id, idLike := parseOsRelease(string(data))
	if pm := classifyID(id); pm != "" {
		return pm
	}
	// fallback: check each token in ID_LIKE
	for _, tok := range strings.Fields(idLike) {
		if pm := classifyID(tok); pm != "" {
			return pm
		}
	}
	return ""
}

// HasBin reports whether name is found on PATH.
func HasBin(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// InstallCmd returns the install command for the given distro string.
func InstallCmd(distro string) string {
	switch distro {
	case "apt":
		return "sudo apt install -y hostapd dnsmasq"
	case "dnf":
		return "sudo dnf install -y hostapd dnsmasq"
	case "pacman":
		return "sudo pacman -S --noconfirm hostapd dnsmasq"
	}
	return ""
}

// CheckDeps checks that hostapd and dnsmasq are on PATH.
func CheckDeps() error {
	var missing []string
	for _, bin := range []string{"hostapd", "dnsmasq"} {
		if !HasBin(bin) {
			missing = append(missing, bin)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	msg := "missing required dependencies: " + strings.Join(missing, ", ") + "\n"
	distro := Distro()
	if cmd := InstallCmd(distro); cmd != "" {
		msg += "install with: " + cmd
	} else {
		msg += "install " + strings.Join(missing, ", ") + " manually (unknown distribution; check /etc/os-release)"
	}
	return errors.New(msg)
}
