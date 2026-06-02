# hotspotz

CLI WiFi AP+STA hotspot manager for Linux. Single static Go binary.

---

## Features

- Auto-detect WAN interface, channel, and hw_mode
- Validate AP+STA combo support before starting
- Detect distro and missing deps
- Auto-unmanage virtual interface in NetworkManager
- Random password generation on first run
- WiFi QR code for clients
- Live connected-device view
- State persistence across restarts
- Best-effort cleanup on stop

---

## Requirements

- Linux kernel 4.4+
- WiFi card with AP+STA combo support — check `iw list` for "valid interface combinations" containing both `managed` and `AP`
- `hostapd`, `dnsmasq`, `iw`, `ip`, `iptables` (run `hotspotz install-deps` to auto-install)
- Optional: NetworkManager (auto-detected)
- Root — binary auto re-execs with sudo if needed

---

## Install

```sh
git clone <repo>
cd HOTSPOT-LINUX
make build
sudo make install     # copies to /usr/local/bin/
```

---

## Quick Start

```sh
sudo hotspotz install-deps   # one-time
sudo hotspotz start          # uses defaults from ~/.config/hotspotz/config.json
```

---

## Usage

| Subcommand | Description |
|---|---|
| `start` | Start the hotspot. Creates virtual AP iface, configures dnsmasq/hostapd, enables NAT. |
| `stop` | Tear down AP, remove virtual iface, flush iptables rules. |
| `status` | Show running state, SSID, IP, WAN/AP interfaces. |
| `devices` | Live view of connected DHCP leases. |
| `log` | Tail hostapd log (`/tmp/hotspotz-hostapd.log`). |
| `install-deps` | Detect distro and install missing system deps. |
| `help` | Show usage. |

Examples:

```sh
sudo hotspotz start
sudo hotspotz start --ssid MyNet --password secret123
sudo hotspotz status
sudo hotspotz devices
sudo hotspotz log
sudo hotspotz stop
```

---

## Config

File: `~/.config/hotspotz/config.json` (mode 0600 — contains plaintext password)

Auto-generated on first run. CLI flags override config values.

Fields:

| Field | Description |
|---|---|
| `ssid` | AP network name |
| `password` | WPA2 password (random if not set) |
| `subnet` | AP subnet (e.g. `192.168.50.0/24`) |

---

## Troubleshooting

### AP+STA not supported

If `hotspotz start` reports "AP+STA mode not supported":

```sh
iw list | grep -A 5 "valid interface combinations"
```

- Most Intel/Realtek built-in cards support AP+STA. Older Broadcom and many USB dongles do not.
- Fix: use a USB adapter with AP+STA support (e.g. Alfa AWUS036ACS, cards with mt7601u/mt7610u/rtl8814au chipsets).

### Channel mismatch

If hostapd dies with "channel" in the error: STA and AP share the same radio, so the AP channel is dictated by your client connection's channel. Don't try to set a different channel — hostapd will refuse.

### NetworkManager interference

If the virtual interface keeps disappearing:

```sh
nmcli device status   # verify <iface>_ap shows as "unmanaged"
```

hotspotz runs `nmcli device set <virt> managed no` automatically when NM is detected.

### hostapd log

```sh
hotspotz log
```

Tails `/tmp/hotspotz-hostapd.log`.

### Stop didn't clean up everything

If the state file is missing or corrupted, `hotspotz stop` does best-effort cleanup but may miss iptables rules. Manual cleanup:

```sh
sudo iptables -t nat -F POSTROUTING
sudo iptables -F FORWARD
sudo iw dev <virt> del
echo 0 | sudo tee /proc/sys/net/ipv4/ip_forward
```

---

## Files Used

| Path | Purpose |
|---|---|
| `/tmp/hotspotz-hostapd.conf` | hostapd runtime config |
| `/tmp/hotspotz-hostapd.log` | hostapd log |
| `/tmp/hotspotz-dnsmasq.conf` | dnsmasq runtime config |
| `/tmp/hotspotz-dnsmasq.log` | dnsmasq log |
| `/tmp/hotspotz-dnsmasq.leases` | DHCP leases |
| `/tmp/hotspotz.state` | running state (ifaces, PIDs) |
| `/tmp/hotspotz.pid` | PID file |
| `~/.config/hotspotz/config.json` | user config (mode 0600) |

System config files are never modified.

---

## Build Details

- Pure Go, CGO disabled.
- Single dep: `github.com/skip2/go-qrcode` (vendored — no network needed at build).
- `make build` produces `bin/hotspotz` (~5MB statically linked stripped binary).

---

## License

TBD
