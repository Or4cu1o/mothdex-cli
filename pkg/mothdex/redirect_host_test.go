package mothdex

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestRedirectHostIsSafeAndPrivate(t *testing.T) {
	for _, tc := range []struct{ location, want string }{
		{"https://EXTERNAL.example/path", "external.example"},
		{"https://user:password@external.example:443/path?token=private", "external.example"},
		{"https://é.example/path", ""},
		{"https://K.example/path", ""},
		{"https://bad\x01.example/path", ""},
		{"/relative", ""},
	} {
		t.Run(tc.location, func(t *testing.T) {
			h := newHarness(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				// A malformed Location cannot be emitted as a header. Its parse rejection is
				// checked directly below; all valid headers use the real local server.
				w.Header().Set("Location", tc.location)
				w.WriteHeader(302)
			}), WithHTTPClient(&http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}))
			if strings.Contains(tc.location, "\x01") {
				if got := resolvedRedirectHostname(h.client.base, tc.location); got != "" {
					t.Fatalf("control hostname %q", got)
				}
				return
			}
			_, err := h.client.Info(context.Background())
			var e *Error
			if !errors.As(err, &e) || e.Kind != KindUntrustedRedirect || e.Host != tc.want {
				t.Fatalf("error %+v", e)
			}
			if tc.location == "/relative" {
				if resolvedRedirectHostname(h.client.base, tc.location) != h.client.base.Hostname() {
					t.Fatal("relative hostname was not resolved")
				}
				if strings.Contains(e.Message, h.client.base.Hostname()) {
					t.Fatal("private API hostname in message")
				}
			}
		})
	}
}

func TestRelatedAPIHostsStayPrivate(t *testing.T) {
	base, _ := url.Parse("https://api.x.corp/v1")
	c := &Client{base: base}
	for _, tc := range []struct{ host, want string }{
		{"api.x.corp", ""}, {"API.X.CORP.", ""}, {"cdn.api.x.corp", ""}, {"x.corp", ""}, {"cdn.x.corp", ""}, {"assets.cdn.x.corp", ""}, {"CDN.X.CORP.", ""}, {"external.example", "external.example"},
	} {
		e := c.protectRedirect(&Error{Kind: KindUntrustedRedirect, Host: tc.host, Message: "redirect to " + tc.host + " refused"})
		if e.Host != tc.want || (tc.want == "" && strings.Contains(e.Message, tc.host)) {
			t.Fatalf("private redirect: %+v", e)
		}
	}
	topLevelBase, _ := url.Parse("https://api.corp/v1")
	c.base = topLevelBase
	if e := c.protectRedirect(&Error{Kind: KindUntrustedRedirect, Host: "cdn.corp"}); e.Host != "cdn.corp" {
		t.Fatal("suppressed unrelated host sharing only one parent label")
	}
	ipbase, _ := url.Parse("https://[2001:db8::1]/v1")
	c.base = ipbase
	if got := c.protectRedirect(&Error{Kind: KindUntrustedRedirect, Host: "2001:0db8:0:0:0:0:0:1"}); got.Host != "" {
		t.Fatal("equivalent IP exposed")
	}
	zoneBase, _ := url.Parse("https://[fe80::1%25eth0]/v1")
	c.base = zoneBase
	if got := c.protectRedirect(&Error{Kind: KindUntrustedRedirect, Host: "fe80::1"}); got.Host != "" {
		t.Fatal("configured scoped IP exposed without zone")
	}
}

func TestNumericTargetsDoNotExposeAnIPBase(t *testing.T) {
	base, _ := url.Parse("http://127.0.0.1/v1")
	c := &Client{base: base}
	for _, tc := range []struct{ host, want string }{
		{"2130706433", ""}, {"127.1", ""}, {"0x7f.0.0.1", ""}, {"0x7f000001", ""}, {"0x7f.0x0.0x0.0x1", ""}, {"8.8.8.8", ""}, {"[::1]", ""}, {"other.example", "other.example"}, {"localhost", "localhost"},
	} {
		e := c.protectRedirect(&Error{Kind: KindUntrustedRedirect, Host: tc.host, Message: "redirect to " + tc.host + " refused"})
		if e.Host != tc.want {
			t.Fatalf("%s: Host=%q want=%q", tc.host, e.Host, tc.want)
		}
	}
}
