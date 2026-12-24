package aa_e2e

import (
	"errors"
	"testing"
)

func TestASecretNotYetOnEveryEntraServerIsRetriedWithNoPermissionRecorded(t *testing.T) {
	h := &Harness{}
	err := errors.New(`retrieving token: AADSTS7000215: Invalid client secret provided. Ensure the secret being sent in the request is the client secret value, not the client secret ID`)
	permission, held := h.HeldPermissionRefused(nil, err)
	if permission != "" || !held {
		t.Fatalf("got %q %v, want a retry with no permission named", permission, held)
	}
}
