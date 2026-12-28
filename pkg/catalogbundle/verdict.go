package catalogbundle

import (
	"fmt"
	"slices"
	"sort"

	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/iac/permissions"
	e2eprofilev1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
	proofv1 "github.com/plantonhq/planton/qa/catalogkindproofrecord/v1"
	"github.com/plantonhq/planton/shared"
)

// The engines a verdict is given for, keyed as the IaC provisioner names
// them. OpenTofu also stands for Terraform: both run the module's HCL.
const (
	engineTofu   = "tofu"
	enginePulumi = "pulumi"
)

// Permission verdict states.
const (
	// VerdictVerified: an identity holding exactly the manifest deployed and
	// destroyed the kind on this engine, at the module bytes it runs today,
	// and every group the manifest lists was held. Whether it also updated
	// the kind, and how, is UpdateAct, said in the Reason: a kind no run
	// updated stays verified, because what a deploy needs is proven.
	VerdictVerified = "verified"
	// VerdictVerifiedDefaultShape: verified for every deployment that turns
	// on no optional feature; the groups behind the spec fields in
	// UnprovenConditions were never held by a passing run.
	VerdictVerifiedDefaultShape = "verified_default_shape"
	// VerdictVerifiedStale: a run proved it, but on module bytes or a
	// manifest that have since changed; the reason says which.
	VerdictVerifiedStale = "verified_stale"
	// VerdictNotVerified: no passing run exists on this engine; the reason
	// says why.
	VerdictNotVerified = "not_verified"
)

// Import verdict states.
const (
	// ImportVerified: the resource imported from only what a person can
	// give, and the next plan changed nothing, at today's module and recipe.
	ImportVerified = "verified"
	// ImportVerifiedStale: it round-tripped, but the module or the recipe
	// has changed since.
	ImportVerifiedStale = "verified_stale"
	// ImportRecipeUnproven: the kind has an import recipe no passing
	// round-trip has proven.
	ImportRecipeUnproven = "recipe_unproven"
	// ImportNoRecipe: the kind has no import recipe yet.
	ImportNoRecipe = "no_recipe"
)

// CatalogEntryEngineVerdict is what is proven about a kind's permission
// manifest on one engine.
type CatalogEntryEngineVerdict struct {
	State string `json:"state"`
	// Reason says, in a sentence or two, what the proof falls short of: why
	// the state is not verified, how a verified_default_shape falls short,
	// and, on every proven state, what the run's update act did
	// (updateActSentence). Every surface shows it as written.
	Reason string `json:"reason,omitempty"`
	// UpdateAct is what the proving run's update act did to the kind:
	// in_place, replaced, updated (ran, not observed) or none. Empty when no
	// proof exists or the proof predates the field.
	UpdateAct string `json:"updateAct,omitempty"`
	// ProvenOn is the day the proving run passed, YYYY-MM-DD.
	ProvenOn string `json:"provenOn,omitempty"`
	// ModuleDigest is the module digest the proving run deployed.
	ModuleDigest string `json:"moduleDigest,omitempty"`
	// UnprovenConditions are the spec fields whose groups no passing run
	// held: a deployment setting one of them relies on derived permissions.
	UnprovenConditions []string `json:"unprovenConditions,omitempty"`
}

// CatalogEntryImportVerdict is what is proven about adopting an existing
// resource of the kind.
type CatalogEntryImportVerdict struct {
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
	// Attributes are the import attributes a person gave in the proving
	// round-trip: the values they read from their cloud.
	Attributes []string `json:"attributes,omitempty"`
}

// verdictInputs is everything a kind's verdicts are computed from. The
// builder fills it from the tree; the conformance gate fills it from the
// finished bundle, so the two can never disagree.
type verdictInputs struct {
	manifest *permissionsv1.CatalogKindPermissions
	// proof and profile are nil when the kind has none.
	proof   *proofv1.CatalogKindProofRecord
	profile *e2eprofilev1.CatalogKindE2EProfile
	// engines are the engines the kind ships a module for.
	engines []string
	// terraformDigest is the module's digest today; empty when the kind
	// ships no HCL module.
	terraformDigest string
	// hasImportRecipe and importRecipeDigest describe today's recipe.
	hasImportRecipe    bool
	importRecipeDigest string
}

// computeVerdicts derives a kind's permission verdict per engine and its
// import verdict. A kind with no permissions manifest gets no permission
// verdict.
func computeVerdicts(in verdictInputs) (map[string]CatalogEntryEngineVerdict, *CatalogEntryImportVerdict) {
	groups := permissions.Groups(in.manifest)
	// A manifest with no groups is still a claim: its provider grants no
	// finer permission than the credential itself (OpenFGA's pre-shared
	// key), so a run under that credential proves it like any other.
	var perms map[string]CatalogEntryEngineVerdict
	if in.manifest != nil {
		perms = map[string]CatalogEntryEngineVerdict{}
		for _, engine := range in.engines {
			perms[engine] = engineVerdict(in, groups, engine)
		}
	}
	return perms, importVerdict(in)
}

func engineVerdict(in verdictInputs, groups []permissions.Group, engine string) CatalogEntryEngineVerdict {
	proof := proofFor(in.proof, engine)
	if proof == nil {
		return CatalogEntryEngineVerdict{State: VerdictNotVerified, Reason: unprovenReason(in, engine)}
	}
	verdict := CatalogEntryEngineVerdict{ProvenOn: proof.GetProvenOn(), ModuleDigest: proof.GetModuleDigest(), UpdateAct: updateActName(proof.GetUpdateAct())}
	if reason := staleReason(in, proof, groups, engine); reason != "" {
		verdict.State = VerdictVerifiedStale
		verdict.Reason = withUpdateAct(reason, proof.GetUpdateAct())
		return verdict
	}
	if conditions := unprovenConditions(proof, groups); len(conditions) > 0 {
		verdict.State = VerdictVerifiedDefaultShape
		verdict.UnprovenConditions = conditions
		verdict.Reason = withUpdateAct("Proven for deployments that set none of its optional features; the permissions behind the listed spec fields were never held by a passing run.", proof.GetUpdateAct())
		return verdict
	}
	verdict.State = VerdictVerified
	verdict.Reason = updateActSentence(proof.GetUpdateAct())
	return verdict
}

// updateActSentence says what the proving run's update act did, as the
// sentence after a surface's own lead-in ("an identity holding exactly these
// permissions deployed and destroyed it."). Empty for a proof that predates
// update acts.
func updateActSentence(act proofv1.EngineProof_UpdateAct) string {
	switch act {
	case proofv1.EngineProof_in_place:
		return "It was also changed in place."
	case proofv1.EngineProof_replaced:
		return "It was also updated by replacement."
	case proofv1.EngineProof_updated:
		return "It was also updated."
	case proofv1.EngineProof_none:
		return "No run updated it, so the permissions an update needs rest on the catalog's list."
	}
	return ""
}

// withUpdateAct appends the update act's sentence to a reason.
func withUpdateAct(reason string, act proofv1.EngineProof_UpdateAct) string {
	if sentence := updateActSentence(act); sentence != "" {
		return reason + " " + sentence
	}
	return reason
}

// updateActName is the act as the bundle spells it; empty when unrecorded.
func updateActName(act proofv1.EngineProof_UpdateAct) string {
	if act == proofv1.EngineProof_update_act_unspecified {
		return ""
	}
	return act.String()
}

// staleReason says why a proof no longer describes the kind, or "" when it
// still does. Adding a permission never makes a proof stale: what was enough
// stays enough.
func staleReason(in verdictInputs, proof *proofv1.EngineProof, groups []permissions.Group, engine string) string {
	if engine == engineTofu {
		if proof.GetModuleDigest() == "" || proof.GetModuleDigest() != in.terraformDigest {
			return fmt.Sprintf("Proven on %s, but the module's bytes have changed since (a module edit or a provider pin); it needs a new run.", proof.GetProvenOn())
		}
	} else {
		return fmt.Sprintf("Proven on %s; this engine's modules carry no pinned digest, so the proof can't be held current.", proof.GetProvenOn())
	}
	current := map[string]bool{}
	for _, g := range groups {
		for _, p := range g.Permissions {
			current[p] = true
		}
	}
	for _, held := range proof.GetGrantedPermissions() {
		if !current[held] {
			return fmt.Sprintf("Proven on %s, but %s has since left the manifest; it needs a new run.", proof.GetProvenOn(), held)
		}
	}
	return ""
}

// unprovenConditions lists the spec fields of conditional groups the proving
// run never held.
func unprovenConditions(proof *proofv1.EngineProof, groups []permissions.Group) []string {
	held := map[string]bool{}
	for _, g := range proof.GetGranted() {
		held[g.GetKey()] = true
	}
	seen := map[string]bool{}
	var fields []string
	for _, g := range groups {
		field := g.Condition.GetSpecFieldSet()
		if field == "" || held[g.Key] || seen[field] {
			continue
		}
		seen[field] = true
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}

// unprovenReason says why no proof exists for the engine.
func unprovenReason(in verdictInputs, engine string) string {
	if engine == enginePulumi && proofFor(in.proof, engineTofu) != nil {
		return "Proven on OpenTofu only; deploying it with Pulumi relies on permissions no Pulumi run has proven."
	}
	spec := in.profile.GetSpec()
	switch {
	case in.profile == nil:
		return "No live run exists for this kind yet."
	case spec.GetStatus() == e2eprofilev1.CatalogKindE2EProfileSpec_green:
		return "Its permissions are derived from the module's sources; no run under exactly these permissions has passed yet."
	case spec.GetDeferredReason() != "":
		return "Not run live: " + spec.GetDeferredReason()
	default:
		return fmt.Sprintf("Not run live: its e2e status is %s.", spec.GetStatus())
	}
}

func importVerdict(in verdictInputs) *CatalogEntryImportVerdict {
	if !in.hasImportRecipe {
		return &CatalogEntryImportVerdict{State: ImportNoRecipe, Reason: "No import recipe exists for this kind yet."}
	}
	proof := proofFor(in.proof, engineTofu)
	result := proof.GetImport()
	if result.GetResult() != proofv1.ImportResult_round_tripped {
		reason := "No adoption round-trip has proven this recipe yet."
		if deferred := in.profile.GetSpec().GetDeferredReason(); proof == nil && deferred != "" {
			reason = "Not run live: " + deferred
		}
		if result.GetReason() != "" {
			reason = result.GetReason()
		}
		return &CatalogEntryImportVerdict{State: ImportRecipeUnproven, Reason: reason}
	}
	var attributes []string
	for _, attribute := range result.GetAttributesSupplied() {
		// A proof lists each scenario's attributes; a person gives each once.
		if !slices.Contains(attributes, attribute) {
			attributes = append(attributes, attribute)
		}
	}
	verdict := &CatalogEntryImportVerdict{State: ImportVerified, Attributes: attributes}
	if result.GetRecipeDigest() != in.importRecipeDigest || proof.GetModuleDigest() != in.terraformDigest {
		verdict.State = ImportVerifiedStale
		verdict.Reason = fmt.Sprintf("Round-tripped on %s, but the module or the import recipe has changed since; it needs a new run.", proof.GetProvenOn())
	}
	return verdict
}

func proofFor(record *proofv1.CatalogKindProofRecord, engine string) *proofv1.EngineProof {
	for _, p := range record.GetSpec().GetEngines() {
		if engineName(p.GetEngine()) == engine {
			return p
		}
	}
	return nil
}

// engineName folds the provisioners onto the module each one runs:
// Terraform and OpenTofu both run the HCL module.
func engineName(p shared.IacProvisioner) string {
	switch p {
	case shared.IacProvisioner_pulumi:
		return enginePulumi
	case shared.IacProvisioner_tofu, shared.IacProvisioner_terraform:
		return engineTofu
	}
	return ""
}

// provenanceWithVerdict is the entry's one-word summary: the manifest's own
// provenance, except that "proven" holds only while the OpenTofu proof is
// current. A manifest whose every group was proven on module bytes that have
// since moved reads "mixed": some of it was proven, none of it is now.
func provenanceWithVerdict(manifest *permissionsv1.CatalogKindPermissions, verdicts map[string]CatalogEntryEngineVerdict) string {
	provenance := computePermissionsProvenance(manifest)
	if provenance != "proven" {
		return provenance
	}
	if verdicts[engineTofu].State == VerdictVerified {
		return provenance
	}
	return "mixed"
}
