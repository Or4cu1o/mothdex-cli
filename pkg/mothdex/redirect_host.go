package mothdex

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

var redirectHostPattern = regexp.MustCompile(`^[a-z0-9.:-]{1,253}$`)

func resolvedRedirectHostname(base *url.URL, location string) string {
	target, err := url.Parse(location)
	if err != nil {
		return ""
	}
	return base.ResolveReference(target).Hostname()
}

func normalizedRedirectHost(host string) string {
	for _, r := range host {
		if r > 127 {
			return ""
		}
	}
	host = strings.TrimRight(strings.ToLower(host), ".")
	if !redirectHostPattern.MatchString(host) {
		return ""
	}
	return host
}

func relatedAPIHost(target, base string) bool {
	target, base = strings.TrimRight(strings.ToLower(target), "."), strings.TrimRight(strings.ToLower(base), ".")
	a, b := net.ParseIP(target), net.ParseIP(base)
	if a != nil || b != nil {
		return a != nil && b != nil && a.Equal(b)
	}
	return target != "" && base != "" && (target == base || strings.HasSuffix(target, "."+base) || strings.HasSuffix(base, "."+target))
}

// Public redirect metadata must reveal neither the configured API host nor a
// related domain. The cause is a fixed sentinel, never an URL carrying secrets.
func (c *Client) protectRedirect(e *Error) *Error {
	if e.Kind != KindUntrustedRedirect {
		e.Host = ""
		return e
	}
	if relatedAPIHost(e.Host, c.base.Hostname()) {
		e.Host = ""
		e.Message = "untrusted redirect"
	} else {
		e.Host = normalizedRedirectHost(e.Host)
		if e.Host == "" {
			e.Message = "untrusted redirect"
		}
	}
	return e
}
