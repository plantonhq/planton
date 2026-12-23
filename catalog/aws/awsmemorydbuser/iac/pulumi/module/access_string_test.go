package module

import "testing"

// Each pair was sent to the live API and read back (2026-12-24).
func TestStoredAccessString(t *testing.T) {
	for sent, stored := range map[string]string{
		"off ~* -@all":                            "off ~* resetchannels -@all",
		"off ~app:* +@read":                       "off ~app:* resetchannels -@all +@read",
		"on ~* &* +@all":                          "on ~* &* +@all",
		"on ~* +@all":                             "on ~* resetchannels +@all",
		"on ~* +@read -@dangerous":                "on ~* resetchannels -@all +@read -@dangerous",
		"on ~a:* ~b:* +get +set":                  "on ~a:* ~b:* resetchannels -@all +get +set",
		"on ~orders:* &news:* -@all +@read":       "on ~orders:* resetchannels &news:* -@all +@read",
		"on ~orders:* +@read":                     "on ~orders:* resetchannels -@all +@read",
		"on ~orders:* +@read +@write":             "on ~orders:* resetchannels -@all +@read +@write",
		"on ~orders:* +@read +@write -@dangerous": "on ~orders:* resetchannels -@all +@read +@write -@dangerous",
		"on ~orders:* resetchannels -@all +@read": "on ~orders:* resetchannels -@all +@read",
	} {
		if got := storedAccessString(sent); got != stored {
			t.Errorf("%q: got %q, AWS stores %q", sent, got, stored)
		}
		if again := storedAccessString(stored); again != stored {
			t.Errorf("the stored form %q must not change again, got %q", stored, again)
		}
	}

	// Outside the measured shape: sent as written.
	for _, asWritten := range []string{"", "on allkeys allcommands", "on +@read ~orders:*", "on ~*  +@read", "on %R~orders:* +@read"} {
		if got := storedAccessString(asWritten); got != asWritten {
			t.Errorf("%q must be sent as written, got %q", asWritten, got)
		}
	}
}
