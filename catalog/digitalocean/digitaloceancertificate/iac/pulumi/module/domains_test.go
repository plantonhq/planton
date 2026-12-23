package module

import (
	"slices"
	"testing"
)

func TestCertificateDomains(t *testing.T) {
	zones := []string{"example.com", "apps.example.com", "Example.org", "ample.com"}
	for _, tc := range []struct {
		name            string
		requested, want []string
	}{
		{"subdomains bring their zone", []string{"www.example.com", "api.example.com"}, []string{"www.example.com", "api.example.com", "example.com"}},
		{"the zone's own name is asked for once", []string{"example.com", "*.example.com"}, []string{"example.com", "*.example.com"}},
		{"a wildcard brings its zone", []string{"*.example.com"}, []string{"*.example.com", "example.com"}},
		{"the most specific zone wins", []string{"a.apps.example.com"}, []string{"a.apps.example.com", "apps.example.com"}},
		{"a wildcard over a nested zone", []string{"*.apps.example.com"}, []string{"*.apps.example.com", "apps.example.com"}},
		{"names compare in lowercase", []string{"WWW.Example.ORG", "www.example.org"}, []string{"www.example.org", "example.org"}},
		{"two zones", []string{"www.example.com", "www.example.org"}, []string{"www.example.com", "www.example.org", "example.com", "example.org"}},
		{"a zone the account does not manage", []string{"www.elsewhere.net"}, []string{"www.elsewhere.net"}},
		{"a shared ending is not a zone", []string{"notexample.com"}, []string{"notexample.com"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := certificateDomains(tc.requested, zones); !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
