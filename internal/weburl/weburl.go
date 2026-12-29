// Package weburl checks the web addresses a plugin declares.
package weburl

import "net/url"

// IsHTTPS reports whether raw is an absolute https URL with a host.
func IsHTTPS(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != ""
}
