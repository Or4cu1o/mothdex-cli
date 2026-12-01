//go:build gui

package sdl

import (
	"runtime"
	"time"
)

// SDL_WaitEventTimeout only sleeps in the system when the video driver can be woken and no joystick is open.
// Otherwise (KMSDRM, offscreen and dummy, or x11 and wayland with a pad) it looks at the queue every
// millisecond (SDL 2.32.4, src/events/SDL_events.c): about 900 wake-ups a second on a device that is doing
// nothing. In those cases, on Linux only, the backend looks at the queue itself, at the pace below. A result
// or a job event (Wake) is an SDL event too, so it, a pad button and a hotplug are all seen at most one
// interval late. Linux queues a pad's events between two looks, so a short press is not lost. Windows is
// always left to SDL: a pad read by state (XInput) would lose a press shorter than the interval.
const (
	activePoll = 16 * time.Millisecond // one frame at 60 Hz, while somebody is using the GUI
	idlePoll   = 50 * time.Millisecond // the longest a first press waits
	activeFor  = 5 * time.Second       // how long after an event the pace stays at activePoll
)

// sdlWaits reports whether the wait is left to SDL_WaitEventTimeout: always outside Linux, and on Linux when
// the video driver gives SDL a real blocking wait, which an open joystick takes away.
func sdlWaits(goos, driver string, joysticks int) bool {
	if goos != "linux" {
		return true
	}
	return (driver == "x11" || driver == "wayland") && joysticks == 0
}

// pollInterval is how long to sleep before the next look at the queue, given the time since the last event
// and what is left of the wait (negative for no limit), which it never passes.
func pollInterval(sinceEvent, left time.Duration) time.Duration {
	d := idlePoll
	if sinceEvent < activeFor {
		d = activePoll
	}
	if left >= 0 {
		d = min(d, left)
	}
	return d
}

// waitEvent puts the next SDL event in b.ev, waiting up to ms milliseconds; a negative ms waits with no
// limit and zero only looks. It reports false when no event came.
func (b *Backend) waitEvent(ms int32) bool {
	if sdlWaits(runtime.GOOS, b.videoDriver, b.lib.JoystickCount()) {
		return b.lib.WaitEvent(b.ev, ms)
	}
	left := time.Duration(ms) * time.Millisecond
	deadline := time.Now().Add(left)
	for {
		if b.lib.PollEvent(b.ev) {
			return true
		}
		if ms >= 0 {
			if left = time.Until(deadline); left <= 0 {
				return false
			}
		}
		time.Sleep(pollInterval(time.Since(b.lastEvent), left))
	}
}
