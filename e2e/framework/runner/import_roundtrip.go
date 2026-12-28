package runner

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/gruntwork-io/terratest/modules/logger"
	tt "github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/pkg/errors"
	"google.golang.org/protobuf/proto"

	"github.com/plantonhq/planton/e2e/framework/provider"
	kindv1 "github.com/plantonhq/planton/iac/catalogkindimportmap/v1"
	"github.com/plantonhq/planton/pkg/catalogkindreflect"
	"github.com/plantonhq/planton/pkg/iac/importmap"
	"github.com/plantonhq/planton/pkg/iac/tofu/importsettle"
	"github.com/plantonhq/planton/pkg/protobufyaml"
)

// ImportRoundTripEnvVar opts the import round-trip phase in. It stays opt-in
// because it roughly doubles a kind's E2E wall time (every resource is
// re-imported and re-planned) -- the scheduled matrix enables it per lane.
const ImportRoundTripEnvVar = "PLANTON_E2E_IMPORT_ROUNDTRIP"

// ImportRoundTripSkipAnnotation opts ONE scenario out of the round-trip
// phase; its value MUST state the reason (an empty value does not skip).
// It exists for configs that STRUCTURALLY cannot round-trip to zero
// changes no matter how correct the recipes are -- the first user: a
// scenario carrying write-only ForceNew SECRETS (a container group's
// secure environment variables), where a blind import necessarily lacks
// the secret, the config supplies it, and the only plan is a replace --
// which the oracle rightly refuses, and which ignore_changes must never
// paper over because rotating such a secret is SUPPOSED to replace the
// resource. The kind's recipes still enroll and still prove on its
// secret-free scenarios; the skip is per scenario, reason-carrying, and
// printed into the lane log so the record stays honest.
const ImportRoundTripSkipAnnotation = "planton.dev/e2e-import-roundtrip-skip"

// importRoundTripEnabled gates the phase: opted in, terraform engine (the
// pulumi arm rides the same recipes once its lane lands), and the kind
// actually ships an import map. File presence is the recipes' single
// enrollment signal everywhere -- this gate, the offline conformance guard,
// and the platform's catalog bundler all key off the same import-map.yaml,
// so a map cannot ship while dodging its checks. A scenario-declared,
// reason-carrying skip annotation (above) excludes ONE scenario.
func importRoundTripEnabled(tc *provider.KindTestContext) bool {
	if (os.Getenv(ImportRoundTripEnvVar) != "1" && !ProveMode()) ||
		tc.Engine != "terraform" ||
		!importmap.HasCatalogKindImportMap(tc.RepoRoot, tc.Provider, tc.Kind) {
		return false
	}
	if reason, err := ManifestAnnotation(tc.ManifestPath, ImportRoundTripSkipAnnotation); err == nil && reason != "" {
		lanef(tc.T, "  [import-rt] SKIP (scenario-declared): %s", reason)
		return false
	}
	return true
}

// runImportRoundTrip is the machine proof that a kind's import recipes
// are CORRECT, not just well-formed: with the deployed fixture's state set
// aside, every resource is re-imported "blind" -- addresses from the real
// state, IDs derived purely through the recipes (spec/metadata/outputs, no
// human) -- and a plan against the re-imported state must show zero changes.
// A recipe that imports the wrong resource, or misses one, cannot pass.
//
// The freshly-imported state replaces the deployed one for the DESTROY phase
// that follows, which is itself part of the proof: destroy tearing the
// fixture down cleanly shows the re-imported state fully owns the resources.
//
// In prove mode the re-import is an ADOPTION: Planton's own outputs are
// withheld, as they are for a resource someone else made, and only the import
// attributes a person reads from their cloud (the values whose recipe
// carries a where_to_find) are supplied -- taken from the lane's outputs, as
// the person would read them. A value nothing but a Planton output can give
// fails the round-trip: that recipe cannot adopt. The attributes supplied
// are returned, so the proof names what a person must give.
func runImportRoundTrip(tc *provider.KindTestContext) ([]string, int, error) {
	return importRoundTrip(tc)
}

// restoreRoundTripState puts the deployed state back after a failed
// round-trip, so the lane's later phases act on what DEPLOY applied.
func restoreRoundTripState(tc *provider.KindTestContext) error {
	statePath := filepath.Join(tc.TerraformWorkDir, "terraform.tfstate")
	asidePath := statePath + ".pre-roundtrip"
	if _, err := os.Stat(asidePath); err != nil {
		return nil
	}
	_ = os.Remove(statePath)
	return os.Rename(asidePath, statePath)
}

// settleImport records into the re-imported state what the provider can't
// read back (importsettle says which attributes, and why), exactly as the
// platform's import job does. A type whose configured values the import
// records (a certificate the cloud confirms by its thumbprint, a kubectl
// manifest's settings and, when the live object holds it, its manifest) is
// planned first, targeted and without a refresh, from the lane's own work
// folder: the deployed state set aside is never read, so the proof stays
// blind. That plan can hold secrets (a certificate and its password, a
// Secret's data), so it is run without the lane's logger and its file is
// removed at once. The lane's state is a local file no one else writes, so it
// is rewritten in place.
func settleImport(tc *provider.KindTestContext, opts *tt.Options, statePath string, addresses []string) error {
	document, err := os.ReadFile(statePath)
	if os.IsNotExist(err) {
		return nil // every address was one the provider can't import
	}
	if err != nil {
		return errors.Wrap(err, "reading the re-imported state")
	}
	planned, err := plannedValues(tc, opts, importsettle.PlannedAddresses(addresses))
	if err != nil {
		return err
	}
	settled, recorded, err := importsettle.Settle(document, addresses, planned)
	if err != nil {
		return errors.Wrap(err, "settling the import")
	}
	if len(recorded) == 0 {
		return nil
	}
	lanef(tc.T, "  [import-rt] recorded what the provider can't read back: %v", importsettle.Attributes(recorded))
	return errors.Wrap(os.WriteFile(statePath, settled, 0o600), "writing the re-imported state")
}

// plannedValues plans the given addresses alone, with no refresh, and returns
// each one's planned values; nil when there are none to plan.
func plannedValues(tc *provider.KindTestContext, opts *tt.Options, addresses []string) (map[string]map[string]any, error) {
	if len(addresses) == 0 {
		return nil, nil
	}
	silenced := *opts
	silenced.Logger = logger.Discard
	silenced.PlanFilePath = filepath.Join(tc.TerraformWorkDir, "settle.tfplan")
	defer os.Remove(silenced.PlanFilePath)
	args := []string{"plan", "-input=false", "-refresh=false", "-out=" + silenced.PlanFilePath}
	for _, varFile := range opts.VarFiles {
		args = append(args, "-var-file="+varFile)
	}
	for _, address := range addresses {
		args = append(args, "-target="+address)
	}
	if _, err := tt.RunTerraformCommandE(tc.T, &silenced, args...); err != nil {
		return nil, errors.Wrap(err, "planning the configured values the import records")
	}
	plan, err := tt.ShowWithStructE(tc.T, &silenced)
	if err != nil {
		return nil, errors.Wrap(err, "reading the plan of the configured values the import records")
	}
	planned := map[string]map[string]any{}
	for _, address := range addresses {
		if change, ok := plan.ResourceChangesMap[address]; ok && change.Change != nil {
			if after, ok := change.Change.After.(map[string]any); ok {
				planned[address] = after
			}
		}
	}
	return planned, nil
}

func importRoundTrip(tc *provider.KindTestContext) ([]string, int, error) {
	opts, ok := tc.TerraformOpts.(*tt.Options)
	if !ok || opts == nil {
		return nil, 0, errors.New("terraform options not initialized (runValidate must run first)")
	}
	workDir := tc.TerraformWorkDir

	// 1. Addresses come from the REAL deployed state -- never authored.
	stateList, err := tt.RunTerraformCommandE(tc.T, opts, "state", "list")
	if err != nil {
		return nil, 0, errors.Wrap(err, "listing deployed state")
	}
	var addresses []string
	for _, line := range strings.Split(stateList, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "data.") {
			addresses = append(addresses, line)
		}
	}
	if len(addresses) == 0 {
		return nil, 0, errors.New("deployed state lists no resources")
	}

	// 2. Set the deployed state aside -- the re-import starts blind.
	statePath := filepath.Join(workDir, "terraform.tfstate")
	asidePath := statePath + ".pre-roundtrip"
	if err := os.Rename(statePath, asidePath); err != nil {
		return nil, 0, errors.Wrap(err, "setting deployed state aside")
	}
	// A stale backup would let tofu offer state recovery paths that mask a
	// broken import; the round-trip must stand on imports alone.
	_ = os.Remove(statePath + ".backup")

	// 3. Resolve every import ID through the recipes -- no human values.
	catalog, err := importmap.LoadProviderCatalog(tc.RepoRoot, tc.Provider)
	if err != nil {
		return nil, 0, &importInputsUnreadableError{err: err}
	}
	kindMap, err := importmap.LoadCatalogKindImportMap(tc.RepoRoot, tc.Provider, tc.Kind)
	if err != nil {
		return nil, 0, &importInputsUnreadableError{err: err}
	}
	// Both declared tolerance classes merge into one allowlist for the plan
	// oracle: config-only attributes never exist cloud-side, write-normalized
	// attributes read back in a provider-normalized form -- either way an
	// in-place update touching only them is the documented post-import shape,
	// not a wrong import.
	// A declared tolerance is either a top-level attribute name ("force_destroy")
	// or a dotted sub-path ("spec.update_strategy") for the narrower class where
	// a provider's importer fails to read back ONE nested block while the rest
	// of the attribute must stay under the oracle. Dotted entries are collected
	// separately: the changed attribute is then re-compared with only those
	// sub-paths pruned, so an undeclared sibling drift still fails.
	formats := map[string]string{}
	notImportableReasons := map[string]string{}
	cloudAssignsID := map[string]bool{}
	toleratedAttributes := map[string]map[string]bool{}
	toleratedSubPaths := map[string][][]string{}
	for _, rt := range catalog.GetSpec().GetResourceTypes() {
		formats[rt.GetTerraformType()] = rt.GetIdFormat()
		if reason := rt.GetNotImportableUpstreamReason(); reason != "" {
			notImportableReasons[rt.GetTerraformType()] = reason
			cloudAssignsID[rt.GetTerraformType()] = rt.GetCloudAssignsId()
		}
		declared := append(append([]string{}, rt.GetConfigOnlyAttributes()...), rt.GetWriteNormalizedAttributes()...)
		for _, attr := range declared {
			if strings.Contains(attr, ".") {
				toleratedSubPaths[rt.GetTerraformType()] = append(
					toleratedSubPaths[rt.GetTerraformType()], importmap.SplitAttributePath(attr))
				continue
			}
			if toleratedAttributes[rt.GetTerraformType()] == nil {
				toleratedAttributes[rt.GetTerraformType()] = map[string]bool{}
			}
			toleratedAttributes[rt.GetTerraformType()][attr] = true
		}
	}

	// The kind map may additionally declare IMPORT-NORMALIZED sub-paths
	// scoped to ONE of its own resources -- values that cannot round-trip by
	// provider construction (a salted-hash computed attribute re-salts on
	// import) where the first post-adoption apply is functionally a no-op.
	// Collected per logical resource name so the tolerance never leaks to a
	// sibling resource of the same type.
	// Paths split through the shared grammar: dot-separated segments,
	// with bracket-quoted segments for keys that contain literal dots
	// (`data["password.db"]` — a plain dotted split would walk
	// data→password→db and never match the real key).
	normalizedSubPaths := map[string][][]string{}
	for _, nr := range kindMap.GetSpec().GetImportNormalized() {
		for _, sp := range nr.GetSubPaths() {
			normalizedSubPaths[nr.GetTofuResourceName()] = append(
				normalizedSubPaths[nr.GetTofuResourceName()], importmap.SplitAttributePath(sp.GetPath()))
		}
	}

	metadataName, spec, err := loadManifestMetadataAndSpec(tc.Kind, tc.ManifestPath)
	if err != nil {
		return nil, 0, err
	}

	// The round-trip has no user-pasted ARN, but the ACCOUNT-LEVEL ARN parts
	// (account_id, region) are properties of the deployed account itself, not
	// of any one resource -- the platform always knows them from the
	// connection, and here every ARN-shaped output carries the same
	// pair. Recipes for IDs that embed the account id (e.g. DynamoDB
	// contributor insights) stay blind-derivable. Per-resource parts
	// (resource_id/resource_name/arn) are deliberately NOT filled: those
	// genuinely require the user's ARN, and faking them from an unrelated
	// output would let a wrong recipe pass.
	accountArnParts := accountLevelArnParts(tc.FlatOutputs)
	connectionFacts := laneConnectionFacts(tc.Provider)
	// What the cloud holds for each resource, read from the deployed state
	// set aside above: a person adopting the resource reads the same values
	// in their cloud (each value's where_to_find says where).
	deployedAttributes, err := stateAttributes(asidePath)
	if err != nil {
		return nil, 0, err
	}

	skippedNotImportable := 0
	var supplied, trackers []string
	for _, address := range addresses {
		resourceType, logicalName, instanceKey, parsed := importmap.ParseTofuAddress(address)
		if !parsed {
			return nil, 0, errors.Errorf("address %q is not mappable (module-nested?)", address)
		}
		// Types the upstream provider ships no importer for cannot enter the
		// re-imported state. Their proof is the adopter's contract instead:
		// the oracle below expects the plan to propose re-CREATING exactly
		// these addresses, and the reconcile-apply executes it -- honest only
		// because the catalog admits the reason solely for upsert-convergent
		// create paths.
		if reason, declared := notImportableReasons[resourceType]; declared {
			if cloudAssignsID[resourceType] {
				// Re-creating it would make a second one beside the
				// survivor, never converge on it: nothing can adopt it.
				return nil, 0, &notAdoptableError{address: address, reason: strings.TrimSpace(reason)}
			}
			lanef(tc.T, "  [import-rt] skipping %s: %s not importable upstream (%s)", address, resourceType, reason)
			skippedNotImportable++
			if resourceType == "terraform_data" {
				trackers = append(trackers, address)
			}
			continue
		}
		idFormat, mapped := formats[resourceType]
		if !mapped {
			return nil, 0, errors.Errorf("no id_format for %s (address %s) -- the conformance guard should have caught this", resourceType, address)
		}
		addressIndex, hasAddressIndex := importmap.ParseTofuAddressIndex(address)
		rctx := importmap.ResolveContext{
			MetadataName:    metadataName,
			Spec:            spec,
			Outputs:         tc.FlatOutputs,
			AddressKey:      instanceKey,
			AddressIndex:    addressIndex,
			HasAddressIndex: hasAddressIndex,
			ConnectionFacts: connectionFacts,
			LogicalName:     logicalName,
			ArnParts:        accountArnParts,
			// The round-trip holds cluster credentials (the harness
			// exports KUBECONFIG), so it can serve secret-material
			// import IDs the way the human recipe does: by reading the
			// materialized Secret. The value feeds `tofu import` only
			// and is never printed.
			ReadClusterSecret: func(secretName, key string) (string, error) {
				return readClusterSecretKey(tc.FlatOutputs["namespace"], secretName, key)
			},
		}
		names := importmap.Placeholders(idFormat)
		if ProveMode() {
			adoption, attributes, err := adoptionContext(kindMap, idFormat, names, rctx, deployedAttributes[address])
			if err != nil {
				return nil, 0, errors.Wrapf(err, "address %s", address)
			}
			rctx = adoption
			supplied = appendUnique(supplied, attributes...)
		}
		resolved, unresolved := importmap.ResolveValues(kindMap, names, rctx)
		// Only required placeholders abort the blind import -- optional
		// ("{name?}") segments are provider-documented as legitimately empty
		// for some variants and render as "".
		if missing := requiredUnresolved(idFormat, unresolved); len(missing) > 0 {
			return nil, 0, errors.Errorf("address %s: values %v not derivable from spec/metadata/outputs -- blind import impossible", address, missing)
		}
		importID, err := importmap.RenderID(idFormat, resolved)
		if err != nil {
			return nil, 0, errors.Wrapf(err, "address %s", address)
		}

		// An ID carrying a cluster-Secret-derived value IS secret
		// material: redact it from the progress line, silence
		// terratest's command echo (it prints full argv), and keep it
		// out of error wraps.
		displayID := importID
		importOpts := opts
		if idContainsSecret(idFormat, importmap.SecretDerivedNames(kindMap)) {
			displayID = "[redacted secret-material import ID]"
			silenced := *opts
			silenced.Logger = logger.Discard
			importOpts = &silenced
		}
		lanef(tc.T, "  [import-rt] tofu import %s %s", address, displayID)
		args := []string{"import", "-input=false"}
		for _, varFile := range opts.VarFiles {
			args = append(args, "-var-file="+varFile)
		}
		args = append(args, address, importID)
		if _, err := tt.RunTerraformCommandE(tc.T, importOpts, args...); err != nil {
			return nil, 0, errors.Wrapf(err, "importing %s as %q", address, displayID)
		}
	}

	// 3a. What a provider can't read back after an import is recorded as part
	// of it, exactly as the platform's import job does.
	if err := settleImport(tc, opts, statePath, addresses); err != nil {
		return nil, 0, err
	}

	// 3b. OpenTofu's own trackers (terraform_data) hold nothing in the cloud and
	// cannot be imported, but a module may name one in an object's
	// replace_triggered_by. Left for the plan, the tracker is created there,
	// and creating it replaces the adopted object: the first apply would
	// destroy what the person adopted. So an adoption creates the trackers
	// first, on their own, which changes nothing in the cloud; the plan
	// after it then leaves the objects alone.
	if len(trackers) > 0 {
		lanef(tc.T, "  [import-rt] creating %d OpenTofu tracker(s) before the plan: %v", len(trackers), trackers)
		args := []string{"apply", "-input=false", "-auto-approve"}
		for _, varFile := range opts.VarFiles {
			args = append(args, "-var-file="+varFile)
		}
		for _, address := range trackers {
			args = append(args, "-target="+address)
		}
		if _, err := tt.RunTerraformCommandE(tc.T, opts, args...); err != nil {
			return nil, 0, errors.Wrap(err, "creating the OpenTofu trackers before the plan")
		}
	}

	// 4. The truth oracle: a plan over the re-imported state must propose no
	// real change. "Real" is precise, not exit-code-blunt: a bare
	// -detailed-exitcode would fail every kind whose config sets a
	// CONFIG-ONLY attribute (aws_s3_bucket.force_destroy is engine delete
	// behavior with no cloud-side existence -- no import can ever carry it,
	// and it legitimately plans as an in-place update after any import) or a
	// WRITE-NORMALIZED one (policy documents read back provider-normalized).
	// So the plan JSON is inspected structurally: creates, destroys, and
	// replaces always fail; in-place updates pass only when every changed
	// attribute is declared in the provider catalog's tolerance lists.
	// Shallow-copy the options: the show-with-struct helper requires a plan
	// file path, and the shared opts must stay pristine for the DESTROY phase.
	planOpts := *opts
	planOpts.PlanFilePath = filepath.Join(workDir, "roundtrip.tfplan")
	planStruct, err := tt.InitAndPlanAndShowWithStructE(tc.T, &planOpts)
	if err != nil {
		return nil, 0, errors.Wrap(err, "plan after re-import")
	}
	tolerated := 0
	recreated := 0
	recreatedReasons := map[string]string{}
	for address, rc := range planStruct.ResourceChangesMap {
		if rc.Change == nil || rc.Change.Actions.NoOp() || rc.Change.Actions.Read() || rc.Mode == "data" {
			continue
		}
		// A not-importable type's address was deliberately never imported, so
		// the ONLY honest plan for it is a create (the adopter's first apply
		// re-puts the resource). Anything else on such an address -- and a
		// create on any other type -- still fails.
		if _, declared := notImportableReasons[rc.Type]; declared && rc.Change.Actions.Create() {
			lanef(tc.T, "  [import-rt] tolerating re-create of %s: %s not importable upstream; the reconcile-apply takes ownership",
				address, rc.Type)
			recreated++
			recreatedReasons[address] = notImportableReasons[rc.Type]
			continue
		}
		if !rc.Change.Actions.Update() {
			// Where the state was kept is for the engineer at this machine,
			// never for the error: the error becomes the proof's public
			// reason.
			lanef(tc.T, "  [import-rt] deployed state kept at %s", asidePath)
			return nil, 0, errors.Errorf(
				"plan after blind re-import proposes %v on %s -- the recipes imported the wrong resource or missed one",
				rc.Change.Actions, address)
		}
		changed := changedTopLevelAttributes(rc.Change.Before, rc.Change.After)
		_, changeLogicalName, _, _ := importmap.ParseTofuAddress(address)
		// Plugin-framework providers mark COMPUTED attributes (id, metadata,
		// status objects) as unknown on every in-place update -- the plan
		// cannot state their post-apply values, so they surface here as
		// "known before, absent after". That is a property of how the
		// framework plans recomputation, never evidence of a wrong import,
		// and no catalog declaration can cover it (computed attributes are
		// not config-only). Prune exactly the attributes the plan itself
		// marks after_unknown as a WHOLE; partially-unknown objects and all
		// known drift stay under the oracle.
		unknownAfter := wholeAttributeAfterUnknown(rc.Change.AfterUnknown)
		for _, attribute := range changed {
			if unknownAfter[attribute] {
				continue
			}
			if toleratedAttributes[rc.Type][attribute] {
				continue
			}
			if changeCoveredBySubPaths(rc.Change.Before, rc.Change.After, attribute, toleratedSubPaths[rc.Type]) {
				continue
			}
			// The kind map's own resource-scoped declarations (see the
			// import_normalized vocabulary): tolerated exactly like catalog
			// sub-paths, but only for THIS logical resource.
			if changeCoveredBySubPaths(rc.Change.Before, rc.Change.After, attribute, normalizedSubPaths[changeLogicalName]) {
				continue
			}
			lanef(tc.T, "  [import-rt] deployed state kept at %s", asidePath)
			return nil, 0, errors.Errorf(
				"plan after blind re-import updates %s.%s (changed: %v) -- not a declared config-only/write-normalized attribute of %s nor an import-normalized sub-path of the kind map",
				address, attribute, changed, rc.Type)
		}
		lanef(tc.T, "  [import-rt] tolerating declared update on %s: %v (config-only/write-normalized in the %s catalog, or import-normalized in the kind map)",
			address, changed, tc.Provider)
		tolerated++
	}

	lanef(tc.T, "  [import-rt] %d resources re-imported blind; plan proposes no real change (%d config-only updates tolerated, %d not-importable-upstream re-creates via reconcile-apply)",
		len(addresses)-skippedNotImportable, tolerated, recreated)

	// 5. Reconcile the imported state the way a real adopter does: import →
	// APPLY → operate. An import cannot read CONFIG-ONLY attributes back
	// from the cluster, so the freshly-imported state carries them
	// null/false — and since this state replaces the deployed one for the
	// DESTROY phase, any delete semantics riding a config-only attribute
	// silently degrade (verified live: a kubectl_manifest `wait = true`
	// delete returned instantly from imported state and wedged an
	// operator-finalizer drain, while the same config blocked correctly
	// from applied state). Applying the just-proven plan writes those
	// attributes into state; the oracle above already guarantees the apply
	// changes nothing real.
	if _, err := tt.RunTerraformCommandE(tc.T, &planOpts, "apply", "-input=false", "-auto-approve", planOpts.PlanFilePath); err != nil {
		if refused := refusedRecreate(err.Error(), recreatedReasons); refused != nil {
			return nil, 0, refused
		}
		return nil, 0, errors.Wrap(err, "reconcile-apply after the re-import (import → apply → operate)")
	}

	return supplied, len(addresses) - skippedNotImportable, nil
}

// accountLevelArnParts extracts the account_id and region from the first
// ARN-shaped output. Within one deployment every ARN carries the same
// account (and, for regional services, the same region), so these two parts
// are deployment-level facts -- the same facts the platform derives from the
// provider connection in the real import flow.
func accountLevelArnParts(flatOutputs map[string]string) map[string]string {
	parts := map[string]string{}
	for _, value := range flatOutputs {
		if !strings.HasPrefix(value, "arn:") {
			continue
		}
		// arn:partition:service:region:account-id:resource
		segments := strings.SplitN(value, ":", 6)
		if len(segments) < 6 {
			continue
		}
		// Global-service ARNs (S3, IAM) leave region -- and S3 even the
		// account -- empty, so each part fills from the first ARN that
		// carries it.
		if parts["account_id"] == "" && segments[4] != "" {
			parts["account_id"] = segments[4]
		}
		if parts["region"] == "" && segments[3] != "" {
			parts["region"] = segments[3]
		}
		if parts["account_id"] != "" && parts["region"] != "" {
			break
		}
	}
	if len(parts) == 0 {
		return nil
	}
	return parts
}

// requiredUnresolved filters the unresolved placeholder names down to the
// ones the id_format marks required -- the only ones that block a blind
// import.
func requiredUnresolved(idFormat string, unresolved []string) []string {
	required := map[string]bool{}
	for _, name := range importmap.RequiredPlaceholders(idFormat) {
		required[name] = true
	}
	var missing []string
	for _, name := range unresolved {
		if required[name] {
			missing = append(missing, name)
		}
	}
	return missing
}

// changeCoveredBySubPaths reports whether the drift on ONE changed top-level
// attribute is fully explained by the declared dotted sub-paths: both sides
// are re-compared with those sub-paths pruned, and only if the remainder is
// identical is the change tolerated. Sub-path segments walk JSON objects and
// apply element-wise through arrays (Terraform plan JSON renders blocks as
// arrays), so "spec.update_strategy" prunes spec[i].update_strategy on both
// sides. Any structural surprise fails closed (returns false).
func changeCoveredBySubPaths(before, after interface{}, attribute string, subPaths [][]string) bool {
	if len(subPaths) == 0 {
		return false
	}
	var relevant [][]string
	for _, p := range subPaths {
		if p[0] == attribute {
			relevant = append(relevant, p[1:])
		}
	}
	if len(relevant) == 0 {
		return false
	}
	beforeMap, beforeOK := before.(map[string]interface{})
	afterMap, afterOK := after.(map[string]interface{})
	if !beforeOK || !afterOK {
		return false
	}
	prunedBefore := pruneSubPaths(beforeMap[attribute], relevant)
	prunedAfter := pruneSubPaths(afterMap[attribute], relevant)
	return reflect.DeepEqual(prunedBefore, prunedAfter)
}

// pruneSubPaths returns a deep copy of value with every declared sub-path
// removed. Arrays are traversed element-wise; scalar leaves along a declared
// path are dropped wherever the path bottoms out.
func pruneSubPaths(value interface{}, paths [][]string) interface{} {
	if len(paths) == 0 {
		return value
	}
	switch typed := value.(type) {
	case map[string]interface{}:
		copied := make(map[string]interface{}, len(typed))
		for key, child := range typed {
			var childPaths [][]string
			drop := false
			for _, p := range paths {
				if len(p) > 0 && p[0] == key {
					if len(p) == 1 {
						drop = true
						break
					}
					childPaths = append(childPaths, p[1:])
				}
			}
			if drop {
				continue
			}
			copied[key] = pruneSubPaths(child, childPaths)
		}
		return copied
	case []interface{}:
		copied := make([]interface{}, len(typed))
		for i, element := range typed {
			copied[i] = pruneSubPaths(element, paths)
		}
		return copied
	default:
		return value
	}
}

// wholeAttributeAfterUnknown returns the top-level attributes the plan marks
// entirely unknown post-apply (after_unknown value is literal true). Only a
// WHOLLY unknown attribute is returned: an object with some unknown members
// (a map value in after_unknown) is not pruned, so known sibling drift
// inside it still fails the oracle.
func wholeAttributeAfterUnknown(afterUnknown interface{}) map[string]bool {
	result := map[string]bool{}
	unknownMap, ok := afterUnknown.(map[string]interface{})
	if !ok {
		return result
	}
	for k, v := range unknownMap {
		if b, isBool := v.(bool); isBool && b {
			result[k] = true
		}
	}
	return result
}

// changedTopLevelAttributes diffs a plan change's before/after objects and
// returns the top-level attribute names whose values differ. Both sides are
// JSON objects for managed resources; anything non-object degrades to a
// sentinel so the caller fails closed rather than tolerating blindly.
func changedTopLevelAttributes(before, after interface{}) []string {
	beforeMap, beforeOK := before.(map[string]interface{})
	afterMap, afterOK := after.(map[string]interface{})
	if !beforeOK || !afterOK {
		return []string{"<non-object change>"}
	}
	keys := map[string]bool{}
	for k := range beforeMap {
		keys[k] = true
	}
	for k := range afterMap {
		keys[k] = true
	}
	var changed []string
	for k := range keys {
		if !reflect.DeepEqual(beforeMap[k], afterMap[k]) {
			changed = append(changed, k)
		}
	}
	sort.Strings(changed)
	return changed
}

// loadManifestMetadataAndSpec loads the scenario manifest into the kind's api
// message and returns the metadata.name plus the spec message the recipe
// derivations read.
func loadManifestMetadataAndSpec(kindDir, manifestPath string) (string, proto.Message, error) {
	kind := catalogkindreflect.KindFromString(kindDir)
	apiMessage, err := catalogkindreflect.NewInstance(kind)
	if err != nil {
		return "", nil, errors.Wrapf(err, "no proto instance for kind %s", kindDir)
	}
	if err := protobufyaml.Load(manifestPath, apiMessage); err != nil {
		return "", nil, errors.Wrapf(err, "loading manifest %s", manifestPath)
	}

	reflected := apiMessage.ProtoReflect()
	metadataField := reflected.Descriptor().Fields().ByName("metadata")
	specField := reflected.Descriptor().Fields().ByName("spec")
	if metadataField == nil || specField == nil {
		return "", nil, errors.Errorf("%s is not a KRM envelope", reflected.Descriptor().FullName())
	}
	nameField := metadataField.Message().Fields().ByName("name")
	metadataName := reflected.Get(metadataField).Message().Get(nameField).String()
	spec := reflected.Get(specField).Message().Interface()
	return metadataName, spec, nil
}

// idContainsSecret reports whether any placeholder of the id_format is a
// secret-derived value (per the kind map's declarations).
func idContainsSecret(idFormat string, secretNames map[string]bool) bool {
	for _, name := range importmap.Placeholders(idFormat) {
		if secretNames[name] {
			return true
		}
	}
	return false
}

// readClusterSecretKey reads one data key of a Kubernetes Secret through
// the ambient KUBECONFIG (the harness exports it) -- the cluster-connected
// implementation behind the from_cluster_secret_key derivation arm. The
// returned value is secret material and must never be logged.
func readClusterSecretKey(namespace, secretName, key string) (string, error) {
	if namespace == "" {
		return "", errors.New("no namespace in the flattened outputs to scope the Secret read")
	}
	out, err := exec.Command("kubectl", "get", "secret", secretName,
		"-n", namespace, "-o", fmt.Sprintf("jsonpath={.data.%s}", key)).Output()
	if err != nil {
		return "", errors.Wrapf(err, "reading secret %s/%s", namespace, secretName)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(out)))
	if err != nil {
		return "", errors.Wrapf(err, "decoding secret %s/%s key %s", namespace, secretName, key)
	}
	return string(decoded), nil
}

// adoptionContext is the resolve context of a person adopting a resource
// Planton never deployed: no outputs and no cluster Secret reader. A value
// nothing else derives is one the person gives. It must carry a
// where_to_find, and the lane gives it as the person would read it: from an
// output when the module exports it, otherwise from what the cloud holds for
// this resource (its deployed state's import ID, matched against the
// id_format, or its attribute of the same name). An optional placeholder
// that resolves nowhere stays empty. It returns the adoption context and the
// names the person gave.
func adoptionContext(m *kindv1.CatalogKindImportMap, idFormat string, names []string, full importmap.ResolveContext, deployed map[string]interface{}) (importmap.ResolveContext, []string, error) {
	adoption := importmap.ForAdoption(full)
	withOutputs, _ := importmap.ResolveValues(m, names, full)
	_, unresolved := importmap.ResolveValues(m, names, adoption)
	if len(unresolved) == 0 {
		return adoption, nil, nil
	}
	whereToFind := map[string]bool{}
	for _, v := range m.GetSpec().GetValues() {
		if v.GetWhereToFind() != "" {
			whereToFind[v.GetName()] = true
		}
	}
	required := map[string]bool{}
	for _, name := range importmap.RequiredPlaceholders(idFormat) {
		required[name] = true
	}
	fromCloud := cloudValues(idFormat, deployed)
	// A provider may keep the one value a person reads under `id` alone (an
	// API Gateway mapping's id is the mapping id, while it imports as
	// "{api_mapping_id}/{domain_name}"). When exactly one required value is
	// still unread and the resource's id is not the whole import id, that
	// value is the id. A wrong guess fails the import, never passes it.
	if id, ok := deployed["id"].(string); ok && id != "" && importmap.ParseID(idFormat, id) == nil {
		var unread []string
		for _, name := range unresolved {
			if required[name] && whereToFind[name] && withOutputs[name] == "" && fromCloud[name] == "" {
				unread = append(unread, name)
			}
		}
		if len(unread) == 1 {
			fromCloud[unread[0]] = id
		}
	}
	adoption.Supplied = map[string]string{}
	var attributes, needsOutput, unreadable []string
	for _, name := range unresolved {
		value := withOutputs[name]
		if value == "" {
			value = fromCloud[name]
		}
		switch {
		case value == "" && !required[name]:
			// An optional part this resource does not have.
		case !whereToFind[name]:
			needsOutput = append(needsOutput, name)
		case value == "":
			unreadable = append(unreadable, name)
		default:
			adoption.Supplied[name] = value
			attributes = append(attributes, name)
		}
	}
	if len(needsOutput) > 0 {
		return adoption, attributes, errors.Errorf("values %v need a Planton output: nobody adopting a resource made elsewhere could give them (add a where_to_find, or a derivation from the name or spec)", needsOutput)
	}
	if len(unreadable) > 0 {
		return adoption, attributes, errors.Errorf("values %v have a where_to_find, but the lane could read them neither from an output nor from the deployed resource (its import ID did not match the id_format, and it has no attribute of that name)", unreadable)
	}
	return adoption, attributes, nil
}

// cloudValues reads placeholder values from what the cloud holds for one
// resource: its import ID matched against the id_format, then any
// attribute named like a placeholder.
func cloudValues(idFormat string, deployed map[string]interface{}) map[string]string {
	values := map[string]string{}
	if deployed == nil {
		return values
	}
	if id, ok := deployed["id"].(string); ok {
		for k, v := range importmap.ParseID(idFormat, id) {
			values[k] = v
		}
	}
	for _, name := range importmap.Placeholders(idFormat) {
		if values[name] != "" {
			continue
		}
		if v, ok := deployed[name].(string); ok && v != "" {
			values[name] = v
		}
	}
	return values
}

// stateAttributes reads a state file's managed resource instances, keyed by
// their address as `tofu state list` prints it.
func stateAttributes(path string) (map[string]map[string]interface{}, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrap(err, "reading the deployed state")
	}
	var state struct {
		Resources []struct {
			Mode      string `json:"mode"`
			Type      string `json:"type"`
			Name      string `json:"name"`
			Module    string `json:"module"`
			Instances []struct {
				IndexKey   interface{}            `json:"index_key"`
				Attributes map[string]interface{} `json:"attributes"`
			} `json:"instances"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return nil, errors.Wrap(err, "parsing the deployed state")
	}
	out := map[string]map[string]interface{}{}
	for _, r := range state.Resources {
		if r.Mode != "managed" || r.Module != "" {
			continue
		}
		for _, inst := range r.Instances {
			address := r.Type + "." + r.Name
			switch key := inst.IndexKey.(type) {
			case string:
				address += fmt.Sprintf("[%q]", key)
			case float64:
				address += fmt.Sprintf("[%d]", int(key))
			}
			out[address] = inst.Attributes
		}
	}
	return out, nil
}

// laneConnectionFacts are the facts of the lane's connection, as the
// provider's harness exported them: the Google Cloud project, the Azure
// subscription.
func laneConnectionFacts(provider string) map[string]string {
	switch provider {
	case "gcp":
		return map[string]string{"project_id": os.Getenv("GOOGLE_PROJECT")}
	case "azure":
		return map[string]string{"subscription_id": os.Getenv("ARM_SUBSCRIPTION_ID")}
	}
	return nil
}

func appendUnique(list []string, values ...string) []string {
	for _, v := range values {
		found := false
		for _, existing := range list {
			if existing == v {
				found = true
				break
			}
		}
		if !found {
			list = append(list, v)
		}
	}
	return list
}

// notAdoptableError is a reconcile-apply that failed re-creating a type the
// upstream provider ships no importer for: the cloud refused a second one
// beside the survivor, so the resource cannot be adopted at all. It is the
// catalog's stated reason, not a recipe fault, so the import reads skipped
// with that reason rather than failed.
type notAdoptableError struct {
	address string
	reason  string
}

func (e *notAdoptableError) Error() string {
	return fmt.Sprintf("%s cannot be adopted: %s", e.address, e.reason)
}

// refusedRecreate finds, in a failed reconcile-apply's output, the
// not-importable address whose re-create the cloud refused. OpenTofu names
// the failing resource as "with <address>," in each diagnostic.
func refusedRecreate(output string, recreated map[string]string) *notAdoptableError {
	addresses := make([]string, 0, len(recreated))
	for address := range recreated {
		addresses = append(addresses, address)
	}
	sort.Strings(addresses)
	for _, address := range addresses {
		if strings.Contains(output, "with "+address+",") {
			return &notAdoptableError{address: address, reason: strings.TrimSpace(recreated[address])}
		}
	}
	return nil
}

// importInputsUnreadableError is the round-trip failing to read its own
// inputs -- the provider's import catalog or the kind's import map -- before
// anything is imported. It says nothing about the kind: most often the
// working tree moved under a run whose test binary was built earlier (a
// catalog field the binary does not know yet). The lane is broken, never a
// recorded import failure, so the run is repeated instead of trusted.
type importInputsUnreadableError struct {
	err error
}

func (e *importInputsUnreadableError) Error() string {
	return "the import round-trip could not read its inputs (re-run the kind; the tree may have changed under the run): " + e.err.Error()
}

func (e *importInputsUnreadableError) Unwrap() error { return e.err }
