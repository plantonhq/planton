package module

// A connection whose Access Granting names roles lets its identity create a
// role only with the connection's permissions boundary, so the module sets
// that boundary on the role, and refuses a spec that chooses another rather
// than silently pick one.

import (
	"strings"
	"testing"
)

const (
	connectionBoundary = "arn:aws:iam::123456789012:policy/planton-connection-boundary"
	specBoundary       = "arn:aws:iam::123456789012:policy/team-boundary"
)

func TestTheConnectionsBoundaryIsTheRolesBoundary(t *testing.T) {
	got, err := roleBoundary("", connectionBoundary)
	if err != nil {
		t.Fatalf("roleBoundary: %v", err)
	}
	if got != connectionBoundary {
		t.Errorf("boundary = %q, want the connection's %q", got, connectionBoundary)
	}
}

func TestWithoutTheConnectionsBoundaryTheSpecDecides(t *testing.T) {
	for _, spec := range []string{"", specBoundary} {
		got, err := roleBoundary(spec, "")
		if err != nil {
			t.Fatalf("roleBoundary(%q): %v", spec, err)
		}
		if got != spec {
			t.Errorf("boundary = %q, want the spec's %q", got, spec)
		}
	}
}

func TestASpecBoundaryUnderTheConnectionsBoundaryIsRefused(t *testing.T) {
	_, err := roleBoundary(specBoundary, connectionBoundary)
	if err == nil {
		t.Fatal("a spec boundary under a connection that names one must be refused, never overridden")
	}
	for _, want := range []string{specBoundary, connectionBoundary, "remove permissions_boundary from the spec"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not say %q", err.Error(), want)
		}
	}
}
