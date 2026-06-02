package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/termnh/hotspotz/internal/config"
	"github.com/termnh/hotspotz/internal/detector"
	"github.com/termnh/hotspotz/internal/devices"
	"github.com/termnh/hotspotz/internal/hotspot"
	"github.com/termnh/hotspotz/internal/sudo"
	"github.com/termnh/hotspotz/internal/ui"
)

func usageText() string {
	base := `hotspotz - WiFi AP+STA hotspot manager

Usage:
  hotspotz start [--ssid NAME] [--pass PASSWORD] [--iface wlo1]
                              Start the hotspot.
  hotspotz stop               Stop the hotspot.
  hotspotz status             Show status + connected devices.
  hotspotz devices            Live view of connected devices (Ctrl+C to exit).
  hotspotz log                Tail hostapd log.
  hotspotz install-deps       Install hostapd + dnsmasq for your distro.
  hotspotz help               Show this help.`

	if p, err := config.Path(); err == nil {
		return base + "\n\nConfig: " + p + "\n"
	}
	return base + "\n"
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, "hotspotz: "+msg)
	os.Exit(1)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usageText())
		os.Exit(0)
	}

	switch os.Args[1] {
	case "start":
		cmdStart()
	case "stop":
		cmdStop()
	case "status":
		cmdStatus()
	case "devices":
		cmdDevices()
	case "log":
		cmdLog()
	case "install-deps":
		cmdInstallDeps()
	case "help":
		fmt.Print(usageText())
	default:
		fmt.Fprintf(os.Stderr, "hotspotz: unknown subcommand: %s\n\n", os.Args[1])
		fmt.Fprint(os.Stderr, usageText())
		os.Exit(1)
	}
}

func cmdStart() {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	ssid := fs.String("ssid", "", "AP network name")
	pass := fs.String("pass", "", "AP passphrase")
	iface := fs.String("iface", "", "wireless interface")
	fs.Parse(os.Args[2:]) //nolint:errcheck

	if err := sudo.EnsureRoot(); err != nil {
		die(err.Error())
	}

	state, err := hotspot.Start(hotspot.StartOpts{SSID: *ssid, Pass: *pass, Iface: *iface})
	if err != nil {
		die(err.Error())
	}
	ui.PrintSuccess(state, os.Stdout)
}

func cmdStop() {
	if err := sudo.EnsureRoot(); err != nil {
		die(err.Error())
	}

	if err := hotspot.Stop(); err != nil {
		die(err.Error())
	}
	fmt.Fprintln(os.Stdout, "hotspotz: stopped")
}

func cmdStatus() {
	state, err := hotspot.Load()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			ui.PrintStatus(nil, nil, os.Stdout)
			return
		}
		die(err.Error())
	}

	devs, err := devices.List(hotspot.DnsmasqLeasePath, state.APIface)
	if err != nil {
		fmt.Fprintf(os.Stderr, "hotspotz: %v\n", err)
	}
	ui.PrintStatus(&state, devs, os.Stdout)
}

func cmdDevices() {
	if err := sudo.EnsureRoot(); err != nil {
		die(err.Error())
	}

	state, err := hotspot.Load()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			die("not running")
		}
		die(err.Error())
	}

	refreshFn := func() []devices.Device {
		devs, _ := devices.List(hotspot.DnsmasqLeasePath, state.APIface)
		return devs
	}

	if err := ui.Live(refreshFn, &state, 2*time.Second, os.Stdout); err != nil {
		die(err.Error())
	}
}

func cmdLog() {
	if _, err := os.Stat(hotspot.HostapdLogPath); errors.Is(err, os.ErrNotExist) {
		die("log file not found (hotspot may not be running)")
	}

	tail, err := exec.LookPath("tail")
	if err != nil {
		die("tail not found: " + err.Error())
	}

	if err := syscall.Exec(tail, []string{"tail", "-f", hotspot.HostapdLogPath}, os.Environ()); err != nil {
		die(err.Error())
	}
}

func cmdInstallDeps() {
	distro := detector.Distro()
	if distro == "" {
		die("cannot detect distribution; install hostapd and dnsmasq manually")
	}

	cmd := detector.InstallCmd(distro)
	fmt.Fprintln(os.Stdout, "hotspotz: running: "+cmd)

	c := exec.Command("sh", "-c", cmd)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		die(err.Error())
	}
}
