package hotspot

import (
	"fmt"
	"os"
	"time"

	"github.com/termnh/hotspotz/internal/config"
	"github.com/termnh/hotspotz/internal/detector"
)

// File-level path vars are declared here (used by start + stop flows).
var (
	HostapdConfPath  = "/tmp/hotspotz-hostapd.conf"
	HostapdLogPath   = "/tmp/hotspotz-hostapd.log"
	DnsmasqConfPath  = "/tmp/hotspotz-dnsmasq.conf"
	DnsmasqLogPath   = "/tmp/hotspotz-dnsmasq.log"
	DnsmasqLeasePath = "/tmp/hotspotz-dnsmasq.leases"
)

// StartOpts carries optional overrides for the Start call.
// Zero values mean "use config defaults".
type StartOpts struct {
	SSID  string
	Pass  string
	Iface string
}

// Start brings up the hotspot. It:
//  1. Resolves the WAN iface and reads the current channel.
//  2. Creates a virtual AP interface on the same physical radio.
//  3. Starts hostapd + dnsmasq and enables NAT forwarding.
//
// On any failure after partial setup the function calls rollback to
// undo completed steps before returning the error.
func Start(opts StartOpts) (State, error) {
	// ── 1. Resolve WAN iface ──────────────────────────────────────────────
	wan := opts.Iface
	if wan == "" {
		var err error
		wan, err = detector.ActiveWiFi()
		if err != nil {
			return State{}, fmt.Errorf("detect wifi: %w", err)
		}
	}

	// ── 2. Get channel ────────────────────────────────────────────────────
	channel, _, _, err := detector.IfaceInfo(wan)
	if err != nil {
		return State{}, fmt.Errorf("iface info %s: %w", wan, err)
	}
	if channel == 0 {
		return State{}, fmt.Errorf("iface %s reported channel 0 (not associated?); connect to a network first", wan)
	}

	// ── 3. Validate AP+STA combo ──────────────────────────────────────────
	if err := detector.EnsureAPSTA(); err != nil {
		return State{}, err
	}

	// ── 4. Check deps (hostapd, dnsmasq, iw, iptables) ───────────────────
	if err := detector.CheckDeps(); err != nil {
		return State{}, err
	}

	// ── 5. Resolve config + apply overrides ──────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		return State{}, fmt.Errorf("load config: %w", err)
	}
	ssid := cfg.SSID
	pass := cfg.Password
	if opts.SSID != "" {
		ssid = opts.SSID
	}
	if opts.Pass != "" {
		pass = opts.Pass
	}

	// ── 6. Compute subnet vars ────────────────────────────────────────────
	gateway, rangeStart, rangeEnd, mask, err := subnetAddrs(cfg.Subnet)
	if err != nil {
		return State{}, fmt.Errorf("subnet math: %w", err)
	}

	hwMode := detector.HWMode(channel)

	// partial tracks what we've done so rollback can undo it on error.
	partial := State{
		WANIface: wan,
		Subnet:   cfg.Subnet,
	}

	// ── 7. Create virtual iface ───────────────────────────────────────────
	virt := VirtName(wan)
	partial.APIface = virt
	if !Exists(virt) {
		if err := Create(wan, virt); err != nil {
			rollback(partial)
			return State{}, fmt.Errorf("create virt iface: %w", err)
		}
	}

	// ── 8. Unmanage NetworkManager ────────────────────────────────────────
	// NM failures are non-fatal: older NM versions may not support 'device set',
	// and hostapd will still bind to the interface directly.
	if detector.NMRunning() {
		if err := detector.NMUnmanage(virt); err != nil {
			fmt.Fprintf(os.Stderr, "hotspotz: NM unmanage warning (non-fatal): %v\n", err)
		}
	}

	// ── 9. Write hostapd conf ─────────────────────────────────────────────
	if err := WriteHostapdConf(HostapdConfPath, virt, ssid, pass, channel, hwMode); err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("write hostapd conf: %w", err)
	}

	// ── 10. Write dnsmasq conf ────────────────────────────────────────────
	if err := WriteDnsmasqConf(DnsmasqConfPath, virt, gateway, rangeStart, rangeEnd, DnsmasqLeasePath); err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("write dnsmasq conf: %w", err)
	}

	// ── 11. Start hostapd ─────────────────────────────────────────────────
	hpid, err := StartHostapd(HostapdConfPath, HostapdLogPath)
	if err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("start hostapd: %w", err)
	}
	partial.HostapdPID = hpid

	// ── 12. Bring up virt + assign IP ─────────────────────────────────────
	if err := SetUp(virt); err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("set up %s: %w", virt, err)
	}
	if err := AssignIP(virt, gateway+"/"+mask); err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("assign ip: %w", err)
	}

	// ── 13. Start dnsmasq ─────────────────────────────────────────────────
	dpid, err := StartDnsmasq(DnsmasqConfPath, DnsmasqLogPath)
	if err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("start dnsmasq: %w", err)
	}
	partial.DnsmasqPID = dpid

	// ── 14. Enable IP forwarding ──────────────────────────────────────────
	prior, err := EnableForward()
	if err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("enable forward: %w", err)
	}
	partial.PriorForward = prior

	// ── 15. Add iptables rules ────────────────────────────────────────────
	if err := AddRules(wan, virt, cfg.Subnet); err != nil {
		rollback(partial)
		return State{}, fmt.Errorf("add iptables rules: %w", err)
	}

	// ── 16. Save state ────────────────────────────────────────────────────
	state := State{
		WANIface:     wan,
		APIface:      virt,
		SSID:         ssid,
		Pass:         pass,
		Subnet:       cfg.Subnet,
		Gateway:      gateway,
		HostapdPID:   hpid,
		DnsmasqPID:   dpid,
		PriorForward: prior,
		Channel:      channel,
		StartedAt:    time.Now(),
	}
	if err := Save(state); err != nil {
		// Non-fatal: hotspot is live; state loss only affects 'stop' command.
		fmt.Fprintf(os.Stderr, "hotspotz: save state warning (non-fatal): %v\n", err)
	}
	if err := WritePID(hpid, dpid); err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: write pid warning (non-fatal): %v\n", err)
	}

	return state, nil
}

// rollback does best-effort cleanup of a partial Start. Each step is
// attempted even if prior steps fail — we want to clean up as much as
// possible. Errors are discarded because we're already in an error path.
func rollback(s State) {
	if s.DnsmasqPID > 0 {
		killPID(s.DnsmasqPID)
	}
	if s.HostapdPID > 0 {
		killPID(s.HostapdPID)
	}
	if s.WANIface != "" && s.APIface != "" && s.Subnet != "" {
		_ = RemoveRules(s.WANIface, s.APIface, s.Subnet)
	}
	if s.PriorForward != "" {
		_ = RestoreForward(s.PriorForward)
	}
	if s.APIface != "" {
		_ = Destroy(s.APIface)
	}
}
