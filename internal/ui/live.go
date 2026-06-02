package ui

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/termnh/hotspotz/internal/devices"
	"github.com/termnh/hotspotz/internal/hotspot"
)

// Live runs an interactive live view that refreshes at the given interval.
// On each tick it clears the screen, calls refreshFn to get the current device
// list, and prints status via PrintStatus. Exits cleanly on SIGINT (returns nil).
func Live(refreshFn func() []devices.Device, state *hotspot.State, interval time.Duration, w io.Writer) error {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT)
	defer signal.Stop(sig)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		// clear screen + cursor home
		fmt.Fprint(w, "\033[2J\033[H")
		PrintStatus(state, refreshFn(), w)

		select {
		case <-sig:
			fmt.Fprintln(w)
			return nil
		case <-ticker.C:
		}
	}
}
