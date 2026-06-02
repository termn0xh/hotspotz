package hotspot

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// renderHostapdConf returns the hostapd config text for the given params.
func renderHostapdConf(iface, ssid, pass string, channel int, hwMode string) string {
	return fmt.Sprintf(`interface=%s
driver=nl80211
ssid=%s
hw_mode=%s
channel=%d
wmm_enabled=1
auth_algs=1
wpa=2
wpa_passphrase=%s
wpa_key_mgmt=WPA-PSK
wpa_pairwise=CCMP
rsn_pairwise=CCMP
ieee80211n=1
`, iface, ssid, hwMode, channel, pass)
}

// validateHostapdInputs checks WPA2 and hostapd constraints.
// WPA2 passphrase must be 8–63 ASCII chars (802.11i §8.4.2).
func validateHostapdInputs(ssid, pass string, channel int, hwMode string) error {
	if len(ssid) < 1 || len(ssid) > 32 {
		return fmt.Errorf("ssid must be 1–32 chars, got %d", len(ssid))
	}
	if len(pass) < 8 || len(pass) > 63 {
		return fmt.Errorf("passphrase must be 8–63 chars, got %d", len(pass))
	}
	if channel <= 0 {
		return fmt.Errorf("channel must be > 0, got %d", channel)
	}
	if hwMode != "a" && hwMode != "g" {
		return fmt.Errorf("hw_mode must be \"a\" or \"g\", got %q", hwMode)
	}
	return nil
}

// tailLines reads up to n last non-empty lines from path. Best-effort.
func tailLines(path string, n int) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if t := strings.TrimSpace(sc.Text()); t != "" {
			lines = append(lines, t)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// WriteHostapdConf validates inputs and writes the hostapd config to path.
// Mode 0600 because the file contains the WPA2 passphrase.
func WriteHostapdConf(path, iface, ssid, pass string, channel int, hwMode string) error {
	if err := validateHostapdInputs(ssid, pass, channel, hwMode); err != nil {
		return err
	}
	conf := renderHostapdConf(iface, ssid, pass, channel, hwMode)
	return os.WriteFile(path, []byte(conf), 0600)
}

// StartHostapd launches hostapd under confPath, tees output to logPath,
// and waits 2 s to confirm the process is still alive.
// 2 s is long enough for hostapd to fail fast (bad config / channel conflict)
// but short enough not to block the caller unnecessarily.
// The process is left running; caller is responsible for stopping it.
func StartHostapd(confPath, logPath string) (int, error) {
	lf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return 0, fmt.Errorf("open log: %w", err)
	}
	defer lf.Close()

	cmd := exec.Command("hostapd", confPath)
	cmd.Stdout = lf
	cmd.Stderr = lf

	if err := cmd.Start(); err != nil {
		return 0, fmt.Errorf("hostapd start: %w", err)
	}
	pid := cmd.Process.Pid

	time.Sleep(2 * time.Second)

	proc, err := os.FindProcess(pid)
	if err != nil || proc.Signal(syscall.Signal(0)) != nil {
		// Process already dead — collect last log lines for diagnosis.
		tail := tailLines(logPath, 30)
		msg := fmt.Sprintf("hostapd died: %s", tail)
		if strings.Contains(tail, "channel") {
			msg += " (hint: channel mismatch — STA and AP must share the same channel; check `iw dev <iface> info`)"
		}
		return 0, fmt.Errorf("%s", msg)
	}

	return pid, nil
}
