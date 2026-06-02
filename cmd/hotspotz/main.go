package main

import (
	"flag"
	"fmt"
	"os"
)

const usage = `hotspotz - WiFi AP+STA hotspot manager

Usage:
  hotspotz start [--ssid NAME] [--pass PASSWORD] [--iface wlo1]
  hotspotz stop
  hotspotz status
  hotspotz devices
  hotspotz log
  hotspotz install-deps
  hotspotz help
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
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
		cmdHelp()
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand: %s\n\n", os.Args[1])
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}
}

func cmdStart() {
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	ssid := fs.String("ssid", "", "AP network name")
	pass := fs.String("pass", "", "AP passphrase")
	iface := fs.String("iface", "", "wireless interface")
	fs.Parse(os.Args[2:])
	fmt.Printf("start: not implemented yet (ssid=%q pass=%q iface=%q)\n", *ssid, *pass, *iface)
}

func cmdStop() {
	fmt.Println("stop: not implemented yet")
}

func cmdStatus() {
	fmt.Println("status: not implemented yet")
}

func cmdDevices() {
	fmt.Println("devices: not implemented yet")
}

func cmdLog() {
	fmt.Println("log: not implemented yet")
}

func cmdInstallDeps() {
	fmt.Println("install-deps: not implemented yet")
}

func cmdHelp() {
	fmt.Print(usage)
}
