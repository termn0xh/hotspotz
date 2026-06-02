package hotspot

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

// State holds all runtime data needed to inspect or tear down a live hotspot.
type State struct {
	WANIface     string    `json:"wan_iface"`
	APIface      string    `json:"ap_iface"`
	SSID         string    `json:"ssid"`
	Pass         string    `json:"pass"`
	Subnet       string    `json:"subnet"`
	Gateway      string    `json:"gateway"`
	HostapdPID   int       `json:"hostapd_pid"`
	DnsmasqPID   int       `json:"dnsmasq_pid"`
	PriorForward string    `json:"prior_forward"`
	Channel      int       `json:"channel"`
	StartedAt    time.Time `json:"started_at"`
}

var (
	StatePath = "/tmp/hotspotz.state"
	PIDPath   = "/tmp/hotspotz.pid"
)

// Save JSON-marshals s (indented) and writes to StatePath with mode 0600.
func Save(s State) error { return saveTo(StatePath, s) }

// Load reads and unmarshals StatePath. Returns os.ErrNotExist if file is absent.
func Load() (State, error) { return loadFrom(StatePath) }

// Clear removes StatePath. Idempotent: missing file is not an error.
func Clear() error { return clearAt(StatePath) }

// WritePID writes hostapdPID and dnsmasqPID (one per line) to PIDPath, mode 0644.
func WritePID(hostapdPID, dnsmasqPID int) error {
	return writePIDTo(PIDPath, hostapdPID, dnsmasqPID)
}

// ClearPID removes PIDPath. Idempotent.
func ClearPID() error { return clearAt(PIDPath) }

// --- helpers (exported for test isolation) ---

func saveTo(path string, s State) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal state: %w", err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("write state: %w", err)
	}
	return nil
}

func loadFrom(path string) (State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return State{}, os.ErrNotExist
		}
		return State{}, fmt.Errorf("read state: %w", err)
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, fmt.Errorf("unmarshal state: %w", err)
	}
	return s, nil
}

func clearAt(path string) error {
	err := os.Remove(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func writePIDTo(path string, hostapdPID, dnsmasqPID int) error {
	content := fmt.Sprintf("%d\n%d\n", hostapdPID, dnsmasqPID)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("write pid file: %w", err)
	}
	return nil
}
