package mothdex

import (
	"net"
	"net/url"
	"regexp"
	"strings"
)

var dnsLabelPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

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
	a, b := hostIP(target), hostIP(base)
	if a != nil || b != nil {
		return a != nil && b != nil && a.Equal(b)
	}
	if target == "" || base == "" {
		return false
	}
	if target == base || strings.HasSuffix(target, "."+base) || strings.HasSuffix(base, "."+target) {
		return true
	}
	labels := strings.Split(base, ".")
	if len(labels) < 3 {
		return false
	}
	for _, label := range labels[1:] {
		if label == "" {
			return false
		}
	}
	parent := strings.Join(labels[1:], ".")
	return target == parent || strings.HasSuffix(target, "."+parent)
}

// Public redirect metadata must reveal neither the configured API host nor a
// related domain. The cause is a fixed sentinel, never an URL carrying secrets.
func (c *Client) protectRedirect(e *Error) *Error {
	if e.Kind != KindUntrustedRedirect {
		e.Host = ""
		return e
	}
	if (hostIP(c.base.Hostname()) != nil && !dnsTargetWithLetter(e.Host)) || relatedAPIHost(e.Host, c.base.Hostname()) {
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

func dnsTargetWithLetter(host string) bool {
	host = normalizedRedirectHost(host)
	labels := strings.Split(host, ".")
	numeric := true
	for _, label := range labels {
		if !dnsLabelPattern.MatchString(label) {
			return false
		}
		decimal := strings.Trim(label, "0123456789") == ""
		hexadecimal := strings.HasPrefix(label, "0x") && len(label) > 2 && strings.Trim(label[2:], "0123456789abcdef") == ""
		numeric = numeric && (decimal || hexadecimal)
	}
	if numeric {
		return false
	}
	return strings.ContainsAny(labels[len(labels)-1], "abcdefghijklmnopqrstuvwxyz")
}

func hostIP(host string) net.IP {
	address, _, _ := strings.Cut(host, "%")
	return net.ParseIP(address)
}
