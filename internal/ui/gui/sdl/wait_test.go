//go:build gui

package sdl

import (
	"testing"
	"time"
)

// Regression for cli#125: only a driver that SDL can really block on is left to SDL_WaitEventTimeout, which
// everywhere else wakes every millisecond.
func TestDriverSleeps(t *testing.T) {
	for driver, want := range map[string]bool{
		"x11": true, "wayland": true, "windows": true,
		"KMSDRM": false, "offscreen": false, "dummy": false, "mali": false, "": false,
	} {
		if got := driverSleeps(driver); got != want {
			t.Errorf("driverSleeps(%q) = %v, want %v", driver, got, want)
		}
	}
}

func TestPollInterval(t *testing.T) {
	const unlimited = time.Duration(-1)
	for _, c := range []struct {
		name             string
		sinceEvent, left time.Duration
		want             time.Duration
	}{
		{"just after an event", 0, unlimited, activePoll},
		{"still in use", activeFor - time.Millisecond, unlimited, activePoll},
		{"idle", activeFor, unlimited, idlePoll},
		{"idle, a long wait", time.Hour, time.Second, idlePoll},
		{"a timer due sooner is not overslept", time.Hour, 5 * time.Millisecond, 5 * time.Millisecond},
		{"nothing left", 0, 0, 0},
	} {
		if got := pollInterval(c.sinceEvent, c.left); got != c.want {
			t.Errorf("%s: pollInterval(%v, %v) = %v, want %v", c.name, c.sinceEvent, c.left, got, c.want)
		}
	}
}
