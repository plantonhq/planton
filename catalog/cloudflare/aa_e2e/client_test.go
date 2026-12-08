package aa_e2e

import (
	"testing"

	"github.com/plantonhq/planton/catalog/cloudflare/aa_e2e/verify"
)

// A zone-scoped token passes the connectivity check only when the account's
// zone list it reads names a zone.
func TestZoneListHasResult(t *testing.T) {
	cases := map[string]bool{
		`{"success":true,"result":[{"id":"46f5a0897d1e2732300d6bf70d10f38e"}]}`: true,
		`{"success":true,"result":[]}`:                                          false,
		`{"success":false,"errors":[{"code":9109}]}`:                            false,
		`not json`: false,
	}
	for body, want := range cases {
		if got := zoneListHasResult([]byte(body)); got != want {
			t.Errorf("zoneListHasResult(%s) = %v, want %v", body, got, want)
		}
	}
}

// Email Routing's settings GET answers 200 whether or not routing is on, so
// the enabled-flag probe reads result.enabled. The bodies are Cloudflare's
// real answers: an enabled zone (kiln29.com, 2026-12-08) and a zone where
// routing is off (planton-e2e.com, 2026-12-08 -- the same shape a disable
// leaves behind).
func TestEnvelopeSaysPresentEnabledFlag(t *testing.T) {
	opts := verify.EnvelopePresence{EnabledFlag: true}
	cases := map[string]bool{
		`{"success":true,"result":{"id":"6b5a16d82ee94a107e21b306774f7cfa","name":"kiln29.com","enabled":true,"support_subaddress":false,"synced":true,"status":"ready"}}`:               true,
		`{"success":true,"result":{"id":"bc37737094607b77d5dafa9775afbdeb","name":"planton-e2e.com","enabled":false,"support_subaddress":false,"synced":false,"status":"unconfigured"}}`: false,
		`{"success":true,"result":{"id":"bc37737094607b77d5dafa9775afbdeb","name":"planton-e2e.com"}}`:                                                                                   false,
	}
	for body, want := range cases {
		got, err := envelopeSaysPresent("zones/x/email/routing", []byte(body), opts)
		if err != nil {
			t.Fatalf("envelopeSaysPresent(%s): %v", body, err)
		}
		if got != want {
			t.Errorf("envelopeSaysPresent(%s) = %v, want %v", body, got, want)
		}
	}
}

// With no absence shape requested, any 2xx is present without parsing.
func TestEnvelopeSaysPresentFastPath(t *testing.T) {
	got, err := envelopeSaysPresent("p", []byte(`not json`), verify.EnvelopePresence{})
	if err != nil || !got {
		t.Errorf("envelopeSaysPresent fast path = %v, %v; want true, nil", got, err)
	}
}
