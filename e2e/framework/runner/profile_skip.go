package runner

import (
	kindv1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
)

// ProfileSkipReason says why a kind's lanes do not run under its e2e
// profile's status, or "" when they run. Every provider's suite asks it
// before discovering a kind's scenarios, so one rule decides for all of them:
//
//   - deferred, skip and stub never run;
//   - pending_proof (fully authored and validated offline, awaiting its first
//     live run) runs only in prove mode, which is that first live run: a
//     sweep never runs it, and the prover settles the profile once it passes.
//
// real_cluster stays each provider's own rule, because only Kubernetes can be
// handed a real cluster.
func ProfileSkipReason(spec *kindv1.CatalogKindE2EProfileSpec) string {
	switch spec.GetStatus() {
	case kindv1.CatalogKindE2EProfileSpec_deferred,
		kindv1.CatalogKindE2EProfileSpec_skip,
		kindv1.CatalogKindE2EProfileSpec_stub:
	case kindv1.CatalogKindE2EProfileSpec_pending_proof:
		if ProveMode() {
			return ""
		}
	default:
		return ""
	}
	if reason := spec.GetDeferredReason(); reason != "" {
		return reason
	}
	return spec.GetStatus().String()
}
