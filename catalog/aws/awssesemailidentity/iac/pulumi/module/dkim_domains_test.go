package module

import (
	"os"
	"regexp"
	"testing"
)

// TestDkimDomainsMatchTheTofuModule holds the two engines to one table: a
// region AWS adds to its DKIM domains is added to both modules or neither.
func TestDkimDomainsMatchTheTofuModule(t *testing.T) {
	if os.Getenv("TEST_SRCDIR") != "" {
		t.Skip("reads the OpenTofu module beside this package, which Bazel's sandbox doesn't carry; CI runs it with go test")
	}
	source, err := os.ReadFile("../../tf/dkim_domains.tf")
	if err != nil {
		t.Fatalf("read the OpenTofu module's table: %v", err)
	}
	entry := regexp.MustCompile(`"([a-z0-9-]+)"\s*=\s*"(dkim\.[a-z0-9.-]+)"`)
	tofu := map[string]string{}
	for _, match := range entry.FindAllStringSubmatch(string(source), -1) {
		tofu[match[1]] = match[2]
	}
	if len(tofu) != len(dkimDomainsByRegion) {
		t.Fatalf("OpenTofu lists %d regions, Pulumi %d", len(tofu), len(dkimDomainsByRegion))
	}
	for region, domain := range dkimDomainsByRegion {
		if tofu[region] != domain {
			t.Errorf("%s: Pulumi %q, OpenTofu %q", region, domain, tofu[region])
		}
	}
}

func TestDkimDomainFallsBackToTheSharedZone(t *testing.T) {
	if got := dkimDomain("us-west-2"); got != defaultDkimDomain {
		t.Errorf("us-west-2: %q", got)
	}
	if got := dkimDomain("af-south-1"); got != "dkim.af-south-1.amazonses.com" {
		t.Errorf("af-south-1: %q", got)
	}
}
