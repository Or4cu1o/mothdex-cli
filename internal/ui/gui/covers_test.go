package gui

import (
	"context"
	"testing"
	"time"

	"github.com/Or4cu1o/mothdex-cli/internal/ui/gui/input"
)

// Regression for T-142: the service answers an entry with no cover with a nil reader and no error (app.Service.Cover:
// no cover_url, a refused or failed fetch, a cache that is off), and the GUI closed that reader.
func TestAnEntryWithNoCoverShowsThePlaceholder(t *testing.T) {
	svc := zeldaService(1) // no slug is in svc.Covers: the fake answers as the service does
	h := started(t, svc, 1280, 720)
	searchFor(t, h, "zelda")
	h.advance(300 * time.Millisecond) // the cover of the focused row is asked
	h.press(input.Confirm)            // the entry
	h.advance(300 * time.Millisecond)
	if h.m.screen != screenEntry {
		t.Fatalf("screen %d, want the entry", h.m.screen)
	}
	h.mustHave("snes") // the platform id on the placeholder
	h.advance(coverRetryAfter + time.Second)
	if n := svc.Count("cover:zelda-001"); n != 1 {
		t.Errorf("%d requests: an entry with no cover is not asked again", n)
	}
}

// Review R-193: a fetch cut off by the time limit answers nil, nil too, and the service does not remember it as
// failed, so the cover is asked again later.
func TestACoverCutOffByTheTimeLimitIsAskedAgain(t *testing.T) {
	expired, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()
	svc := zeldaService(1)
	h := started(t, svc, 1280, 720, func(o *Options) { o.Context = expired }) // the parent of the cover request
	searchFor(t, h, "zelda")
	h.advance(300 * time.Millisecond)
	if n := svc.Count("cover:zelda-001"); n != 1 {
		t.Fatalf("%d requests before the wait, want 1", n)
	}
	h.advance(coverRetryAfter + time.Second)
	if n := svc.Count("cover:zelda-001"); n != 2 {
		t.Errorf("%d requests, want 2: a request that ran out of time is not the end of the cover", n)
	}
}
