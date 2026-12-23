package module

import (
	"slices"
	"strings"
)

// certificateDomains returns the names a Let's Encrypt certificate must ask
// for: the requested ones, plus the DNS zone each of them lives in.
//
// DigitalOcean adds the zone's own name to every Let's Encrypt certificate it
// issues: ask for www.example.com and the certificate also covers
// example.com. `domains` is create-only and reports the full list back, so
// asking for less than DigitalOcean issues replaces the certificate on every
// later apply. The most specific zone wins (apps.example.com over
// example.com) when the account manages both. Names compare in lowercase, the
// form DigitalOcean keeps. The OpenTofu module makes the same choice.
func certificateDomains(requested, zones []string) []string {
	var domains []string
	add := func(name string) {
		if !slices.Contains(domains, name) {
			domains = append(domains, name)
		}
	}
	for _, d := range requested {
		add(strings.ToLower(d))
	}
	for _, d := range slices.Clone(domains) {
		host := "." + strings.TrimPrefix(d, "*.")
		longest := ""
		for _, zone := range zones {
			zone = strings.ToLower(zone)
			if strings.HasSuffix(host, "."+zone) && len(zone) > len(longest) {
				longest = zone
			}
		}
		if longest != "" {
			add(longest)
		}
	}
	return domains
}
