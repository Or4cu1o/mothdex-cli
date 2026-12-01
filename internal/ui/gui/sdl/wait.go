//go:build gui

package sdl

import "time"

// SDL_WaitEventTimeout only sleeps in the system when the video driver can be woken and no joystick is open.
// Otherwise (KMSDRM, offscreen and dummy, or any driver with a pad) it looks at the queue every millisecond
// (SDL 2.32.4, src/events/SDL_events.c): about 900 wake-ups a second on a device that is doing nothing. In
// those cases the backend looks at the queue itself, at the pace below. A result or a job event (Wake) is an
// SDL event too, so it, a pad button and a hotplug are all seen at most one interval late. Linux queues a
// pad's events between two looks; a pad SDL reads by state (XInput) needs a press longer than the interval.
const (
	activePoll = 16 * time.Millisecond // one frame at 60 Hz, while somebody is using the GUI
	idlePoll   = 50 * time.Millisecond // the longest a first press waits
	activeFor  = 5 * time.Second       // how long after an event the pace stays at activePoll
)

// driverSleeps reports whether the video driver gives SDL a real blocking wait.
func driverSleeps(driver string) bool {
	switch driver {
	case "x11", "wayland", "windows":
		return true
	}
	return false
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
	if b.driverSleeps && b.lib.JoystickCount() == 0 {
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
