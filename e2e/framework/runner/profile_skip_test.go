package runner

import (
	"testing"

	kindv1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
)

func TestProfileSkipReason(t *testing.T) {
	spec := func(status kindv1.CatalogKindE2EProfileSpec_Status, reason string) *kindv1.CatalogKindE2EProfileSpec {
		return &kindv1.CatalogKindE2EProfileSpec{Status: status, DeferredReason: reason}
	}
	cases := []struct {
		name  string
		spec  *kindv1.CatalogKindE2EProfileSpec
		prove bool
		want  string
	}{
		{"green runs", spec(kindv1.CatalogKindE2EProfileSpec_green, ""), false, ""},
		{"deferred names its reason", spec(kindv1.CatalogKindE2EProfileSpec_deferred, "init timeout on kind"), false, "init timeout on kind"},
		{"stub without a reason names its status", spec(kindv1.CatalogKindE2EProfileSpec_stub, ""), false, "stub"},
		{"pending skips a sweep", spec(kindv1.CatalogKindE2EProfileSpec_pending_proof, ""), false, "pending_proof"},
		{"pending runs in prove mode", spec(kindv1.CatalogKindE2EProfileSpec_pending_proof, ""), true, ""},
		{"deferred stays skipped in prove mode", spec(kindv1.CatalogKindE2EProfileSpec_deferred, "quota"), true, "quota"},
		{"real_cluster is the provider's rule", spec(kindv1.CatalogKindE2EProfileSpec_real_cluster, ""), false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.prove {
				t.Setenv(ProveEnvVar, "1")
			} else {
				t.Setenv(ProveEnvVar, "")
			}
			if got := ProfileSkipReason(tc.spec); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
