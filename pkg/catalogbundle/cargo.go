package catalogbundle

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	controlprofilev1 "github.com/plantonhq/planton/compliance/catalogkindcontrolprofile/v1"
	controlcatalogv1 "github.com/plantonhq/planton/compliance/controlcatalog/v1"
	frameworkcrosswalkv1 "github.com/plantonhq/planton/compliance/frameworkcrosswalk/v1"
	derivationv1 "github.com/plantonhq/planton/finops/catalogkindcostderivation/v1"
	costestimatev1 "github.com/plantonhq/planton/finops/catalogkindcostestimate/v1"
	costprofilev1 "github.com/plantonhq/planton/finops/catalogkindcostprofile/v1"
	pricebookv1 "github.com/plantonhq/planton/finops/pricebook/v1"
	permissionsv1 "github.com/plantonhq/planton/iac/catalogkindpermissions/v1"
	"github.com/plantonhq/planton/pkg/downloads/modulefiles"
	"github.com/plantonhq/planton/pkg/iac/actioninventory"
	"github.com/plantonhq/planton/pkg/protobufyaml"
	e2eprofilev1 "github.com/plantonhq/planton/qa/catalogkinde2eprofile/v1"
	proofv1 "github.com/plantonhq/planton/qa/catalogkindproofrecord/v1"
)

// Fact-sheet cargo is the bundle's verified cost/posture/permissions data:
// each covered kind's cost profile, control profile, permission
// manifest, and (when priced) its generated per-preset estimate, packed
// byte-identical to their tree sources, plus the central documents that
// give them meaning (the control catalog, the framework crosswalks, and the
// pinned per-provider price books). Coverage is presence-based: a kind
// without fact-sheets ships no cargo and its catalog entry carries no
// summaries -- absence is the honest state, never a fabricated zero.
const (
	costsPrefix       = "costs/"       // costs/<provider>/<kind>.yaml       <- catalog/<provider>/<kind>/cost.yaml
	controlsPrefix    = "controls/"    // controls/<provider>/<kind>.yaml    <- catalog/<provider>/<kind>/controls.yaml
	permissionsPrefix = "permissions/" // permissions/<provider>/<kind>.yaml <- catalog/<provider>/<kind>/iac/permissions.yaml
	estimatesPrefix   = "estimates/"   // estimates/<provider>/<kind>.yaml   <- catalog/_pricing/estimates/<kind>.yaml
	derivationsPrefix = "derivations/" // derivations/<provider>/<kind>.yaml <- catalog/_pricing/derivations/<kind>.yaml
	compliancePrefix  = "compliance/"  // the control catalog + frameworks/<framework>.yaml crosswalks
	pricebooksPrefix  = "pricebooks/"  // pricebooks/<provider>.yaml         <- catalog/_pricing/pricebook/<provider>.yaml
	proofsPrefix      = "proofs/"      // proofs/<provider>/<kind>.yaml      <- catalog/<provider>/<kind>/e2e/proof.yaml
	profilesPrefix    = "profiles/"    // profiles/<provider>/<kind>.yaml    <- catalog/<provider>/<kind>/e2e/profile.yaml

	// assignableRolesEntryName is the catalog's list of roles a connection
	// may let Planton assign (<- catalog/_permissions/assignable-roles.yaml):
	// one document for every cloud, read by the platform for the roles, their
	// ids and their sentences. Unlike the other cargo it is not packed
	// byte-identical to its tree source: the build joins each role's contents
	// (what the role allows) from the inventory snapshots under
	// pkg/iac/actioninventory, the same contents the proof read, because the
	// platform renders a connection's AWS permissions boundary from them and
	// reads nothing but the bundle. The list never authors them twice.
	assignableRolesEntryName = "assignable-roles.yaml"

	controlsCatalogEntryName = compliancePrefix + "controls-catalog.yaml"
	frameworksEntryPrefix    = compliancePrefix + "frameworks/"
)

// kindCargo is one kind's parsed fact-sheets. The parsed forms
// are produced from the exact bytes the bundle packs, so the entry
// summaries projected from them can never disagree with the cargo a
// consumer reads -- and the conformance gate re-proves that agreement from
// the finished zip.
type kindCargo struct {
	provider string
	kindDir  string

	cost        *costprofilev1.CatalogKindCostProfile
	controls    *controlprofilev1.CatalogKindControlProfile
	permissions *permissionsv1.CatalogKindPermissions
	// estimate is nil for covered kinds that deliberately ship no
	// estimate document (rate-delegated kinds whose honest price
	// exists only at composition time).
	estimate *costestimatev1.CatalogKindCostEstimate
	// derivation is nil for covered kinds whose estimates are still
	// hand-modeled -- derivations join kind by kind, and a
	// server-side estimator prices exactly the kinds whose rules are
	// aboard.
	derivation *derivationv1.CatalogKindCostDerivation
	// proof and profile are nil when the kind has none: a kind no run
	// proved, or one with no e2e profile at all.
	proof   *proofv1.CatalogKindProofRecord
	profile *e2eprofilev1.CatalogKindE2EProfile
	// terraformDigest is the HCL module's digest today; empty when the
	// kind ships none.
	terraformDigest string
	// importRecipeDigest is the kind's import recipe's digest today; empty
	// when it has none.
	importRecipeDigest string
}

// collectCargo gathers the catalog tree's fact-sheet sidecars and central
// documents into bundle entries and returns the parsed cargo keyed by
// <provider>/<kind>. The sidecar standard is whole-or-not-at-all -- a
// kind with any fact-sheet must have all three -- and an estimate must
// belong to a covered kind; violations fail the build with the exact
// list. Underscore-prefixed catalog directories (central data homes and the
// _test provider) never ship kind cargo.
func collectCargo(catalogDir string, entries map[string][]byte) (map[string]*kindCargo, error) {
	cargo := map[string]*kindCargo{}
	byKindDir := map[string]*kindCargo{}
	var problems []string

	costMatches, err := filepath.Glob(filepath.Join(catalogDir, "*", "*", "cost.yaml"))
	if err != nil {
		return nil, err
	}
	for _, match := range costMatches {
		kindPath := filepath.Dir(match)
		kindDir := filepath.Base(kindPath)
		provider := filepath.Base(filepath.Dir(kindPath))
		if strings.HasPrefix(provider, "_") {
			continue
		}
		key := provider + "/" + kindDir

		c := &kindCargo{
			provider:    provider,
			kindDir:     kindDir,
			cost:        &costprofilev1.CatalogKindCostProfile{},
			controls:    &controlprofilev1.CatalogKindControlProfile{},
			permissions: &permissionsv1.CatalogKindPermissions{},
		}
		sidecars := []struct {
			path      string
			entryName string
			doc       proto.Message
		}{
			{match, costsPrefix + key + ".yaml", c.cost},
			{filepath.Join(kindPath, "controls.yaml"), controlsPrefix + key + ".yaml", c.controls},
			{filepath.Join(kindPath, "iac", "permissions.yaml"), permissionsPrefix + key + ".yaml", c.permissions},
		}
		complete := true
		for _, sidecar := range sidecars {
			content, err := os.ReadFile(sidecar.path)
			if err != nil {
				problems = append(problems, fmt.Sprintf(
					"%s: the sidecar standard is whole-or-not-at-all, but %s is unreadable: %v", key, sidecar.path, err))
				complete = false
				continue
			}
			if err := protobufyaml.LoadYamlBytes(content, sidecar.doc); err != nil {
				problems = append(problems, fmt.Sprintf("%s does not parse against its schema: %v", sidecar.path, err))
				complete = false
				continue
			}
			entries[sidecar.entryName] = content
		}
		if !complete {
			continue
		}
		verdictProblems, err := collectVerdictCargo(catalogDir, kindPath, key, c, entries)
		if err != nil {
			return nil, err
		}
		problems = append(problems, verdictProblems...)
		cargo[key] = c
		byKindDir[kindDir] = c
	}

	// The reverse direction of whole-or-not-at-all: a controls or
	// permissions sidecar existing without its cost profile.
	for glob, label := range map[string]string{
		filepath.Join(catalogDir, "*", "*", "controls.yaml"):           "controls.yaml",
		filepath.Join(catalogDir, "*", "*", "iac", "permissions.yaml"): "iac/permissions.yaml",
	} {
		matches, err := filepath.Glob(glob)
		if err != nil {
			return nil, err
		}
		for _, match := range matches {
			rel, err := filepath.Rel(catalogDir, match)
			if err != nil {
				return nil, err
			}
			parts := strings.Split(rel, string(filepath.Separator))
			if strings.HasPrefix(parts[0], "_") {
				continue
			}
			if _, covered := cargo[parts[0]+"/"+parts[1]]; !covered {
				problems = append(problems, fmt.Sprintf(
					"%s/%s: ships %s without a cost.yaml -- the sidecar standard is whole-or-not-at-all", parts[0], parts[1], label))
			}
		}
	}

	// Estimates are generated centrally, one document per covered
	// kind, re-keyed to the provider/kind convention every other
	// bundle tree uses.
	estimateMatches, err := filepath.Glob(filepath.Join(catalogDir, "_pricing", "estimates", "*.yaml"))
	if err != nil {
		return nil, err
	}
	for _, match := range estimateMatches {
		kindDir := strings.TrimSuffix(filepath.Base(match), ".yaml")
		c := byKindDir[kindDir]
		if c == nil {
			problems = append(problems, fmt.Sprintf(
				"estimate %s belongs to no kind with a cost profile -- estimates price covered kinds only", match))
			continue
		}
		content, err := os.ReadFile(match)
		if err != nil {
			return nil, err
		}
		estimate := &costestimatev1.CatalogKindCostEstimate{}
		if err := protobufyaml.LoadYamlBytes(content, estimate); err != nil {
			problems = append(problems, fmt.Sprintf("%s does not parse against its schema: %v", match, err))
			continue
		}
		c.estimate = estimate
		entries[estimatesPrefix+c.provider+"/"+c.kindDir+".yaml"] = content
	}

	// Cost derivations are authored centrally, one document per derived
	// kind, re-keyed to the same provider/kind convention. Presence
	// is per kind: a derivation requires its kind's cost cargo,
	// never the other way around.
	derivationMatches, err := filepath.Glob(filepath.Join(catalogDir, "_pricing", "derivations", "*.yaml"))
	if err != nil {
		return nil, err
	}
	for _, match := range derivationMatches {
		kindDir := strings.TrimSuffix(filepath.Base(match), ".yaml")
		c := byKindDir[kindDir]
		if c == nil {
			problems = append(problems, fmt.Sprintf(
				"derivation %s belongs to no kind with a cost profile -- derivations price covered kinds only", match))
			continue
		}
		content, err := os.ReadFile(match)
		if err != nil {
			return nil, err
		}
		derivation := &derivationv1.CatalogKindCostDerivation{}
		if err := protobufyaml.LoadYamlBytes(content, derivation); err != nil {
			problems = append(problems, fmt.Sprintf("%s does not parse against its schema: %v", match, err))
			continue
		}
		c.derivation = derivation
		entries[derivationsPrefix+c.provider+"/"+c.kindDir+".yaml"] = content
	}

	// The central documents ride whenever any kind cargo does: control
	// profiles are meaningless without the control catalog they cite, the
	// crosswalks and price books are the release-owned context every
	// consuming surface reads beside the fact-sheets, and the assignable
	// roles are what a permission manifest's assigned_roles entries are
	// limited to.
	if len(cargo) > 0 {
		centralProblems, err := collectCentralCargo(catalogDir, entries)
		if err != nil {
			return nil, err
		}
		problems = append(problems, centralProblems...)
	}

	if len(problems) > 0 {
		sort.Strings(problems)
		return nil, fmt.Errorf(
			"the catalog tree's fact-sheet cargo cannot ship (%d finding(s)):\n  %s",
			len(problems), strings.Join(problems, "\n  "))
	}
	return cargo, nil
}

// collectCentralCargo packs the control catalog, the framework crosswalks,
// the per-provider price books, and the assignable roles, each strictly
// parsed before packing.
func collectCentralCargo(catalogDir string, entries map[string][]byte) ([]string, error) {
	var problems []string

	// The catalog tree sits at the repository root, beside pkg/ -- the same
	// layout actioninventory.LoadAssignableRoles reads the list through.
	rolesContent, err := assignableRolesCargo(filepath.Dir(catalogDir))
	if err != nil {
		problems = append(problems, fmt.Sprintf("kind cargo is aboard but the assignable roles cannot ship: %v", err))
	} else {
		entries[assignableRolesEntryName] = rolesContent
	}

	catalogPath := filepath.Join(catalogDir, "_compliance", "controls-catalog.yaml")
	content, err := os.ReadFile(catalogPath)
	if err != nil {
		problems = append(problems, fmt.Sprintf(
			"kind cargo is aboard but the control catalog is unreadable at %s: %v", catalogPath, err))
	} else if err := protobufyaml.LoadYamlBytes(content, &controlcatalogv1.ControlCatalog{}); err != nil {
		problems = append(problems, fmt.Sprintf("%s does not parse against its schema: %v", catalogPath, err))
	} else {
		entries[controlsCatalogEntryName] = content
	}

	for _, central := range []struct {
		glob, entryPrefix, label string
		doc                      func() proto.Message
	}{
		{filepath.Join(catalogDir, "_compliance", "frameworks", "*.yaml"), frameworksEntryPrefix,
			"framework crosswalk", func() proto.Message { return &frameworkcrosswalkv1.FrameworkCrosswalk{} }},
		{filepath.Join(catalogDir, "_pricing", "pricebook", "*.yaml"), pricebooksPrefix,
			"price book", func() proto.Message { return &pricebookv1.PriceBook{} }},
	} {
		matches, err := filepath.Glob(central.glob)
		if err != nil {
			return nil, err
		}
		if len(matches) == 0 {
			problems = append(problems, fmt.Sprintf(
				"kind cargo is aboard but no %s exists under %s", central.label, filepath.Dir(central.glob)))
			continue
		}
		for _, match := range matches {
			content, err := os.ReadFile(match)
			if err != nil {
				return nil, err
			}
			if err := protobufyaml.LoadYamlBytes(content, central.doc()); err != nil {
				problems = append(problems, fmt.Sprintf("%s does not parse against its schema: %v", match, err))
				continue
			}
			entries[central.entryPrefix+filepath.Base(match)] = content
		}
	}
	return problems, nil
}

// assignableRolesCargo renders the bundle's assignable-roles.yaml: the
// authored list, strictly validated, with every role's contents joined from
// the inventory snapshot (actioninventory.AssignableRolesWithContents). The
// document is rendered through protojson and the yaml.v3 lineage the rest
// of the catalog loads through, so it reads back against its schema exactly;
// map keys come out sorted, so the same tree always renders the same bytes.
func assignableRolesCargo(repoRoot string) ([]byte, error) {
	list, err := actioninventory.AssignableRolesWithContents(repoRoot)
	if err != nil {
		return nil, err
	}
	asJSON, err := protojson.Marshal(list)
	if err != nil {
		return nil, fmt.Errorf("rendering the assignable roles: %w", err)
	}
	return protobufyaml.JSONToYAML(asJSON)
}

// collectVerdictCargo reads what a kind's verdicts are computed from: its
// proof record and e2e profile (packed as proofs/ and profiles/ cargo, both
// optional), its HCL module's digest today, and its import recipe's digest.
func collectVerdictCargo(catalogDir, kindPath, key string, c *kindCargo, entries map[string][]byte) ([]string, error) {
	var problems []string
	for _, doc := range []struct {
		path, entryName string
		parse           func(content []byte) error
	}{
		{filepath.Join(kindPath, "e2e", "proof.yaml"), proofsPrefix + key + ".yaml", func(content []byte) error {
			c.proof = &proofv1.CatalogKindProofRecord{}
			return protobufyaml.LoadYamlBytes(content, c.proof)
		}},
		{filepath.Join(kindPath, "e2e", "profile.yaml"), profilesPrefix + key + ".yaml", func(content []byte) error {
			c.profile = &e2eprofilev1.CatalogKindE2EProfile{}
			return protobufyaml.LoadYamlBytes(content, c.profile)
		}},
	} {
		content, err := os.ReadFile(doc.path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := doc.parse(content); err != nil {
			problems = append(problems, fmt.Sprintf("%s does not parse against its schema: %v", doc.path, err))
			continue
		}
		entries[doc.entryName] = content
	}

	repoRoot, err := filepath.Abs(filepath.Dir(catalogDir))
	if err != nil {
		return nil, err
	}
	moduleDir := "catalog/" + key + "/iac/tf"
	if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(moduleDir))); err == nil {
		digest, err := modulefiles.TerraformDigest(modulefiles.WorkingTree(repoRoot), moduleDir)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: computing the module's digest: %v", moduleDir, err))
		}
		c.terraformDigest = digest
	}

	digest, err := ImportRecipeDigest(catalogDir, c.provider, c.kindDir)
	if err != nil {
		return nil, err
	}
	c.importRecipeDigest = digest
	return problems, nil
}

// ImportRecipeDigest names a kind's import recipe as it stands: its
// import-map.yaml and its provider's import catalog, which holds the id
// formats the map fills. Empty when the kind has no recipe. A proof records
// the digest it round-tripped, so a later recipe change makes it stale.
func ImportRecipeDigest(catalogDir, provider, kindDir string) (string, error) {
	recipe, err := os.ReadFile(filepath.Join(catalogDir, provider, kindDir, "iac", "import-map.yaml"))
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	providerCatalog, _ := os.ReadFile(filepath.Join(catalogDir, provider, "aa_import", "catalog.yaml"))
	return recipeDigest(recipe, providerCatalog), nil
}

func recipeDigest(importMap, providerCatalog []byte) string {
	h := sha256.New()
	h.Write(importMap)
	h.Write([]byte{0})
	h.Write(providerCatalog)
	return hex.EncodeToString(h.Sum(nil))
}

// applyVerdicts projects a covered kind's verdicts onto its entry. It runs
// once the entry names the modules the kind ships, since a verdict is given
// per engine the kind runs on.
func applyVerdicts(entry *CatalogEntry, c *kindCargo) {
	entry.IacModules.TerraformModuleDigest = c.terraformDigest
	entry.ImportRecipeDigest = c.importRecipeDigest
	entry.PermissionsVerdict, entry.ImportVerdict = computeVerdicts(verdictInputsFor(*entry, c))
	entry.PermissionsProvenance = provenanceWithVerdict(c.permissions, entry.PermissionsVerdict)
}

// verdictInputsFor gathers a kind's verdict inputs from its cargo and the
// entry's own module facts -- the same function the builder and the
// conformance gate call.
func verdictInputsFor(entry CatalogEntry, c *kindCargo) verdictInputs {
	var engines []string
	if entry.IacModules.TerraformModuleDir != "" {
		engines = append(engines, engineTofu)
	}
	if entry.IacModules.PulumiModuleDir != "" {
		engines = append(engines, enginePulumi)
	}
	return verdictInputs{
		manifest:           c.permissions,
		proof:              c.proof,
		profile:            c.profile,
		engines:            engines,
		terraformDigest:    entry.IacModules.TerraformModuleDigest,
		hasImportRecipe:    entry.ImportRecipeDigest != "",
		importRecipeDigest: entry.ImportRecipeDigest,
	}
}

// applyCargoSummaries projects a covered kind's fact-sheet summaries
// onto its catalog entry.
func applyCargoSummaries(entry *CatalogEntry, c *kindCargo) error {
	costSummary, err := computeCostSummary(c.cost, c.estimate)
	if err != nil {
		return err
	}
	entry.CostSummary = costSummary
	entry.ControlSummary = computeControlSummary(c.controls)
	entry.PermissionsProvenance = computePermissionsProvenance(c.permissions)
	return nil
}

// computeCostSummary derives the entry's cost summary from the cost
// profile's billing model and, when the kind ships priced preset
// estimates, the min/max of their monthly totals. The bounds echo the
// estimate's own decimal strings verbatim -- the projection never
// re-renders money. Priced presets must agree on one currency; a
// disagreement is a build failure, never a published range.
func computeCostSummary(cost *costprofilev1.CatalogKindCostProfile, estimate *costestimatev1.CatalogKindCostEstimate) (*CatalogEntryCostSummary, error) {
	summary := &CatalogEntryCostSummary{BillingModel: cost.GetSpec().GetBillingModel().String()}
	if estimate == nil {
		return summary, nil
	}

	var minRat, maxRat *big.Rat
	for _, preset := range estimate.GetSpec().GetPresets() {
		total := preset.GetTotalListCost()
		if total == "" {
			// Capacity-footprint presets state no dollars -- they never
			// bound a monetary range.
			continue
		}
		rat, ok := new(big.Rat).SetString(total)
		if !ok {
			return nil, fmt.Errorf("preset %s total %q is not a decimal", preset.GetPreset(), total)
		}
		if summary.Currency == "" {
			summary.Currency = preset.GetCurrency()
		} else if summary.Currency != preset.GetCurrency() {
			return nil, fmt.Errorf("presets disagree on currency (%s vs %s) -- a range across currencies is not a number",
				summary.Currency, preset.GetCurrency())
		}
		if minRat == nil || rat.Cmp(minRat) < 0 {
			minRat, summary.MonthlyMin = rat, total
		}
		if maxRat == nil || rat.Cmp(maxRat) > 0 {
			maxRat, summary.MonthlyMax = rat, total
		}
	}
	return summary, nil
}

// computeControlSummary counts the profile's postures per status. The
// control-profile gate guarantees every catalog control is examined exactly
// once, so the counts always sum to the catalog's size.
func computeControlSummary(controls *controlprofilev1.CatalogKindControlProfile) *CatalogEntryControlSummary {
	summary := &CatalogEntryControlSummary{}
	for _, posture := range controls.GetSpec().GetControls() {
		switch posture.GetStatus() {
		case controlprofilev1.Status_enforced_by_default:
			summary.EnforcedByDefault++
		case controlprofilev1.Status_configurable:
			summary.Configurable++
		case controlprofilev1.Status_not_applicable:
			summary.NotApplicable++
		}
	}
	return summary
}

// computePermissionsProvenance aggregates provenance across every
// statement, group, and rule in the manifest's provider sections: one value
// when they agree, "mixed" when they do not, and empty (no claim) for a
// manifest with no entries.
func computePermissionsProvenance(permissions *permissionsv1.CatalogKindPermissions) string {
	seen := map[permissionsv1.Provenance]bool{}
	spec := permissions.GetSpec()
	for _, statement := range spec.GetAws().GetStatements() {
		seen[statement.GetProvenance()] = true
	}
	for _, group := range spec.GetGcp().GetGroups() {
		seen[group.GetProvenance()] = true
	}
	for _, group := range spec.GetAzure().GetGroups() {
		seen[group.GetProvenance()] = true
	}
	for _, rule := range spec.GetKubernetes().GetRules() {
		seen[rule.GetProvenance()] = true
	}
	for _, group := range spec.GetCloudflare().GetGroups() {
		seen[group.GetProvenance()] = true
	}
	for _, group := range spec.GetDigitalOcean().GetGroups() {
		seen[group.GetProvenance()] = true
	}
	for _, grant := range spec.GetDigitalOcean().GetSpacesGrants() {
		seen[grant.GetProvenance()] = true
	}
	for _, group := range spec.GetAuth0().GetGroups() {
		seen[group.GetProvenance()] = true
	}
	for _, group := range spec.GetStripe().GetGroups() {
		seen[group.GetProvenance()] = true
	}
	if len(seen) == 0 {
		return ""
	}
	if len(seen) > 1 {
		return "mixed"
	}
	for provenance := range seen {
		return provenance.String()
	}
	return ""
}
