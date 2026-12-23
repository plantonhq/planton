package module

import "testing"

func TestPolicyTime(t *testing.T) {
	for given, want := range map[string]string{
		"2026-07-01T00:00:00Z":           "2026-07-01T00:00:00.0000000Z",
		"2026-07-01T00:00:00.5Z":         "2026-07-01T00:00:00.5000000Z",
		"2026-07-01T00:00:00.0000000Z":   "2026-07-01T00:00:00.0000000Z",
		"2026-07-01T00:00:00.123456789Z": "2026-07-01T00:00:00.1234567Z",
		"2026-07-01T00:00:00+02:00":      "2026-07-01T00:00:00+02:00",
		"":                               "",
	} {
		if got := policyTime(given); got != want {
			t.Errorf("policyTime(%q) = %q, want %q", given, got, want)
		}
	}
}
