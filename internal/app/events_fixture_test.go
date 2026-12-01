package app

import (
	"testing"

	"github.com/Or4cu1o/mothdex-cli/internal/testutil/fakeproxy"
)

// NewEventCommandFixture exposes the existing private fake-proxy rig to the external CLI/app
// integration tests. This test-only export adds no production HTTP injection surface.
func NewEventCommandFixture(t *testing.T) (*Service, *fakeproxy.Server, string) {
	r := newDLRig(t, DownloadConfig{})
	r.svc.hist = r.hist
	return r.svc, r.srv, r.out
}
