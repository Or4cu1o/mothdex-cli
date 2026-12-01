package gui

import (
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
