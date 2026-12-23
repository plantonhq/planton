package module

import "testing"

// A client's secret is decided when AWS creates it, so the only answers are
// "they agree" and a refusal: never a replacement.
func TestSecretMismatchRefusesOnlyADisagreement(t *testing.T) {
	for _, agree := range []bool{true, false} {
		if err := secretMismatch(agree, agree); err != nil {
			t.Errorf("manifest and client agree (%t) but were refused: %v", agree, err)
		}
		if err := secretMismatch(agree, !agree); err == nil {
			t.Errorf("manifest says %t, client says %t, and nothing was refused", agree, !agree)
		}
	}
}
