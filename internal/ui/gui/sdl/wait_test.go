//go:build gui

package sdl

import (
	"testing"
	"time"
)

// Regression for cli#125: on Linux only a wait SDL can really block in is left to SDL_WaitEventTimeout, which
// otherwise wakes every millisecond. Windows is always left to SDL, so an XInput pad loses no short press.
func TestSDLWaits(t *testing.T) {
	for _, c := range []struct {
		goos, driver string
		joysticks    int
		want         bool
	}{
		{"linux", "x11", 0, true},
		{"linux", "wayland", 0, true},
		{"linux", "x11", 1, false},
		{"linux", "wayland", 1, false},
		{"linux", "KMSDRM", 0, false},
		{"linux", "offscreen", 0, false},
		{"linux", "dummy", 1, false},
		{"linux", "mali", 0, false},
		{"linux", "", 0, false},
		{"windows", "windows", 0, true},
		{"windows", "windows", 1, true},
		{"windows", "dummy", 1, true},
	} {
		if got := sdlWaits(c.goos, c.driver, c.joysticks); got != c.want {
			t.Errorf("sdlWaits(%q, %q, %d) = %v, want %v", c.goos, c.driver, c.joysticks, got, c.want)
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
