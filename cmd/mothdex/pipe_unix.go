//go:build !windows

package main

import (
	"os"
	"os/signal"
	"syscall"
)

// Receive SIGPIPE so stdout.Write returns EPIPE and the CLI can cancel jobs and finish history.
func notifyBrokenPipe() func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGPIPE)
	return func() { signal.Stop(ch) }
}
